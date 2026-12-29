/*
Copyright 2021 Upbound Inc.
*/

package config

import (
	// Note(turkenh): we are importing this to embed provider schema document
	_ "embed"

	"github.com/castai/terraform-provider-castai/castai"
	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	conversiontfjson "github.com/crossplane/upjet/v2/pkg/types/conversion/tfjson"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/pkg/errors"

	aioptimizerhostedmodelCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/aioptimizerhostedmodel"
	aioptimizermodelregistryCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/aioptimizermodelregistry"
	aioptimizermodelspecsCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/aioptimizermodelspecs"
	aksclusterCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/akscluster"
	allocationgroupCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/allocationgroup"
	autoscalerCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/autoscaler"
	autoscalerpoliciesCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/autoscalerpolicies"
	cacheconfigurationCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/cacheconfiguration"
	cachegroupCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/cachegroup"
	cacheruleCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/cacherule"
	commitmentCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/commitment"
	commitmentsCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/commitments"
	edgeconfigurationCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/edgeconfiguration"
	edgeconfigurationdefaultCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/edgeconfigurationdefault"
	edgelocationCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/edgelocation"
	eksclusterCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/ekscluster"
	eksclusteridCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/eksclusterid"
	eksuserarnCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/eksuserarn"
	enterprisechildorganizationCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/enterprisechildorganization"
	enterprisegroupCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/enterprisegroup"
	enterpriserolebindingCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/enterpriserolebinding"
	enterpriseserviceaccountCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/enterpriseserviceaccount"
	evictorCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/evictor"
	evictoradvancedconfigCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/evictoradvancedconfig"
	gkeclusterCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/gkecluster"
	gkeclusteridCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/gkeclusterid"
	hibernationscheduleCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/hibernationschedule"
	nodeconfigurationCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/nodeconfiguration"
	nodeconfigurationdefaultCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/nodeconfigurationdefault"
	nodetemplateCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/nodetemplate"
	omniclusterCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/omnicluster"
	organizationgroupCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/organizationgroup"
	organizationmembersCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/organizationmembers"
	podmutationCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/podmutation"
	rebalancingjobCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/rebalancingjob"
	rebalancingscheduleCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/rebalancingschedule"
	reservationsCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/reservations"
	rolebindingsCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/rolebindings"
	securityruntimeruleCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/securityruntimerule"
	serviceaccountCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/serviceaccount"
	serviceaccountkeyCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/serviceaccountkey"
	ssoconnectionCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/ssoconnection"
	workloadcustommetricsdatasourceCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/workloadcustommetricsdatasource"
	workloadscalingpolicyCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/workloadscalingpolicy"
	workloadscalingpolicyorderCluster "github.com/crossplane-contrib/crossplane-provider-castai/config/cluster/workloadscalingpolicyorder"
	aioptimizerhostedmodelNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/aioptimizerhostedmodel"
	aioptimizermodelregistryNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/aioptimizermodelregistry"
	aioptimizermodelspecsNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/aioptimizermodelspecs"
	aksclusterNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/akscluster"
	allocationgroupNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/allocationgroup"
	autoscalerNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/autoscaler"
	autoscalerpoliciesNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/autoscalerpolicies"
	cacheconfigurationNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/cacheconfiguration"
	cachegroupNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/cachegroup"
	cacheruleNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/cacherule"
	commitmentNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/commitment"
	commitmentsNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/commitments"
	edgeconfigurationNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/edgeconfiguration"
	edgeconfigurationdefaultNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/edgeconfigurationdefault"
	edgelocationNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/edgelocation"
	eksclusterNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/ekscluster"
	eksclusteridNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/eksclusterid"
	eksuserarnNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/eksuserarn"
	enterprisechildorganizationNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/enterprisechildorganization"
	enterprisegroupNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/enterprisegroup"
	enterpriserolebindingNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/enterpriserolebinding"
	enterpriseserviceaccountNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/enterpriseserviceaccount"
	evictorNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/evictor"
	evictoradvancedconfigNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/evictoradvancedconfig"
	gkeclusterNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/gkecluster"
	gkeclusteridNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/gkeclusterid"
	hibernationscheduleNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/hibernationschedule"
	nodeconfigurationNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/nodeconfiguration"
	nodeconfigurationdefaultNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/nodeconfigurationdefault"
	nodetemplateNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/nodetemplate"
	omniclusterNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/omnicluster"
	organizationgroupNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/organizationgroup"
	organizationmembersNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/organizationmembers"
	podmutationNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/podmutation"
	rebalancingjobNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/rebalancingjob"
	rebalancingscheduleNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/rebalancingschedule"
	reservationsNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/reservations"
	rolebindingsNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/rolebindings"
	securityruntimeruleNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/securityruntimerule"
	serviceaccountNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/serviceaccount"
	serviceaccountkeyNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/serviceaccountkey"
	ssoconnectionNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/ssoconnection"
	workloadcustommetricsdatasourceNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/workloadcustommetricsdatasource"
	workloadscalingpolicyNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/workloadscalingpolicy"
	workloadscalingpolicyorderNamespaced "github.com/crossplane-contrib/crossplane-provider-castai/config/namespaced/workloadscalingpolicyorder"
	"github.com/crossplane-contrib/crossplane-provider-castai/internal/version"
)

