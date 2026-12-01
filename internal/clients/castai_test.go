/*
Copyright 2026 The Crossplane Authors.
*/

package clients

import (
	"context"
	"strings"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	apiscluster "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster"
	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	clusterv1beta1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/v1beta1"
	apisnamespaced "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
	namespacedv1beta1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/v1beta1"
)

// teamA is the namespace of the namespaced resources and provider config.
const teamA = "team-a"

func credentials(secretNamespace string) namespacedv1beta1.ProviderCredentials {
	return namespacedv1beta1.ProviderCredentials{
		Source: xpv2.CredentialsSourceSecret,
		CommonCredentialSelectors: xpv2.CommonCredentialSelectors{
			SecretRef: &xpv2.SecretKeySelector{
				SecretReference: xpv2.SecretReference{Name: "castai-creds", Namespace: secretNamespace},
				Key:             "credentials",
			},
		},
	}
}

func namespacedResource(pcKind, pcName string) *namespacedv1alpha1.NodeTemplate {
	mr := &namespacedv1alpha1.NodeTemplate{ObjectMeta: metav1.ObjectMeta{Name: "mr", Namespace: teamA, UID: types.UID("mr-uid")}}
	mr.Spec.ProviderConfigReference = &xpv2.ProviderConfigReference{Kind: pcKind, Name: pcName}
	return mr
}

func TestResolveProviderConfig(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := apiscluster.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := apisnamespaced.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	// A real client drops the namespace when it reads a cluster-scoped kind.
	// The fake client does not, so that is reproduced here.
	clusterScopedGet := interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, ok := obj.(*namespacedv1beta1.ClusterProviderConfig); ok {
				key.Namespace = ""
			}
			return c.Get(ctx, key, obj, opts...)
		},
	}

	legacyPC := &clusterv1beta1.ProviderConfig{ObjectMeta: metav1.ObjectMeta{Name: "legacy"}}
	legacyPC.Spec.Credentials.Source = xpv2.CredentialsSourceSecret
	legacyPC.Spec.Credentials.SecretRef = credentials("upbound-system").SecretRef

	clusterPC := &namespacedv1beta1.ClusterProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "shared"},
		Spec:       namespacedv1beta1.ProviderConfigSpec{Credentials: credentials("upbound-system")},
	}
	// The secret reference of a namespaced ProviderConfig names a namespace
	// other than its own.
	namespacedPC := &namespacedv1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "own", Namespace: teamA},
		Spec:       namespacedv1beta1.ProviderConfigSpec{Credentials: credentials("team-b")},
	}

	// A namespaced ProviderConfig that reads the provider pod's environment.
	envPC := &namespacedv1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "env", Namespace: teamA},
		Spec: namespacedv1beta1.ProviderConfigSpec{Credentials: namespacedv1beta1.ProviderCredentials{
			Source:                    xpv2.CredentialsSourceEnvironment,
			CommonCredentialSelectors: xpv2.CommonCredentialSelectors{Env: &xpv2.EnvSelector{Name: "CASTAI_CREDENTIALS"}},
		}},
	}
	// The same through a ClusterProviderConfig, which only an administrator
	// can create.
	envClusterPC := &namespacedv1beta1.ClusterProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "env"},
		Spec:       envPC.Spec,
	}

	legacyMR := &clusterv1alpha1.NodeTemplate{ObjectMeta: metav1.ObjectMeta{Name: "mr", UID: types.UID("legacy-mr-uid")}}
	legacyMR.Spec.ProviderConfigReference = &xpv2.Reference{Name: "legacy"}

	cases := map[string]struct {
		mg                  resource.Managed
		wantSecretNamespace string
		wantErr             bool
		usages              client.ObjectList
		usageNamespace      string
	}{
		"LegacyResourceUsesLegacyProviderConfig": {
			mg:                  legacyMR,
			wantSecretNamespace: "upbound-system",
			usages:              &clusterv1beta1.ProviderConfigUsageList{},
		},
		"NamespacedResourceUsesClusterProviderConfig": {
			mg:                  namespacedResource("ClusterProviderConfig", "shared"),
			wantSecretNamespace: "upbound-system",
			usages:              &namespacedv1beta1.ProviderConfigUsageList{},
			usageNamespace:      teamA,
		},
		"NamespacedProviderConfigReadsSecretFromOwnNamespace": {
			mg:                  namespacedResource("ProviderConfig", "own"),
			wantSecretNamespace: teamA,
			usages:              &namespacedv1beta1.ProviderConfigUsageList{},
			usageNamespace:      teamA,
		},
		"NamespacedResourceCannotUseProviderConfigOfAnotherNamespace": {
			mg: func() resource.Managed {
				mr := namespacedResource("ProviderConfig", "own")
				mr.SetNamespace("team-b")
				return mr
			}(),
			wantErr: true,
		},
		"NamespacedProviderConfigCannotReadProviderPodEnvironment": {
			mg:      namespacedResource("ProviderConfig", "env"),
			wantErr: true,
		},
		"ClusterProviderConfigMayReadProviderPodEnvironment": {
			mg:             namespacedResource("ClusterProviderConfig", "env"),
			usages:         &namespacedv1beta1.ProviderConfigUsageList{},
			usageNamespace: teamA,
		},
		"UnknownProviderConfigKind": {
			mg:      namespacedResource("NodeTemplate", "own"),
			wantErr: true,
		},
		"MissingProviderConfig": {
			mg:      namespacedResource("ClusterProviderConfig", "missing"),
			wantErr: true,
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			kube := fake.NewClientBuilder().WithScheme(scheme).WithInterceptorFuncs(clusterScopedGet).WithObjects(legacyPC, clusterPC, namespacedPC, envPC, envClusterPC).Build()

			spec, err := resolveProviderConfig(context.Background(), kube, tc.mg)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("resolveProviderConfig(...): want an error, got spec %+v", spec)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveProviderConfig(...): unexpected error: %v", err)
			}
			if spec.Credentials.SecretRef == nil {
				if tc.wantSecretNamespace != "" {
					t.Fatalf("want a secret reference in namespace %q, got none", tc.wantSecretNamespace)
				}
			} else if got := spec.Credentials.SecretRef.Namespace; got != tc.wantSecretNamespace {
				t.Errorf("secret namespace: want %q, got %q", tc.wantSecretNamespace, got)
			}

			if err := kube.List(context.Background(), tc.usages, client.InNamespace(tc.usageNamespace)); err != nil {
				t.Fatalf("cannot list ProviderConfigUsages: %v", err)
			}
			var n int
			switch l := tc.usages.(type) {
			case *clusterv1beta1.ProviderConfigUsageList:
				n = len(l.Items)
			case *namespacedv1beta1.ProviderConfigUsageList:
				n = len(l.Items)
			}
			if n != 1 {
				t.Errorf("want 1 ProviderConfigUsage tracking the resource, got %d", n)
			}
		})
	}
}

