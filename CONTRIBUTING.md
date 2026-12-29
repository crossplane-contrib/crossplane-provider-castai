# Contributing

Thanks for helping improve the Cast AI provider for Crossplane. Bug reports, fixes and new resources are all welcome.

## Before you start

- For bugs and feature requests, open an [issue](https://github.com/crossplane-contrib/crossplane-provider-castai/issues) first, so the work can be discussed.
- For security problems, read [SECURITY.md](SECURITY.md) first. Do not put the details in an issue.
- Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md).

## Set up

You need Go, `make`, `git` and `python3`.

```console
make submodules
export GOTOOLCHAIN=go$(awk '/golang/ {print $2}' .tool-versions)
go install golang.org/x/tools/cmd/goimports@v0.36.0
```

Use the Go version in `.tool-versions`, which matches `GO_VERSION` in `.github/workflows/ci.yml`. The `export` above selects it, and it has to be set before goimports is installed: goimports built with a different Go version formats comments differently, and the check-diff job in CI then fails.

## How the code is laid out

- The Cast AI Terraform provider is compiled in as a Go library. Its version is `TERRAFORM_PROVIDER_VERSION` in the `Makefile`.
- Every resource exists twice: cluster-scoped (`castai.upbound.io`) and namespaced (`castai.m.upbound.io`). Hand-written configuration lives in `config/cluster/<resource>` and `config/namespaced/<resource>`. Change both.
- Files starting with `zz_`, and everything in `package/crds` and `examples-generated`, are generated. Do not edit them by hand. Run `make generate` instead.

## Before opening a pull request

```console
make generate
go build ./...
go test ./config/... ./internal/...
make lint
```

Run `make generate` a second time and check that `git status` shows no changes. CI fails if generated files are out of date.

Add or update tests for any change to `config/`.

## Commits

- Sign off every commit (`git commit -s`) to certify the [Developer Certificate of Origin](https://developercertificate.org/).
- We also recommend signing commits (`git commit -S`).
- Explain in the commit message why the change is needed, not only what changed.

## Updating the Terraform provider

Follow [Updating to a New Terraform Provider Version](README.md#updating-to-a-new-terraform-provider-version) in the README.

Delete `.work/castai/castai` before running `make generate`. The Makefile clones the upstream docs only when that directory is missing, so descriptions and examples otherwise come from whichever version was cloned first.

Beyond a successful build, check:

- Fields that became required or were removed, and fields that became `ForceNew` in the upstream source. These can break existing resources.
- Fields the API returns that users do not set. Upjet copies them into `spec.forProvider` unless they are listed in `LateInitializer.IgnoredFields`.
- New Terraform resources. `TestEveryTerraformResourceIsConfigured` fails and names each one that is not configured yet.
