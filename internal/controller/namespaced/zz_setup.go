/*
Copyright 2022 Upbound Inc.
*/

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	aioptimizerhostedmodel "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/aioptimizerhostedmodel"
	aioptimizermodelregistry "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/aioptimizermodelregistry"
	aioptimizermodelspecs "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/aioptimizermodelspecs"
	akscluster "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/akscluster"
	allocationgroup "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/allocationgroup"
	autoscaler "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/autoscaler"
	autoscalerpolicies "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/autoscalerpolicies"
	cacheconfiguration "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/cacheconfiguration"
	cachegroup "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/cachegroup"
	cacherule "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/cacherule"
	commitmententry "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/commitmententry"
	commitments "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/commitments"
	edgeconfiguration "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/edgeconfiguration"
	edgeconfigurationdefault "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/edgeconfigurationdefault"
	edgelocation "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/edgelocation"
	ekscluster "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/ekscluster"
	eksclusterid "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/eksclusterid"
	eksuserarn "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/eksuserarn"
	enterprisechildorganization "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/enterprisechildorganization"
	enterprisegroup "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/enterprisegroup"
	enterpriserolebinding "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/enterpriserolebinding"
	enterpriseserviceaccount "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/enterpriseserviceaccount"
	evictor "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/evictor"
	evictoradvancedconfig "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/evictoradvancedconfig"
	gkecluster "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/gkecluster"
	gkeclusterid "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/gkeclusterid"
	hibernationschedule "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/hibernationschedule"
	nodeconfiguration "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/nodeconfiguration"
	nodeconfigurationdefault "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/nodeconfigurationdefault"
	nodetemplate "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/nodetemplate"
	omnicluster "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/omnicluster"
	organizationgroup "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/organizationgroup"
	organizationmembers "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/organizationmembers"
	podmutation "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/podmutation"
	rebalancingjob "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/rebalancingjob"
	rebalancingschedule "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/rebalancingschedule"
	reservations "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/reservations"
	rolebindings "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/rolebindings"
	scalingpolicy "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/scalingpolicy"
	scalingpolicyorder "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/scalingpolicyorder"
	securityruntimerule "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/securityruntimerule"
	serviceaccount "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/serviceaccount"
	serviceaccountkey "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/serviceaccountkey"
	ssoconnection "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/ssoconnection"
	workloadcustommetricsdatasource "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/castai/workloadcustommetricsdatasource"
	providerconfig "github.com/crossplane-contrib/crossplane-provider-castai/internal/controller/namespaced/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		aioptimizerhostedmodel.Setup,
		aioptimizermodelregistry.Setup,
		aioptimizermodelspecs.Setup,
		akscluster.Setup,
		allocationgroup.Setup,
		autoscaler.Setup,
		autoscalerpolicies.Setup,
		cacheconfiguration.Setup,
		cachegroup.Setup,
		cacherule.Setup,
		commitmententry.Setup,
		commitments.Setup,
		edgeconfiguration.Setup,
		edgeconfigurationdefault.Setup,
		edgelocation.Setup,
		ekscluster.Setup,
		eksclusterid.Setup,
		eksuserarn.Setup,
		enterprisechildorganization.Setup,
		enterprisegroup.Setup,
		enterpriserolebinding.Setup,
		enterpriseserviceaccount.Setup,
		evictor.Setup,
		evictoradvancedconfig.Setup,
		gkecluster.Setup,
		gkeclusterid.Setup,
		hibernationschedule.Setup,
		nodeconfiguration.Setup,
		nodeconfigurationdefault.Setup,
		nodetemplate.Setup,
		omnicluster.Setup,
		organizationgroup.Setup,
		organizationmembers.Setup,
		podmutation.Setup,
		rebalancingjob.Setup,
		rebalancingschedule.Setup,
		reservations.Setup,
		rolebindings.Setup,
		scalingpolicy.Setup,
		scalingpolicyorder.Setup,
		securityruntimerule.Setup,
		serviceaccount.Setup,
		serviceaccountkey.Setup,
		ssoconnection.Setup,
		workloadcustommetricsdatasource.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		aioptimizerhostedmodel.SetupGated,
		aioptimizermodelregistry.SetupGated,
		aioptimizermodelspecs.SetupGated,
		akscluster.SetupGated,
		allocationgroup.SetupGated,
		autoscaler.SetupGated,
		autoscalerpolicies.SetupGated,
		cacheconfiguration.SetupGated,
		cachegroup.SetupGated,
		cacherule.SetupGated,
		commitmententry.SetupGated,
		commitments.SetupGated,
		edgeconfiguration.SetupGated,
		edgeconfigurationdefault.SetupGated,
		edgelocation.SetupGated,
		ekscluster.SetupGated,
		eksclusterid.SetupGated,
		eksuserarn.SetupGated,
		enterprisechildorganization.SetupGated,
		enterprisegroup.SetupGated,
		enterpriserolebinding.SetupGated,
		enterpriseserviceaccount.SetupGated,
		evictor.SetupGated,
		evictoradvancedconfig.SetupGated,
		gkecluster.SetupGated,
		gkeclusterid.SetupGated,
		hibernationschedule.SetupGated,
		nodeconfiguration.SetupGated,
		nodeconfigurationdefault.SetupGated,
		nodetemplate.SetupGated,
		omnicluster.SetupGated,
		organizationgroup.SetupGated,
		organizationmembers.SetupGated,
		podmutation.SetupGated,
		rebalancingjob.SetupGated,
		rebalancingschedule.SetupGated,
		reservations.SetupGated,
		rolebindings.SetupGated,
		scalingpolicy.SetupGated,
		scalingpolicyorder.SetupGated,
		securityruntimerule.SetupGated,
		serviceaccount.SetupGated,
		serviceaccountkey.SetupGated,
		ssoconnection.SetupGated,
		workloadcustommetricsdatasource.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		aioptimizerhostedmodel.SetupWebhookWithManager,
		aioptimizermodelregistry.SetupWebhookWithManager,
		aioptimizermodelspecs.SetupWebhookWithManager,
		akscluster.SetupWebhookWithManager,
		allocationgroup.SetupWebhookWithManager,
		autoscaler.SetupWebhookWithManager,
		autoscalerpolicies.SetupWebhookWithManager,
		cacheconfiguration.SetupWebhookWithManager,
		cachegroup.SetupWebhookWithManager,
		cacherule.SetupWebhookWithManager,
		commitmententry.SetupWebhookWithManager,
		commitments.SetupWebhookWithManager,
		edgeconfiguration.SetupWebhookWithManager,
		edgeconfigurationdefault.SetupWebhookWithManager,
		edgelocation.SetupWebhookWithManager,
		ekscluster.SetupWebhookWithManager,
		eksclusterid.SetupWebhookWithManager,
		eksuserarn.SetupWebhookWithManager,
		enterprisechildorganization.SetupWebhookWithManager,
		enterprisegroup.SetupWebhookWithManager,
		enterpriserolebinding.SetupWebhookWithManager,
		enterpriseserviceaccount.SetupWebhookWithManager,
		evictor.SetupWebhookWithManager,
		evictoradvancedconfig.SetupWebhookWithManager,
		gkecluster.SetupWebhookWithManager,
		gkeclusterid.SetupWebhookWithManager,
		hibernationschedule.SetupWebhookWithManager,
		nodeconfiguration.SetupWebhookWithManager,
		nodeconfigurationdefault.SetupWebhookWithManager,
		nodetemplate.SetupWebhookWithManager,
		omnicluster.SetupWebhookWithManager,
		organizationgroup.SetupWebhookWithManager,
		organizationmembers.SetupWebhookWithManager,
		podmutation.SetupWebhookWithManager,
		rebalancingjob.SetupWebhookWithManager,
		rebalancingschedule.SetupWebhookWithManager,
		reservations.SetupWebhookWithManager,
		rolebindings.SetupWebhookWithManager,
		scalingpolicy.SetupWebhookWithManager,
		scalingpolicyorder.SetupWebhookWithManager,
		securityruntimerule.SetupWebhookWithManager,
		serviceaccount.SetupWebhookWithManager,
		serviceaccountkey.SetupWebhookWithManager,
		ssoconnection.SetupWebhookWithManager,
		workloadcustommetricsdatasource.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
