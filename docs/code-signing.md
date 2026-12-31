# Code signing policy

**Current state:** the installers are not signed yet. The [release workflow](../.github/workflows/release.yml) will sign them when the project has a certificate. The package of the Microsoft Store is signed by Microsoft.

Signed releases: free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org). Windows shows *SignPath Foundation* as the publisher.

## What is signed

- `jaywalk.exe`
- `jaywalk-input.exe`, the helper for [administrator windows](permissions.md#administrator-windows)
- The installer and the uninstaller

## How

Only files built by the GitHub workflow of this repository, from a tag, are signed. Files built on a personal computer are not signed. An approver checks the tag and the test results before each signature.

| Role | Who |
| --- | --- |
| Committers and reviewers | [Marcelo Roman](https://github.com/marcelo-roman) |
| Approvers | [Marcelo Roman](https://github.com/marcelo-roman) |

## Privacy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it. The exceptions are the check for new versions and the usage statistics, which require consent. See [Privacy](privacy.md).

## Verify a file

`Get-AuthenticodeSignature <file>` shows the signature in PowerShell. All files of a release, signed or not, can be verified with `SHA256SUMS.txt` and with:

```bash
gh attestation verify <file> --repo marcelo-roman/jaywalk
```
