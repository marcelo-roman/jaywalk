# Code signing policy

**Current state:** the installers are not signed yet. The [release workflow](../.github/workflows/release.yml) signs them as soon as the project has a certificate. The package of the Microsoft Store is signed by Microsoft.

Signed releases: free code signing provided by [SignPath.io](https://about.signpath.io), certificate by [SignPath Foundation](https://signpath.org). Windows shows *SignPath Foundation* as the publisher.

## What is signed

- `jaywalk.exe`
- The installer and the uninstaller

## How

Only a tag of this repository, built by its own workflow on GitHub, can be signed. No one signs a file made on their computer. A person approves each request after checking the tag and the result of the tests.

| Role | Who |
| --- | --- |
| Committers and reviewers | [Marcelo Roman](https://github.com/marcelo-roman) |
| Approvers | [Marcelo Roman](https://github.com/marcelo-roman) |

## Privacy

This program will not transfer any information to other networked systems unless specifically requested by the user or the person installing or operating it. The exceptions are the checks for new versions and the usage statistics, which start only after a yes. See [Privacy](privacy.md).

## Check a file

In PowerShell, `Get-AuthenticodeSignature <file>` shows who signed it. Signed or not, every file of a release can be checked with its hash in `SHA256SUMS.txt`, and with:

```bash
gh attestation verify <file> --repo marcelo-roman/jaywalk
```
