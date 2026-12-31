/*
Copyright 2026 The Crossplane Authors.
*/

package clients

// This test drives the managed reconciler the way the generated controllers
// do, with this provider's initializers, setup and Upjet's asynchronous Plugin
// SDK connector, against a stand-in for the CAST AI API. It covers a create,
// a provider restart and a delete in both scopes, with and without
// LateInitialize in the management policies.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	tjcontroller "github.com/crossplane/upjet/v2/pkg/controller"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	apiscluster "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster"
	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	clusterv1beta1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/v1beta1"
	apisnamespaced "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced"
	nsv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
	nsv1beta1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/v1beta1"
	"github.com/crossplane-contrib/crossplane-provider-castai/config"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	tjresource "github.com/crossplane/upjet/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/terraform"
)

// restartManager is the part of a controller manager the reconciler uses.
type restartManager struct {
	manager.Manager
	c client.Client
	s *runtime.Scheme
}

func (m restartManager) GetClient() client.Client    { return m.c }
func (m restartManager) GetScheme() *runtime.Scheme  { return m.s }
func (m restartManager) GetAPIReader() client.Reader { return m.c }

// rebalancingScheduleAPI is a stand-in for the CAST AI rebalancing schedule API.
type rebalancingScheduleAPI struct {
	mu                    sync.Mutex
	items                 map[string]map[string]any
	seq, creates, deletes int
	puts                  int
}

func (a *rebalancingScheduleAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	raw, _ := io.ReadAll(r.Body)
	body := map[string]any{}
	_ = json.Unmarshal(raw, &body)
	reply := func(code int, v any) {
		w.WriteHeader(code)
		if err := json.NewEncoder(w).Encode(v); err != nil {
			return
		}
	}
	p := r.URL.Path
	switch {
	case strings.HasSuffix(p, "/auth/tokens"):
		reply(200, map[string]any{"items": []any{}})
	case p == "/v1/rebalancing-schedules" && r.Method == http.MethodPost:
		a.seq++
		a.creates++
		id := fmt.Sprintf("11111111-1111-1111-1111-%012d", a.seq)
		body["id"] = id
		a.items[id] = body
		reply(200, body)
	case p == "/v1/rebalancing-schedules" && r.Method == http.MethodPut:
		id := r.URL.Query().Get("id")
		if _, ok := a.items[id]; !ok {
			reply(404, map[string]any{"message": "not found"})
			return
		}
		a.puts++
		body["id"] = id
		a.items[id] = body
		reply(200, body)
	case strings.HasPrefix(p, "/v1/rebalancing-schedules/"):
		id := strings.TrimPrefix(p, "/v1/rebalancing-schedules/")
		it, ok := a.items[id]
		switch {
		case !ok:
			reply(404, map[string]any{"message": "not found"})
		case r.Method == http.MethodDelete:
			a.deletes++
			delete(a.items, id)
			reply(200, map[string]any{})
		default:
			reply(200, it)
		}
	default:
		reply(404, map[string]any{"message": "unhandled"})
	}
}

func (a *rebalancingScheduleAPI) counts() (int, int, int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.creates, a.deletes, len(a.items), a.puts
}

const lifecycleSpec = `
forProvider:
  name: rebalance spots
  schedule:
  - cron: '*/30 * * * *'
  triggerConditions:
  - savingsPercentage: 20
  launchConfiguration:
  - nodeTtlSeconds: 300
    numTargetedNodes: 3
    rebalancingMinNodes: 2
    keepDrainTimeoutNodes: true
    executionConditions:
    - achievedSavingsPercentage: 10
      enabled: true
`

// callbackCounter wraps Upjet's API callbacks and counts the ones that have
// finished. Upjet marks an asynchronous operation as ended before it runs the
// callback, which writes the resource's status. Waiting for the callback keeps
// the next reconcile from reading the resource just before that write, which
// would make it fail to remove the finalizer with a conflict.
type callbackCounter struct {
	inner     *tjcontroller.APICallbacks
	done      atomic.Int64
	expected  int64
	lastStart time.Time
}

func (c *callbackCounter) count(fn terraform.CallbackFn) terraform.CallbackFn {
	return func(err error, ctx context.Context) error {
		defer c.done.Add(1)
		return fn(err, ctx)
	}
}

func (c *callbackCounter) Create(n types.NamespacedName, requestReconcile bool) terraform.CallbackFn {
	return c.count(c.inner.Create(n, requestReconcile))
}

func (c *callbackCounter) Update(n types.NamespacedName, requestReconcile bool) terraform.CallbackFn {
	return c.count(c.inner.Update(n, requestReconcile))
}

func (c *callbackCounter) Destroy(n types.NamespacedName, requestReconcile bool) terraform.CallbackFn {
	return c.count(c.inner.Destroy(n, requestReconcile))
}

