# Security Policy

## Reporting a vulnerability

Do not put details of a vulnerability in a public issue, pull request or discussion.

This repository does not have a private report form yet. To report a vulnerability:

1. Open a [bug report](https://github.com/crossplane-contrib/crossplane-provider-castai/issues/new?template=bug_report.yaml) with the title `Security: private contact request`.
2. Write `withheld` in the required text fields. Do not say what the vulnerability is or which resource it affects.
3. A maintainer will reply and arrange a private way to send the details.

When you have a private channel, include:
- The provider version, and the Crossplane and Kubernetes versions.
- Steps to reproduce the issue.
- What an attacker could do with it.
- Any logs or screenshots, with credentials removed.

The maintainers in [OWNERS.md](OWNERS.md) will acknowledge your report and keep you informed while it is fixed.

## Scope

This provider includes the [Cast AI Terraform provider](https://github.com/castai/terraform-provider-castai) and [Upjet](https://github.com/crossplane/upjet). If the vulnerability is in one of them, report it here anyway: the maintainers will pass it on to the right project. Vulnerabilities in Crossplane itself go to the [Crossplane security process](https://github.com/crossplane/crossplane/security/policy). Vulnerabilities in the Cast AI platform, such as its API or console, are not handled here. Report them to Cast AI directly.

## Supported versions

Security fixes are released for the latest release only. v0.x releases no longer receive security fixes.
