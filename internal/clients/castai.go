/*
Copyright 2021 Upbound Inc.
*/

package clients

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/castai/terraform-provider-castai/castai"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	terraformsdk "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	tjresource "github.com/crossplane/upjet/v2/pkg/resource"
	"github.com/crossplane/upjet/v2/pkg/terraform"

	clusterv1beta1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/v1beta1"
	"github.com/crossplane-contrib/crossplane-provider-castai/config"
)

const (
	// error messages
	errNoProviderConfig      = "no providerConfigRef provided"
	errGetProviderConfig     = "cannot get referenced ProviderConfig"
	errTrackUsage            = "cannot track ProviderConfig usage"
	errResolveProviderConfig = "cannot resolve provider config"
	errExtractCredentials    = "cannot extract credentials"
	errUnmarshalCredentials  = "cannot unmarshal castai credentials as JSON"
	errConfigureProvider     = "cannot configure the CAST AI Terraform provider"
	errNotTerraformed        = "managed resource is not a Terraformed resource"
	errNamespacedSource      = "a namespaced ProviderConfig only supports the Secret credentials source"
	errNamespacedNoToken     = "the credentials of a namespaced ProviderConfig must contain a non-empty api_token"
	errNamespacedAPIURL      = "the api_url of a namespaced ProviderConfig must be an https URL on api.cast.ai or api.<region>.cast.ai"
	apiToken                 = "api_token"
	apiURL                   = "api_url"
)

// TerraformSetupBuilder builds a terraform.SetupFn that configures the CAST AI
// Terraform provider compiled into this binary. Neither the Terraform CLI nor
// a provider plugin process is involved: Upjet calls the provider's resource
// functions in process with the setup returned here. tfProviderVersion is the
// CAST AI Terraform provider release reported in the API user agent.
func TerraformSetupBuilder(tfProviderVersion string) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return ps, errors.Wrap(err, errResolveProviderConfig)
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]string{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}
		if usesNamespacedProviderConfig(mg) {
			if err := checkNamespacedCredentials(creds); err != nil {
				return ps, err
			}
		}

		// Set credentials in Terraform provider configuration.
		ps.Configuration = map[string]any{}

		if v, ok := creds[apiToken]; ok {
			ps.Configuration[apiToken] = v
		}

		if v, ok := creds[apiURL]; ok {
			ps.Configuration[apiURL] = v
		}

		// The upstream provider validates the API token with an API call
		// every time it is configured, so only the half of the provider that
		// serves this resource is set up.
		tr, ok := mg.(tjresource.Terraformed)
		if !ok {
			return ps, errors.New(errNotTerraformed)
		}
		if config.IsFrameworkResource(tr.GetTerraformResourceType()) {
			// Resources built on the Terraform Plugin Framework: Upjet
			// configures this provider instance with ps.Configuration every
			// time it connects.
			ps.FrameworkProvider = castai.NewFrameworkProvider(tfProviderVersion)
			return ps, nil
		}

		// Resources built on the Terraform Plugin SDK v2: Upjet expects the
		// provider meta (the CAST AI API clients) of a configured provider.
		ps.Meta, err = configureSDKProvider(ctx, tfProviderVersion, ps.Configuration)
		return ps, errors.Wrap(err, errConfigureProvider)
	}
}

// configureSDKProvider configures an SDK v2 provider instance and returns its
// meta. A new instance is configured on every call because the meta holds API
// clients bound to the credentials of one ProviderConfig, and a provider
// instance keeps a single meta.
func configureSDKProvider(ctx context.Context, tfProviderVersion string, cfg map[string]any) (any, error) {
	p := castai.Provider(tfProviderVersion)
	// The API clients outlive this call, so they must not be tied to the
	// cancellation of the context of the reconcile that created them.
	diags := p.Configure(context.WithoutCancel(ctx), terraformsdk.NewResourceConfigRaw(cfg))
	if err := firstError(diags); err != nil {
		return nil, err
	}
	return p.Meta(), nil
}

// firstError returns the first error diagnostic as an error, if there is one.
func firstError(diags diag.Diagnostics) error {
	for _, d := range diags {
		if d.Severity != diag.Error {
			continue
		}
		if d.Detail == "" {
			return errors.New(d.Summary)
		}
		return errors.Errorf("%s: %s", d.Summary, d.Detail)
	}
	return nil
}

// usesNamespacedProviderConfig reports whether mg is configured by a
// namespaced ProviderConfig, as opposed to a ClusterProviderConfig or a
// cluster-scoped ProviderConfig.
func usesNamespacedProviderConfig(mg resource.Managed) bool {
	m, ok := mg.(resource.ModernManaged)
	if !ok {
		return false
	}
	ref := m.GetProviderConfigReference()
	return ref != nil && ref.Kind == namespacedv1beta1.ProviderConfigKind
}

// castaiAPIHost matches the hosts of the CAST AI API: api.cast.ai and the
// regional api.<region>.cast.ai. IP literals, IPv6 zones and other cast.ai
// hosts do not match.
var castaiAPIHost = regexp.MustCompile(`^api\.([a-z0-9-]+\.)?cast\.ai$`)

// checkNamespacedCredentials checks the credentials of a namespaced
// ProviderConfig, which users of a single namespace control.
//
// The token must be their own: the upstream provider replaces a missing or
// empty token with CASTAI_API_TOKEN from the provider pod's environment. The
// API URL, when set, must be an https URL on a CAST AI API host, so that
// neither that token nor any secret the provider reads on the namespace's
// behalf is sent to a server of the namespace's choosing, and so that the
// provider cannot be made to connect to other hosts its pod can reach.
// Without an API URL the upstream provider uses CASTAI_API_URL from the
// provider pod, or the default.
func checkNamespacedCredentials(creds map[string]string) error {
	if strings.TrimSpace(creds[apiToken]) == "" {
		return errors.New(errNamespacedNoToken)
	}
	raw := strings.TrimSpace(creds[apiURL])
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return errors.New(errNamespacedAPIURL)
	}
	if !castaiAPIHost.MatchString(strings.ToLower(u.Hostname())) {
		return errors.New(errNamespacedAPIURL)
	}
	return nil
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // cluster-scoped resources are still served
		return resolveLegacy(ctx, crClient, managed)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, client client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // cluster-scoped resources are still served
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New("provider config type is not a client.Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		// A namespaced ProviderConfig may only read credentials from a
		// secret in its own namespace, whatever its secret reference says.
		// The other sources read the provider pod's environment or files.
		if pcSpec.Credentials.Source != xpv2.CredentialsSourceSecret {
			return nil, errors.New(errNamespacedSource)
		}
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, &namespacedv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