// rebalancingScheduleReconciler builds the reconciler the generated controller builds, with
// the provider's own initializers, setup and connector.
func rebalancingScheduleReconciler(mgr restartManager, p *ujconfig.Provider, gvk schema.GroupVersionKind, ots *tjcontroller.OperationTrackerStore, cb *callbackCounter) reconcile.Reconciler {
	inits := make(managed.InitializerChain, 0, len(p.Resources["castai_rebalancing_schedule"].InitializerFns))
	for _, i := range p.Resources["castai_rebalancing_schedule"].InitializerFns {
		inits = append(inits, i(mgr.GetClient()))
	}
	cb.inner = tjcontroller.NewAPICallbacks(mgr, xpresource.ManagedKind(gvk), tjcontroller.WithStatusUpdates(false))
	return managed.NewReconciler(mgr, xpresource.ManagedKind(gvk),
		managed.WithExternalConnector(tjcontroller.NewTerraformPluginSDKAsyncConnector(mgr.GetClient(), ots, TerraformSetupBuilder("9.30.0"), p.Resources["castai_rebalancing_schedule"],
			tjcontroller.WithTerraformPluginSDKAsyncLogger(logging.NewNopLogger()),
			tjcontroller.WithTerraformPluginSDKAsyncCallbackProvider(cb),
			tjcontroller.WithTerraformPluginSDKAsyncManagementPolicies(true))),
		managed.WithFinalizer(tjcontroller.NewOperationTrackerFinalizer(ots, xpresource.NewAPIFinalizer(mgr.GetClient(), managed.FinalizerName))),
		managed.WithTimeout(3*time.Minute),
		managed.WithInitializers(inits),
		managed.WithPollInterval(time.Minute),
		managed.WithManagementPolicies(),
	)
}

