# Releasing

Versions follow [Semantic Versioning](https://semver.org/). The tag sets the version: no code changes are needed.

1. Move the `Unreleased` items to a section with the new version and date, in [CHANGELOG.md](../CHANGELOG.md).
2. Tag `main` and push the tag:

   ```bash
   git switch main && git pull
   git tag -a v1.1.0 -m "Pointerdeck 1.1.0"
   git push origin v1.1.0
   ```

The [release workflow](../.github/workflows/release.yml) does the rest:

```mermaid
flowchart LR
    tag[Tag v*] --> ci[Tests on Linux,<br/>Windows and macOS]
    tag --> notes[Check release notes]
    ci --> installer[Build x64 and ARM64<br/>installers and .zip]
    notes --> installer
    installer --> test[Install, open, update<br/>and uninstall x64]
    test --> publish[Publish release<br/>and SHA256SUMS.txt]
```

- Release notes come from `CHANGELOG.md`.
- A tag with a suffix, such as `v1.1.0-beta.1`, creates a pre-release. Without its own section, it uses the notes of the final version or `Unreleased`.
- Never move or reuse a tag. If a release is broken, publish a new version.
- macOS has no package yet: it is installed with `go install`.

## Signing

The installers are not signed yet. SmartScreen may show a warning on first run.

[SignPath Foundation](https://signpath.org/terms) signs open source projects for free, but only the ones that already have a release. After the first one, apply there. Once approved, the program is signed before the installer is built, and the installer after it.

Each file also gets a [build attestation](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations), which proves that it came from this repository. Check it with:

```bash
gh attestation verify <file> --repo marcelo-roman/pointerdeck
```