const (
	resourcePrefix = "castai"
	modulePath     = "github.com/crossplane-contrib/crossplane-provider-castai"

	rootGroupCluster    = "castai.upbound.io"
	rootGroupNamespaced = "castai.m.upbound.io"
)

//go:embed schema.json
var providerSchema string

//go:embed provider-metadata.yaml
var providerMetadata string

// frameworkResources lists the resources the CAST AI Terraform provider
// implements with the Terraform Plugin Framework. Every other resource is
// implemented with the Terraform Plugin SDK v2. Upjet needs to know which is
// which because it drives the two through different in-process clients. A
// resource listed here that the upstream provider does not serve from its
// framework provider makes NewProvider panic, so a stale entry cannot go
// unnoticed.
var frameworkResources = map[string]struct{}{
	"castai_autoscaler_policies":        {},
	"castai_commitment":                 {},
	"castai_edge_configuration":         {},
	"castai_edge_configuration_default": {},
	"castai_edge_location":              {},
	"castai_omni_cluster":               {},
}

// IsFrameworkResource reports whether the CAST AI Terraform provider
// implements the named resource with the Terraform Plugin Framework.
func IsFrameworkResource(name string) bool {
	_, ok := frameworkResources[name]
	return ok
}

// includeLists splits the configured resources into the ones reconciled
// through the Terraform Plugin SDK v2 and the ones reconciled through the
// Terraform Plugin Framework. Names are suffixed with $ because the lists are
// matched as regular expressions.
func includeLists() (sdk, framework []string) {
	for name := range ExternalNameConfigs {
		if IsFrameworkResource(name) {
			framework = append(framework, name+"$")
			continue
		}
		sdk = append(sdk, name+"$")
	}
	return sdk, framework
}