// A namespaced ProviderConfig whose secret has no api_token is refused, rather
// than letting the upstream provider take CASTAI_API_TOKEN from the provider
// pod's environment.
func TestNamespacedProviderConfigNeedsItsOwnToken(t *testing.T) {
	t.Setenv("CASTAI_API_TOKEN", "token-of-the-provider-pod")

	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{clientgoscheme.AddToScheme, apiscluster.AddToScheme, apisnamespaced.AddToScheme} {
		if err := add(scheme); err != nil {
			t.Fatal(err)
		}
	}
	pc := &namespacedv1beta1.ProviderConfig{
		ObjectMeta: metav1.ObjectMeta{Name: "own", Namespace: teamA},
		Spec:       namespacedv1beta1.ProviderConfigSpec{Credentials: credentials(teamA)},
	}
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{Name: "castai-creds", Namespace: teamA},
		Data:       map[string][]byte{"credentials": []byte(`{"api_url":"https://castai.example.invalid"}`)},
	}
	kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(pc, secret).Build()

	_, err := TerraformSetupBuilder("test")(context.Background(), kube, namespacedResource("ProviderConfig", "own"))
	if err == nil || !strings.Contains(err.Error(), errNamespacedNoToken) {
		t.Fatalf("TerraformSetupBuilder(...): want error %q, got %v", errNamespacedNoToken, err)
	}
}
