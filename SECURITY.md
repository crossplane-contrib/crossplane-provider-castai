# Security Policy

## Reporting a vulnerability

Please do not report security vulnerabilities in public issues.

Report them privately through GitHub: on this repository, open the **Security** tab, choose **Advisories**, then **Report a vulnerability**.

Include:
- The provider version, and the Crossplane and Kubernetes versions.
- Steps to reproduce the issue.
- What an attacker could do with it.
- Any logs or screenshots, with credentials removed.

The maintainers in [OWNERS.md](OWNERS.md) will acknowledge your report and keep you informed while it is fixed.

## Scope

This provider includes the [CAST AI Terraform provider](https://github.com/castai/terraform-provider-castai) and [Upjet](https://github.com/crossplane/upjet). If the vulnerability is in one of them, report it here anyway: the maintainers will pass it on to the right project. Vulnerabilities in Crossplane itself go to the [Crossplane security process](https://github.com/crossplane/crossplane/security/policy).

## Supported versions

Security fixes are released for the latest release only. Once v1.0.0 is released, v0.x releases no longer receive security fixes.