// jsonSchemaProvider returns an SDK v2 provider whose resource schemas are
// read from the embedded JSON schema instead of the provider's Go code.
//
// It is used for code generation only. The JSON schema does not tell integers
// from floats, so every number in the generated APIs is a float64. Generating
// from the Go schema would turn the integers among them into int64 and change
// the type of those fields in the CRDs that are already in use.
func jsonSchemaProvider() *schema.Provider {
	ps := tfjson.ProviderSchemas{}
	if err := ps.UnmarshalJSON([]byte(providerSchema)); err != nil {
		panic(errors.Wrap(err, "cannot unmarshal the Terraform JSON schema"))
	}
	if len(ps.Schemas) != 1 {
		panic(errors.Errorf("there should exactly be 1 provider schema but there are %d", len(ps.Schemas)))
	}
	p := &schema.Provider{}
	for _, v := range ps.Schemas {
		p.ResourcesMap = conversiontfjson.GetV2ResourceMap(v.ResourceSchemas)
	}
	// The sync auth token of castai_sso_connection must stay out of the
	// generated connection details mapping. Cast AI issues the token once,
	// when synchronization is turned on, and never returns it again, so
	// upstream Read keeps it from the previous state. Upjet rebuilds that
	// state from status.atProvider, which cannot hold the token (it is an
	// actual secret, so it cannot be kept in status like the TXT record), and
	// after a provider restart Read writes an empty value. Upjet publishes
	// connection details from that state on every observe, and the publisher
	// applies them as a JSON merge patch, which would overwrite the token in
	// the connection secret with an empty string. Without a mapping entry
	// nothing is published from a stale state, and the token is published
	// from config only while the state still holds one (see publishSyncAuthToken
	// in the ssoconnection configuration).
	//
	// This schema is only used for code generation. The reconciliation schema
	// is the provider's own Go schema and keeps the attribute, so upstream
	// Create and Read are unaffected.
	//
	// Upjet's CLI-based client restores sensitive observation values from the
	// connection secret (GetSensitiveObservation); its in-process client does
	// not as of v2.5.1. When it does, this removal and publishSyncAuthToken
	// can go.
	if res, ok := p.ResourcesMap["castai_sso_connection"]; ok {
		delete(res.Schema, "sync_auth_token")
	}
	return p
}

// providerOptions returns the options shared by the cluster-scoped and the
// namespaced provider configuration. The CAST AI Terraform provider is linked
// into this binary and called in process, so no resource is reconciled through
// the Terraform CLI and the CLI include list is empty.
//
// generation selects the schema the SDK v2 resources are configured with: the
// JSON schema when generating code, the provider's own Go schema, which Upjet
// calls to reconcile, otherwise.
func providerOptions(rootGroup string, generation bool) []ujconfig.ProviderOption {
	sdkProvider := castai.Provider(version.TerraformProviderVersion)
	if generation {
		sdkProvider = jsonSchemaProvider()
	}
	sdk, framework := includeLists()
	return []ujconfig.ProviderOption{
		ujconfig.WithRootGroup(rootGroup),
		ujconfig.WithIncludeList([]string{}),
		ujconfig.WithTerraformPluginSDKIncludeList(sdk),
		ujconfig.WithTerraformPluginFrameworkIncludeList(framework),
		ujconfig.WithTerraformProvider(sdkProvider),
		ujconfig.WithTerraformPluginFrameworkProvider(castai.NewFrameworkProvider(version.TerraformProviderVersion)),
		ujconfig.WithFeaturesPackage("internal/features"),
		ujconfig.WithDefaultResourceOptions(
			ExternalNameConfigurations(),
		),
	}
}

// GetProvider returns the configuration of the cluster-scoped resources.
// generation must be true when the configuration is used to generate code and
// false when it is used to reconcile resources.
func GetProvider(generation bool) *ujconfig.Provider {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		providerOptions(rootGroupCluster, generation)...)

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		aioptimizerhostedmodelCluster.Configure,
		aioptimizermodelregistryCluster.Configure,
		aioptimizermodelspecsCluster.Configure,
		aksclusterCluster.Configure,
		allocationgroupCluster.Configure,
		autoscalerCluster.Configure,
		autoscalerpoliciesCluster.Configure,
		cacheconfigurationCluster.Configure,
		cachegroupCluster.Configure,
		cacheruleCluster.Configure,
		commitmentCluster.Configure,
		commitmentsCluster.Configure,
		edgeconfigurationCluster.Configure,
		edgeconfigurationdefaultCluster.Configure,
		edgelocationCluster.Configure,
		eksclusterCluster.Configure,
		eksclusteridCluster.Configure,
		eksuserarnCluster.Configure,
		enterprisechildorganizationCluster.Configure,
		enterprisegroupCluster.Configure,
		enterpriserolebindingCluster.Configure,
		enterpriseserviceaccountCluster.Configure,
		evictorCluster.Configure,
		evictoradvancedconfigCluster.Configure,
		gkeclusterCluster.Configure,
		gkeclusteridCluster.Configure,
		hibernationscheduleCluster.Configure,
		nodeconfigurationCluster.Configure,
		nodeconfigurationdefaultCluster.Configure,
		nodetemplateCluster.Configure,
		omniclusterCluster.Configure,
		organizationgroupCluster.Configure,
		organizationmembersCluster.Configure,
		podmutationCluster.Configure,
		rebalancingjobCluster.Configure,
		rebalancingscheduleCluster.Configure,
		reservationsCluster.Configure,
		rolebindingsCluster.Configure,
		securityruntimeruleCluster.Configure,
		serviceaccountCluster.Configure,
		serviceaccountkeyCluster.Configure,
		ssoconnectionCluster.Configure,
		workloadcustommetricsdatasourceCluster.Configure,
		workloadscalingpolicyCluster.Configure,
		workloadscalingpolicyorderCluster.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}

