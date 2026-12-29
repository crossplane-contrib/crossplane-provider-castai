# Provider crossplane-provider-castai

`crossplane-provider-castai` is a [Crossplane](https://crossplane.io/) provider that
is built using [Upjet](https://github.com/crossplane/upjet) code
generation tools and exposes XRM-conformant managed resources for the
Cast AI API.

## Getting Started

### Which version to install

| Provider version | Crossplane | Notes |
|---|---|---|
| v1.1.0 | v2 | Latest stable release. Has cluster-scoped and namespaced kinds. |
| v0.44.0 | v1 | Last release for Crossplane v1. It gets no further releases and no security fixes. |

Versions are listed on the [releases page](https://github.com/crossplane-contrib/crossplane-provider-castai/releases).

### Install

Replace `<version>` with the version you chose above:
```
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
namespace Crossplane runs in (`crossplane-system` by default):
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

`api_url` can be set next to `api_token`. It is optional. When it is not set,
the provider pod's `CASTAI_API_URL` is used, and `https://api.cast.ai` if that
is not set either.

Then create a provider config that points at the secret. Which kind you need
depends on the resources you create:

| You create | API group | Provider config | Example |
|---|---|---|---|
| Cluster-scoped resources | `castai.upbound.io` | `ProviderConfig` (cluster-scoped) | [providerconfig.yaml](examples/providerconfig/providerconfig.yaml) |
| Namespaced resources, one set of credentials | `castai.m.upbound.io` | `ClusterProviderConfig` | [clusterproviderconfig.yaml](examples/providerconfig/clusterproviderconfig.yaml) |
| Namespaced resources, credentials per namespace | `castai.m.upbound.io` | `ProviderConfig` (namespaced) | [providerconfig-namespaced.yaml](examples/providerconfig/providerconfig-namespaced.yaml) |

The cluster-scoped examples read the secret from `crossplane-system`. Change it if
your secret is in another namespace.

- A namespaced resource that does not set `spec.providerConfigRef` uses the
  `ClusterProviderConfig` named `default`.
- A namespaced `ProviderConfig` accepts only the `Secret` source and always
  reads the secret from its own namespace. The secret must contain a non-empty
  `api_token`. If `api_url` is set, it must be an `https` URL on `api.cast.ai`
  or `api.<region>.cast.ai`.

### Debug logging

To run the provider with debug logging, create a `DeploymentRuntimeConfig` and
reference it from the `Provider` via `spec.runtimeConfigRef`:
```
cat <<EOF | kubectl apply -f -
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
EOF
```

You can see the API reference [here](https://doc.crds.dev/github.com/crossplane-contrib/crossplane-provider-castai).

## Developing

Update the submodules, such as the common build scripts:
```console
make submodules
```

Run code-generation pipeline:
```console
make generate
```

The [Cast AI Terraform provider](https://github.com/castai/terraform-provider-castai)
is a Go dependency of this provider (see `go.mod`). It is compiled into the
provider binary and Upjet calls its resource functions in process, so the
provider image contains no Terraform CLI and no Terraform provider plugin. The
Terraform CLI is only downloaded by `make generate`, to dump the provider
schema into `config/schema.json`.

Every resource is generated twice: as a cluster-scoped kind in the
`castai.upbound.io` API group (`apis/cluster`, `config/cluster`) and as a
namespaced kind in the `castai.m.upbound.io` API group (`apis/namespaced`,
`config/namespaced`).

Run against a Kubernetes cluster:

```console
make run
```

Build, push, and install:

```console
make all
```

Build binary:

```console
make build
```

### Updating to a New Terraform Provider Version

To regenerate the Crossplane provider against a new version of the
[Terraform Cast AI provider](https://github.com/castai/terraform-provider-castai):

1. **Update the version in the `Makefile`**:

   ```makefile
   export TERRAFORM_PROVIDER_VERSION ?= <NEW_VERSION>        # e.g. 9.22.0
   ```

2. **Initialize submodules** (first time only):

   ```console
   make submodules
   ```

3. **Regenerate**:

   ```console
   rm -rf .work/castai/castai
   make generate
   ```

   Delete `.work/castai/castai` first, as shown. The Makefile clones the
   upstream docs only when that directory is missing, so a clone left over
   from another version would otherwise be reused.

   This pins the `github.com/castai/terraform-provider-castai` Go module to
   the commit of the new release tag (`make go.mod.tfprovider`), runs
   `terraform providers schema` to produce `config/schema.json`, clones the
   upstream docs, runs `hack/transform-schema.py`, and then runs the Upjet
   code-generation pipeline and regenerates deepcopy helpers, CRDs, and other
   artifacts for both scopes.

   The module is pinned to a commit because its module path has no `/v9`
   suffix, so Go cannot select the release by its tag.

4. **If the new version introduces new Terraform resources**, you also need to:
   - Add an external name entry in `config/external_name.go`.
   - Create a resource config package under `config/cluster/<resource>/config.go`
     and a copy under `config/namespaced/<resource>/config.go`. Reference types
     point at `apis/cluster/...` in the first and `apis/namespaced/...` in the
     second.
   - Register both `Configure` functions in `config/provider.go`.
   - If the resource is implemented with the Terraform Plugin Framework
     upstream (it is listed in `Resources()` in `castai/provider_framework.go`
     rather than in `ResourcesMap` in `castai/provider.go`), add it to
     `frameworkResources` in `config/provider.go`.

5. **Build and verify**:

   ```console
   go build ./...
   go test ./config/... ./internal/...
   ```

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/crossplane-contrib/crossplane-provider-castai/issues).
