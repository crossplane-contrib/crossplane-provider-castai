# crossplane-provider-castai

`crossplane-provider-castai` is a [Crossplane](https://crossplane.io/) provider
built with [Upjet](https://github.com/crossplane/upjet). It exposes the Cast AI
API as XRM-conformant managed resources using the
[Cast AI Terraform provider](https://github.com/castai/terraform-provider-castai).

## Getting Started

### Which version to install

| Provider version | Crossplane | Notes |
| --- | --- | --- |
| v1.1.0 | v2 | Latest stable release. Has cluster-scoped and namespaced kinds. |
| v0.44.0 | v1 | Last release for Crossplane v1. It gets no further releases and no security fixes. |

See the [releases page](https://github.com/crossplane-contrib/crossplane-provider-castai/releases)
for all available versions.

### Install

Replace `<version>` with the version you want to install:

```console
cat <<EOF | kubectl apply -f -
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-castai
spec:
  package: xpkg.upbound.io/crossplane-contrib/crossplane-provider-castai:<version>
EOF
```

### Configure credentials

The provider authenticates with a Cast AI API key. Store it in a secret in the
namespace where Crossplane runs (`crossplane-system` by default):

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: castai-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "api_token": "<your Cast AI API key>"
    }
```

You can also set `api_url` next to `api_token`. If it is not set, the provider
uses the provider pod's `CASTAI_API_URL`, falling back to `https://api.cast.ai`.

Create a provider config that points at the secret. Which kind you need depends
on the resources you create:

| You create | API group | Provider config | Example |
| --- | --- | --- | --- |
| Cluster-scoped resources | `castai.upbound.io` | `ProviderConfig` (cluster-scoped) | [providerconfig.yaml](examples/providerconfig/providerconfig.yaml) |
| Namespaced resources, one set of credentials | `castai.m.upbound.io` | `ClusterProviderConfig` | [clusterproviderconfig.yaml](examples/providerconfig/clusterproviderconfig.yaml) |
| Namespaced resources, credentials per namespace | `castai.m.upbound.io` | `ProviderConfig` (namespaced) | [providerconfig-namespaced.yaml](examples/providerconfig/providerconfig-namespaced.yaml) |

The cluster-scoped examples read the secret from `crossplane-system`. Change
this if your secret is in another namespace.

- A namespaced resource that does not set `spec.providerConfigRef` uses the
`ClusterProviderConfig` named `default`.
- A namespaced `ProviderConfig` accepts only the `Secret` source and always
reads the secret from its own namespace.
- Namespaced credentials must contain a non-empty `api_token`.
- If `api_url` is set for a namespaced `ProviderConfig`, it must be an `https`
URL on `api.cast.ai` or `api.<region>.cast.ai`.

### Debug logging

To enable debug logging, create a `DeploymentRuntimeConfig` and reference it
from the `Provider` through `spec.runtimeConfigRef`:

```yaml
apiVersion: pkg.crossplane.io/v1beta1
kind: DeploymentRuntimeConfig
metadata:
  name: debug-config
spec:
  deploymentTemplate:
    spec:
      selector: {}
      template:
        spec:
          containers:
            - name: package-runtime
              args:
                - --debug
---
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-castai
spec:
  package: xpkg.upbound.io/crossplane-contrib/crossplane-provider-castai:<version>
  runtimeConfigRef:
    name: debug-config
```

Replace `<version>` with the provider version you installed.

The API reference is available at
[doc.crds.dev](https://doc.crds.dev/github.com/crossplane-contrib/crossplane-provider-castai).

## Developing

### Set up

You need Go, `make`, `git`, and `python3`.

Initialize the build submodule and install the pinned version of `goimports`:

```console
make submodules
export GOTOOLCHAIN=go$(awk '$1 == "golang" {print $2}' .tool-versions)
go install golang.org/x/tools/cmd/goimports@v0.36.0
export PATH="$(go env GOPATH)/bin:$PATH"
```

Use the Go version in `.tool-versions`, which matches `GO_VERSION` in
`.github/workflows/ci.yml`.

Build `goimports` with that same Go version. Different Go versions can format
comments differently, which can cause the generation check in CI to fail.

### Generate the provider

Run the full code-generation pipeline:

```console
make generate
```

The Cast AI Terraform provider is a Go dependency of this provider. It is
compiled into the provider binary and Upjet calls its resource functions in
process. The provider image contains neither the Terraform CLI nor a Terraform
provider plugin.

The Terraform CLI is only used by `make generate` to dump the provider schema
into `config/schema.json`.

Every resource is generated twice:

- As a cluster-scoped kind in the `castai.upbound.io` API group, using
`apis/cluster` and `config/cluster`.
- As a namespaced kind in the `castai.m.upbound.io` API group, using
`apis/namespaced` and `config/namespaced`.

Files starting with `zz_`, everything in `package/crds`, and the contents of
`examples-generated` are generated. Do not normally edit them by hand.

### Build and test

```console
go build ./...
go test ./config/... ./internal/...
```

Before opening a pull request, also run:

```console
make lint
```

Run `make generate` a second time and check that it produces no additional
changes. CI fails if the generated files are out of date.

### Run locally

Run the provider against a Kubernetes cluster:

```console
make run
```

Build the binary:

```console
make build
```

Build, push, and install the provider package:

```console
make all
```

## Updating the Cast AI Terraform provider

### 1. Update the provider version

Update `TERRAFORM_PROVIDER_VERSION` in the `Makefile`:

```makefile
export TERRAFORM_PROVIDER_VERSION ?= <NEW_VERSION>
```

For example:

```makefile
export TERRAFORM_PROVIDER_VERSION ?= 10.6.0
```

### 2. Regenerate

```console
make generate
```

The generation pipeline:

1. Resolves the selected release tag to a commit and pins the Cast AI Terraform
provider Go module to that commit.
2. Uses the Terraform CLI to write the selected provider's schema to
`config/schema.json`.
3. Removes the old documentation checkout and clones the documentation from
the selected provider tag.
4. Runs `hack/transform-schema.py`.
5. Regenerates the APIs, controllers, CRDs, examples, and other generated
artifacts for both scopes.

The Go module is pinned to a commit because the upstream module path has no
major-version suffix. Go cannot select these releases directly by their tags.

The `pull-docs` target always starts with a fresh documentation checkout. You
do not need to delete `.work/castai/castai` before running generation.

### 3. Add or remove resource configuration

If the new version introduces Terraform resources:

- Add each resource to `ExternalNameConfigs` in `config/external_name.go`.
- Create `config/cluster/<resource>/config.go`.
- Create the corresponding `config/namespaced/<resource>/config.go`.
- Reference cluster API types in the cluster configuration and namespaced API
types in the namespaced configuration.
- Register both `Configure` functions in `config/provider.go`.
- If the resource uses the Terraform Plugin Framework upstream, add it to
`frameworkResources` in `config/provider.go`.

Framework resources are listed in `Resources()` in
`castai/provider_framework.go`. SDK v2 resources are listed in `ResourcesMap`
in `castai/provider.go`.

`TestEveryTerraformResourceIsConfigured` fails and names any upstream resource
that has not been configured.

If the new version removes Terraform resources:

- Remove their entries from `ExternalNameConfigs`.
- Remove their imports and `Configure` calls from `config/provider.go`.
- Remove their configuration packages under `config/cluster` and
`config/namespaced`.
- Remove their old generated API, controller, and CRD files.
- Rerun `make generate`.

Upjet does not always remove every artifact belonging to a resource that has
disappeared upstream. Check the resulting diff for stale resource references.

### 4. Check compatibility

Do not rely only on a successful build. Check the upstream changes for:

- Fields that became required or were removed.
- Fields that became `ForceNew`.
- Resources that were removed.
- Resources that moved between the Terraform Plugin SDK v2 and the Terraform
Plugin Framework.
- Fields the API returns but users do not set.

Upjet can copy API-returned fields into `spec.forProvider`. If users do not
control those fields, add them to `LateInitializer.IgnoredFields` in both
resource scopes.

Add or update tests for compatibility overrides and other custom behavior in
`config/`.

### 5. Verify the result

```console
go build ./...
go test ./config/... ./internal/...
make lint
```

Run generation again and confirm that it is reproducible:

```console
make generate
```

Review the final diff, including deleted files, before opening a pull request.

## Report a bug

To report a bug, suggest an improvement, or request a feature, open an
[issue](https://github.com/crossplane-contrib/crossplane-provider-castai/issues).

For security problems, follow [SECURITY.md](SECURITY.md) instead of posting the
details in a public issue.