// TestLifecycleAcrossRestart creates a resource, restarts the provider long
// after the create, and deletes the resource. It must be created once and
// deleted once. Without persistExternalName in config, policies that leave
// out LateInitialize never saved the external name, so the restart created
// the resource a second time and the delete left that one behind.
func TestLifecycleAcrossRestart(t *testing.T) {
	noLateInit := xpv2.ManagementPolicies{xpv2.ManagementActionObserve, xpv2.ManagementActionCreate, xpv2.ManagementActionUpdate, xpv2.ManagementActionDelete}
	all := xpv2.ManagementPolicies{xpv2.ManagementActionAll}
	for _, scope := range []string{"cluster", "namespaced"} {
		for _, pol := range []struct {
			name string
			p    xpv2.ManagementPolicies
		}{{"all", all}, {"no-lateinit", noLateInit}} {
			t.Run(scope+"/"+pol.name, func(t *testing.T) {
				api := &rebalancingScheduleAPI{items: map[string]map[string]any{}}
				srv := httptest.NewServer(api)
				defer srv.Close()

				s := runtime.NewScheme()
				for _, add := range []func(*runtime.Scheme) error{clientgoscheme.AddToScheme, apiscluster.AddToScheme, apisnamespaced.AddToScheme} {
					if err := add(s); err != nil {
						t.Fatal(err)
					}
				}
				creds, err := json.Marshal(map[string]string{"api_token": "tok", "api_url": srv.URL})
				if err != nil {
					t.Fatal(err)
				}
				sec := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "creds", Namespace: "crossplane-system"}, Data: map[string][]byte{"credentials": creds}}
				ref := &xpv2.SecretKeySelector{SecretReference: xpv2.SecretReference{Name: "creds", Namespace: "crossplane-system"}, Key: "credentials"}

				var objs []client.Object
				var mr xpresource.Managed
				var p *ujconfig.Provider
				var gvk schema.GroupVersionKind
				req := reconcile.Request{}
				if scope == "cluster" {
					pc := &clusterv1beta1.ProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "default"}}
					pc.Spec.Credentials.Source = xpv2.CredentialsSourceSecret
					pc.Spec.Credentials.SecretRef = ref
					m := &clusterv1alpha1.RebalancingSchedule{ObjectMeta: metav1.ObjectMeta{Name: "rs", UID: types.UID("uid-c")}}
					lifecycleFromYAML(t, lifecycleSpec, &m.Spec)
					m.Spec.ProviderConfigReference = &xpv2.Reference{Name: "default"}
					m.Spec.ManagementPolicies = pol.p
					m.Spec.DeletionPolicy = xpv2.DeletionDelete
					objs, mr, p, gvk = []client.Object{sec, pc, m}, m, config.GetProvider(false), clusterv1alpha1.RebalancingSchedule_GroupVersionKind
					req.NamespacedName = types.NamespacedName{Name: "rs"}
				} else {
					cpc := &nsv1beta1.ClusterProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "default"}}
					cpc.Spec.Credentials.Source = xpv2.CredentialsSourceSecret
					cpc.Spec.Credentials.SecretRef = ref
					m := &nsv1alpha1.RebalancingSchedule{ObjectMeta: metav1.ObjectMeta{Name: "rs", Namespace: "team-a", UID: types.UID("uid-n")}}
					lifecycleFromYAML(t, lifecycleSpec, &m.Spec)
					m.Spec.ProviderConfigReference = &xpv2.ProviderConfigReference{Kind: "ClusterProviderConfig", Name: "default"}
					m.Spec.ManagementPolicies = pol.p
					objs, mr, p, gvk = []client.Object{sec, cpc, m}, m, config.GetProviderNamespaced(false), nsv1alpha1.RebalancingSchedule_GroupVersionKind
					req.NamespacedName = types.NamespacedName{Namespace: "team-a", Name: "rs"}
				}
				clusterScoped := interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					switch obj.(type) {
					case *nsv1beta1.ClusterProviderConfig, *clusterv1beta1.ProviderConfig:
						key.Namespace = ""
					}
					return c.Get(ctx, key, obj, opts...)
				}}
				kube := fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).WithStatusSubresource(mr).WithInterceptorFuncs(clusterScoped).Build()
				mgr := restartManager{c: kube, s: s}
				get := func() (xpresource.Managed, bool) {
					cur := mr.DeepCopyObject().(xpresource.Managed)
					err := kube.Get(context.Background(), req.NamespacedName, cur)
					if kerrors.IsNotFound(err) {
						return nil, false
					}
					if err != nil {
						t.Fatal(err)
					}
					return cur, true
				}
				run := func(r reconcile.Reconciler, ots *tjcontroller.OperationTrackerStore, cb *callbackCounter, n int, label string) {
					for i := 0; i < n; i++ {
						_, err := r.Reconcile(context.Background(), req)
						if cur, ok := get(); ok {
							tr := ots.Tracker(cur.(tjresource.Terraformed))
							for j := 0; j < 300 && tr.LastOperation.IsRunning(); j++ {
								time.Sleep(10 * time.Millisecond)
							}
							// An operation that started in this reconcile
							// ends with a callback; wait for it too. Observe
							// clears a finished operation, and StartTime may
							// only be read while one is recorded.
							if tr.LastOperation.IsEnded() {
								if st := tr.LastOperation.StartTime(); st.After(cb.lastStart) {
									cb.lastStart = st
									cb.expected++
								}
							}
						}
						for j := 0; j < 300 && cb.done.Load() < cb.expected; j++ {
							time.Sleep(10 * time.Millisecond)
						}
						c, d, live, puts := api.counts()
						name := "<gone>"
						if cur, ok := get(); ok {
							name = meta.GetExternalName(cur)
						}
						t.Logf("  %s %d: err=%v external-name=%q creates=%d deletes=%d live=%d updates=%d", label, i+1, err, name, c, d, live, puts)
					}
				}

				ots1, cb1 := tjcontroller.NewOperationStore(logging.NewNopLogger()), &callbackCounter{}
				run(rebalancingScheduleReconciler(mgr, p, gvk, ots1, cb1), ots1, cb1, 4, "process 1")

				// Restart long after the create: no tracker, grace period over.
				cur, _ := get()
				meta.SetExternalCreatePending(cur, time.Now().Add(-time.Hour-time.Second))
				meta.SetExternalCreateSucceeded(cur, time.Now().Add(-time.Hour))
				if err := kube.Update(context.Background(), cur); err != nil {
					t.Fatal(err)
				}
				ots2, cb2 := tjcontroller.NewOperationStore(logging.NewNopLogger()), &callbackCounter{}
				r2 := rebalancingScheduleReconciler(mgr, p, gvk, ots2, cb2)
				run(r2, ots2, cb2, 3, "process 2")

				cur, _ = get()
				if err := kube.Delete(context.Background(), cur); err != nil {
					t.Fatal(err)
				}
				run(r2, ots2, cb2, 4, "deleting")

				c, d, live, puts := api.counts()
				_, exists := get()
				t.Logf("RESULT %s/%s: creates=%d deletes=%d left-in-castai=%d updates=%d mr-exists=%v", scope, pol.name, c, d, live, puts, exists)
				if c != 1 || d != 1 || live != 0 || exists || puts != 0 {
					t.Errorf("want exactly one create and one delete, no updates, nothing left behind and the resource gone")
				}
			})
		}
	}
}

func lifecycleFromYAML(t *testing.T, y string, into any) {
	t.Helper()
	if err := yaml.Unmarshal([]byte(y), into); err != nil {
		t.Fatal(err)
	}
}
