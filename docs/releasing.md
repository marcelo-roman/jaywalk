# Releasing

Versions follow [Semantic Versioning](https://semver.org/). The tag sets the version: no code changes are needed.

1. Move the `Unreleased` items to a section with the new version and date, in [CHANGELOG.md](../CHANGELOG.md).
2. Tag `main` and push the tag:

   ```bash
   git switch main && git pull
   git tag -a v1.1.0 -m "Jaywalk 1.1.0"
   git push origin v1.1.0
   ```

The [release workflow](../.github/workflows/release.yml) builds and publishes the version:

```mermaid
flowchart LR
    tag[Tag v*] --> ci[Tests on Linux,<br/>Windows and macOS]
    tag --> notes[Check release notes]
    ci --> installer[Build x64 and ARM64<br/>installers and .zip]
    notes --> installer
    ci --> archives[Build .tar.gz for<br/>Linux and macOS]
    notes --> archives
    installer --> test[Install, open, update<br/>and uninstall x64]
    archives --> script[Install with<br/>install.sh]
    script --> publish
    test --> publish[Publish release,<br/>SHA256SUMS.txt and SBOM]
```

- Release notes come from `CHANGELOG.md`.
- A tag with a suffix, such as `v1.1.0-beta.1`, creates a pre-release. Without its own section, it uses the notes of the final version or `Unreleased`.
- Installed copies check for a release every 12 hours, verify it with `SHA256SUMS.txt` and install it. Pre-releases are ignored.
- Never move or reuse a tag. If a release is broken, publish a new version.
- The macOS files have no Apple certificate. `install.sh` works because `curl` does not mark the file as downloaded. A file downloaded with the browser is blocked by Gatekeeper.

## Install scripts

`https://marceloroman.com.br/jaywalk/install.sh` and `install.ps1` are copies of [`scripts/install.sh`](../scripts/install.sh) and [`scripts/install.ps1`](../scripts/install.ps1) of `main`. The publication of the site copies them: publish it again after a change.

`scripts/downloads.sh` shows the downloads of each file. Each script downloads its own list of hashes, `install-sh.sha256` or `install-ps1.sha256`, so the counters of these files show the installs with a command.

## Signing

The workflow signs the program, its helper, the uninstaller and the installer when the repository has a certificate in [SignPath](https://signpath.org). Without one, it builds them unsigned and SmartScreen may show a warning. See the [code signing policy](code-signing.md).

To enable signing:

1. [Apply](https://signpath.org/apply) to SignPath Foundation, which is free for open source projects with a published release. It requires two-factor authentication in GitHub and SignPath, and public use of the project. A refused project can apply again later. The [terms](https://signpath.org/terms) require the code signing policy, its link in the README and in each release, and the privacy page of the installer.
2. In SignPath, create the project `jaywalk`, the signing policy `release-signing` and the artifact configurations `app` and `setup`, from the files in [`installer/signpath`](../installer/signpath). Link the project to GitHub as a trusted build system.
3. In the repository, create the variable `SIGNPATH_ORGANIZATION_ID` and the secret `SIGNPATH_API_TOKEN`.
4. Update the text about signing in the README and in the policy.

Each release requires two approvals in SignPath: the program and the installer. The job fails if any file ends up without a valid signature. Pre-releases are not signed.

## Microsoft Store

The package is built on Windows and submitted manually in [Partner Center](https://aka.ms/submitwindowsapp). The release workflow does not include it.

1. Check that `Identity` and `PublisherDisplayName` in [`installer/msix/AppxManifest.xml`](../installer/msix/AppxManifest.xml) match **Product management > Product identity** of Partner Center.
2. Build it with Go and [winapp](https://github.com/microsoft/winappcli), from the tag of the release. The Store only accepts a version higher than the last one.

   ```powershell
   winget install Microsoft.winappcli --source winget
   $env:STATISTICS_KEY = '<the variable of the repository>'
   ./scripts/build-package.ps1 -Version 1.0.0
   ```

   The result is `dist/Jaywalk-<version>-store.msixbundle`, for x64 and ARM64. Without the key, the package has no statistics.
3. Test it. With Developer Mode enabled, `Add-AppxPackage -Register publish/msix/x64/AppxManifest.xml` installs it from its folder. Close the installed Jaywalk first: only one can run at a time.
4. Submit the `.msixbundle`. The Store signs it.

[Architecture](architecture.md#microsoft-store-package) lists the differences of the package. After changing the logo, create the icons again with `winapp manifest update-assets docs/images/logo.svg --manifest installer/msix/AppxManifest.xml`, and delete the `app.ico` it adds.

## Statistics

The variable `STATISTICS_KEY` of the repository contains the app key of [Aptabase](https://aptabase.com). Without it, the program has no statistics. The key is not a secret, because it is included in the published program. [Privacy](privacy.md) lists the data sent.

## List of components

Each release includes `Jaywalk-<version>-sbom.cdx.json`, with the modules in the Windows program and the Go version, in [CycloneDX](https://cyclonedx.org) format. CI creates it with [cyclonedx-gomod](https://github.com/CycloneDX/cyclonedx-gomod). Tools such as Dependency-Track can import it.

## Attestation

Each file also gets a [build attestation](https://docs.github.com/actions/security-for-github-actions/using-artifact-attestations), which proves that it was built by this repository. To verify it:

```bash
gh attestation verify <file> --repo marcelo-roman/jaywalk
```