// GetProviderNamespaced returns the configuration of the namespaced resources.
// generation must be true when the configuration is used to generate code and
// false when it is used to reconcile resources.
func GetProviderNamespaced(generation bool) *ujconfig.Provider {
	opts := append(providerOptions(rootGroupNamespaced, generation),
		ujconfig.WithExampleManifestConfiguration(ujconfig.ExampleManifestConfiguration{
			ManagedResourceNamespace: "crossplane-system",
		}))
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata), opts...)

	for _, configure := range []func(provider *ujconfig.Provider){
		// add custom config functions
		aioptimizerhostedmodelNamespaced.Configure,
		aioptimizermodelregistryNamespaced.Configure,
		aioptimizermodelspecsNamespaced.Configure,
		aksclusterNamespaced.Configure,
		allocationgroupNamespaced.Configure,
		autoscalerNamespaced.Configure,
		autoscalerpoliciesNamespaced.Configure,
		cacheconfigurationNamespaced.Configure,
		cachegroupNamespaced.Configure,
		cacheruleNamespaced.Configure,
		commitmentNamespaced.Configure,
		commitmentsNamespaced.Configure,
		edgeconfigurationNamespaced.Configure,
		edgeconfigurationdefaultNamespaced.Configure,
		edgelocationNamespaced.Configure,
		eksclusterNamespaced.Configure,
		eksclusteridNamespaced.Configure,
		eksuserarnNamespaced.Configure,
		enterprisechildorganizationNamespaced.Configure,
		enterprisegroupNamespaced.Configure,
		enterpriserolebindingNamespaced.Configure,
		enterpriseserviceaccountNamespaced.Configure,
		evictorNamespaced.Configure,
		evictoradvancedconfigNamespaced.Configure,
		gkeclusterNamespaced.Configure,
		gkeclusteridNamespaced.Configure,
		hibernationscheduleNamespaced.Configure,
		nodeconfigurationNamespaced.Configure,
		nodeconfigurationdefaultNamespaced.Configure,
		nodetemplateNamespaced.Configure,
		omniclusterNamespaced.Configure,
		organizationgroupNamespaced.Configure,
		organizationmembersNamespaced.Configure,
		podmutationNamespaced.Configure,
		rebalancingjobNamespaced.Configure,
		rebalancingscheduleNamespaced.Configure,
		reservationsNamespaced.Configure,
		rolebindingsNamespaced.Configure,
		securityruntimeruleNamespaced.Configure,
		serviceaccountNamespaced.Configure,
		serviceaccountkeyNamespaced.Configure,
		ssoconnectionNamespaced.Configure,
		workloadcustommetricsdatasourceNamespaced.Configure,
		workloadscalingpolicyNamespaced.Configure,
		workloadscalingpolicyorderNamespaced.Configure,
	} {
		configure(pc)
	}

	pc.ConfigureResources()
	return pc
}
