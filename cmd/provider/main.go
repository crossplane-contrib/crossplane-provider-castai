/*
Copyright 2021 Upbound Inc.
*/

package main

import (
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	xpcontroller "github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/feature"
	"github.com/crossplane/crossplane-runtime/v2/pkg/gate"
	"github.com/crossplane/crossplane-runtime/v2/pkg/logging"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/customresourcesgate"
	tjcontroller "github.com/crossplane/upjet/v2/pkg/controller"
	"github.com/pkg/errors"
	"gopkg.in/alecthomas/kingpin.v2"
	authv1 "k8s.io/api/authorization/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/leaderelection/resourcelock"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	apiscluster "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster"
	apisnamespaced "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced"
	"github.com/crossplane-contrib/crossplane-provider-castai/config"
	"github.com/crossplane-contrib/crossplane-provider-castai/internal/clients"
	controllercluster "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/cluster"
	controllernamespaced "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced"
	"github.com/crossplane-contrib/crossplane-provider-castai/internal/features"
	"github.com/crossplane-contrib/crossplane-provider-castai/internal/version"
)

func main() {
	var (
		app              = kingpin.New(filepath.Base(os.Args[0]), "Terraform based Crossplane provider for CastAI").DefaultEnvars()
		debug            = app.Flag("debug", "Run with debug logging.").Short('d').Bool()
		syncInterval     = app.Flag("sync", "Sync interval controls how often all resources will be double checked for drift.").Short('s').Default("1h").Duration()
		pollInterval     = app.Flag("poll", "Poll interval controls how often an individual resource should be checked for drift.").Default("10m").Duration()
		leaderElection   = app.Flag("leader-election", "Use leader election for the controller manager.").Short('l').Default("false").OverrideDefaultFromEnvar("LEADER_ELECTION").Bool()
		maxReconcileRate = app.Flag("max-reconcile-rate", "The global maximum rate per second at which resources may checked for drift from the desired state.").Default("10").Int()

		enableManagementPolicies = app.Flag("enable-management-policies", "Enable support for Management Policies.").Default("true").Envar("ENABLE_MANAGEMENT_POLICIES").Bool()
	)

	kingpin.MustParse(app.Parse(os.Args[1:]))

	log.Default().SetOutput(io.Discard)
	ctrl.SetLogger(zap.New(zap.WriteTo(io.Discard)))

	zl := zap.New(zap.UseDevMode(*debug))
	log := logging.NewLogrLogger(zl.WithName("crossplane-provider-castai"))

	if *debug {
		// The controller-runtime runs with a no-op logger by default. It is
		// *very* verbose even at info level, so we only provide it a real
		// logger when we're running in debug mode.
		ctrl.SetLogger(zl)
	}

	// currently, we configure the jitter to be the 5% of the poll interval
	pollJitter := time.Duration(float64(*pollInterval) * 0.05)
	log.Debug("Starting", "sync-interval", syncInterval.String(),
		"poll-interval", pollInterval.String(), "poll-jitter", pollJitter, "max-reconcile-rate", *maxReconcileRate,
		"terraform-provider-version", version.TerraformProviderVersion)

	cfg, err := ctrl.GetConfig()
	kingpin.FatalIfError(err, "Cannot get API server rest config")

	scheme := runtime.NewScheme()
	kingpin.FatalIfError(clientgoscheme.AddToScheme(scheme), "Cannot add client-go APIs to scheme")
	kingpin.FatalIfError(apiscluster.AddToScheme(scheme), "Cannot add cluster-scoped CastAI APIs to scheme")
	kingpin.FatalIfError(apisnamespaced.AddToScheme(scheme), "Cannot add namespaced CastAI APIs to scheme")
	kingpin.FatalIfError(apiextensionsv1.AddToScheme(scheme), "Cannot add CustomResourceDefinition APIs to scheme")
	kingpin.FatalIfError(authv1.AddToScheme(scheme), "Cannot add authorization APIs to scheme")

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:           scheme,
		LeaderElection:   *leaderElection,
		LeaderElectionID: "crossplane-leader-election-crossplane-provider-castai",
		Cache: cache.Options{
			SyncPeriod: syncInterval,
			ByObject: map[client.Object]cache.ByObject{
				// The CRD gate only needs to know which CRDs are established,
				// so their schemas are dropped from the cache.
				&apiextensionsv1.CustomResourceDefinition{}: {
					Transform: customresourcesgate.TransformStripCRDSchema,
				},
			},
		},
		LeaderElectionResourceLock: resourcelock.LeasesResourceLock,
		LeaseDuration:              func() *time.Duration { d := 60 * time.Second; return &d }(),
		RenewDeadline:              func() *time.Duration { d := 50 * time.Second; return &d }(),
	})
	kingpin.FatalIfError(err, "Cannot create controller manager")

	// The CAST AI Terraform provider is compiled into this binary, so the
	// managed resources are reconciled in process with the same setup for both
	// scopes. There is no Terraform CLI and no workspace store.
	setupFn := clients.TerraformSetupBuilder(version.TerraformProviderVersion)
	// One limiter for both scopes, so --max-reconcile-rate caps the provider
	// as a whole, as it did before namespaced resources existed.
	rateLimiter := ratelimiter.NewGlobal(*maxReconcileRate)
	options := func() xpcontroller.Options {
		return xpcontroller.Options{
			Logger:                  log,
			GlobalRateLimiter:       rateLimiter,
			PollInterval:            1 * time.Minute,
			MaxConcurrentReconciles: 1,
			Features:                &feature.Flags{},
		}
	}
	clusterOpts := tjcontroller.Options{
		Options:               options(),
		Provider:              config.GetProvider(false),
		SetupFn:               setupFn,
		OperationTrackerStore: tjcontroller.NewOperationStore(log),
		PollJitter:            pollJitter,
	}
	namespacedOpts := tjcontroller.Options{
		Options:               options(),
		Provider:              config.GetProviderNamespaced(false),
		SetupFn:               setupFn,
		OperationTrackerStore: tjcontroller.NewOperationStore(log),
		PollJitter:            pollJitter,
	}

	if *enableManagementPolicies {
		clusterOpts.Features.Enable(features.EnableBetaManagementPolicies)
		namespacedOpts.Features.Enable(features.EnableBetaManagementPolicies)
		log.Info("Beta feature enabled", "flag", features.EnableBetaManagementPolicies)
	}

	canSafeStart, err := canWatchCRD(context.Background(), mgr)
	kingpin.FatalIfError(err, "SafeStart precheck failed")
	if canSafeStart {
		// Start each controller only once its CRD is established.
		crdGate := new(gate.Gate[schema.GroupVersionKind])
		clusterOpts.Gate = crdGate
		namespacedOpts.Gate = crdGate
		kingpin.FatalIfError(customresourcesgate.Setup(mgr, xpcontroller.Options{
			Logger:                  log,
			Gate:                    crdGate,
			MaxConcurrentReconciles: 1,
		}), "Cannot setup CRD gate")
		kingpin.FatalIfError(controllercluster.SetupGated(mgr, clusterOpts), "Cannot setup cluster-scoped CastAI controllers")
		kingpin.FatalIfError(controllernamespaced.SetupGated(mgr, namespacedOpts), "Cannot setup namespaced CastAI controllers")
	} else {
		log.Info("Provider has missing RBAC permissions for watching CRDs, controller SafeStart capability will be disabled")
		kingpin.FatalIfError(controllercluster.Setup(mgr, clusterOpts), "Cannot setup cluster-scoped CastAI controllers")
		kingpin.FatalIfError(controllernamespaced.Setup(mgr, namespacedOpts), "Cannot setup namespaced CastAI controllers")
	}

	kingpin.FatalIfError(mgr.Start(ctrl.SetupSignalHandler()), "Cannot start controller manager")
}

// canWatchCRD reports whether the provider's service account may get, list
// and watch CustomResourceDefinitions, which the CRD gate needs.
func canWatchCRD(ctx context.Context, mgr manager.Manager) (bool, error) {
	verbs := []string{"get", "list", "watch"}
	for _, verb := range verbs {
		sar := &authv1.SelfSubjectAccessReview{
			Spec: authv1.SelfSubjectAccessReviewSpec{
				ResourceAttributes: &authv1.ResourceAttributes{
					Group:    "apiextensions.k8s.io",
					Resource: "customresourcedefinitions",
					Verb:     verb,
				},
			},
		}
		if err := mgr.GetClient().Create(ctx, sar); err != nil {
			return false, errors.Wrapf(err, "unable to perform RBAC check for verb %s on CustomResourceDefinitions", verb)
		}
		if !sar.Status.Allowed {
			return false, nil
		}
	}
	return true, nil
}
