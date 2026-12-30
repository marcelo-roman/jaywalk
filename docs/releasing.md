# Releasing

Versions follow [Semantic Versioning](https://semver.org/). The tag sets the version: no code changes are needed.

1. Move the `Unreleased` items to a section with the new version and date, in [CHANGELOG.md](../CHANGELOG.md).
2. Tag `main` and push the tag:

   ```bash
   git switch main && git pull
   git tag -a v1.1.0 -m "Jaywalk 1.1.0"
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
    test --> publish[Publish release,<br/>SHA256SUMS.txt and SBOM]
```

- Release notes come from `CHANGELOG.md`.
- A tag with a suffix, such as `v1.1.0-beta.1`, creates a pre-release. Without its own section, it uses the notes of the final version or `Unreleased`.
- Installed copies look for the latest release every 12 hours and install it on their own. They compare the installer with `SHA256SUMS.txt`, and never take a pre-release.
- Never move or reuse a tag. If a release is broken, publish a new version.
- macOS has no package yet: it is installed with `go install`.

## Signing

The workflow signs the program, the uninstaller and the installer when the repository has a certificate in [SignPath](https://signpath.org). Without one, it builds them unsigned and SmartScreen may show a warning. See the [code signing policy](code-signing.md).

To turn it on:

1. [Apply](https://signpath.org/apply) to SignPath Foundation, which is free for open source projects that already have a release. It asks for two-factor authentication in GitHub and in SignPath, and for some public reputation: a new project may be refused, and may apply again later. Its [terms](https://signpath.org/terms) are met by the code signing policy, the link to it in the README and in each release, and the privacy page of the installer. Keep them.
2. In SignPath, create the project `jaywalk`, the signing policy `release-signing` and the artifact configurations `app` and `setup`, from the files in [`installer/signpath`](../installer/signpath). Link the project to GitHub as a trusted build system.
3. In the repository, create the variable `SIGNPATH_ORGANIZATION_ID` and the secret `SIGNPATH_API_TOKEN`.
4. Update the text about signing in the README and in the policy.

A release then waits twice for an approval in SignPath: for the program and for the installer. The job fails if any file ends up without a valid signature. Pre-releases are not signed.

## Microsoft Store

The package is built on Windows and sent by hand in [Partner Center](https://aka.ms/submitwindowsapp). The release workflow does not touch it.

1. Check that `Identity` and `PublisherDisplayName` in [`installer/msix/AppxManifest.xml`](../installer/msix/AppxManifest.xml) are the ones in **Product management > Product identity** of Partner Center.
2. Build it with Go and [winapp](https://github.com/microsoft/winappcli), from the tag of the release. The Store only accepts a version higher than the last one.

   ```powershell
   winget install Microsoft.winappcli --source winget
   $env:STATISTICS_KEY = '<the variable of the repository>'
   ./scripts/build-package.ps1 -Version 1.0.0
   ```

   It leaves `dist/Jaywalk-<version>-store.msixbundle`, for x64 and ARM64. Without the key, the package neither asks about statistics nor sends them.
3. Try it. With Developer Mode on, `Add-AppxPackage -Register publish/msix/x64/AppxManifest.xml` installs it from its folder. Close the installed Jaywalk first: only one opens at a time.
4. Send the `.msixbundle`. It is not signed, because the Store signs it.

What is different in the package is in [Architecture](architecture.md#package-of-the-microsoft-store). After changing the logo, create the icons again with `winapp manifest update-assets docs/images/logo.svg --manifest installer/msix/AppxManifest.xml`, and delete the `app.ico` it adds.

## Statistics

The variable `STATISTICS_KEY` of the repository has the key of the app in [Aptabase](https://aptabase.com). Without it, neither the installer nor the window asks, and nothing is sent. The key is not a secret: it is inside the program that everyone downloads. What may be sent is in [Privacy](privacy.md).

## What it is made of

Each release has `Jaywalk-<version>-sbom.cdx.json`: the modules inside the program
for Windows and the version of Go that built it, in [CycloneDX](https://cyclonedx.org).
The CI makes it with [cyclonedx-gomod](https://github.com/CycloneDX/cyclonedx-gomod),
and any tool that follows dependencies, such as Dependency-Track, reads it.

## Attestation

Each file also gets a [build attestation](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations), which proves that it came from this repository. Check it with:

```bash
gh attestation verify <file> --repo marcelo-roman/jaywalk
```
