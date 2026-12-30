# Security

Jaywalk allows one machine to control the mouse and keyboard of others. This page describes
how to report a vulnerability and the security model.

## Report a vulnerability

Do not open a public issue. Use [Report a vulnerability](https://github.com/marcelo-roman/jaywalk/security/advisories/new). Include the version, the system and the steps to reproduce.

You receive an answer within one week. The fix is published in a new version, with an advisory. Your name is included if you want.

## Supported versions

Only the latest version receives fixes. Installed copies update automatically.

## Security model

- **Authentication:** each machine has its own key, created during pairing after both screens show the same code. The shared secret, for manual setup, has at least 16 characters.
- **Encryption:** each connection uses temporary keys. A recorded connection cannot be decrypted later with a stolen machine key.
- **Control:** the server can type and click on its clients. A client accepts commands only from the server that it was paired with.
- **Server change:** a machine that was the server keeps the keys of the others. To revoke them, remove that machine and pair the others again.
- **Clipboard and files:** all machines in an arrangement share the clipboard and can send files. Received files are saved only in the configured folder and do not replace existing files. Each machine can disable both.
- **Privileges:** Jaywalk runs with the permissions of the user and has no service. It does not reach the lock screen or the UAC prompt.
- **Updates:** installed from the releases of this repository. See [Updates](docs/architecture.md#updates).

## Checks

- Tests on Linux, Windows and macOS for every change, with the race detector on Linux.
- [staticcheck](https://staticcheck.dev) and [govulncheck](https://go.dev/doc/security/vuln/) for every change and once a week.
- Each release includes `SHA256SUMS.txt`, a [build attestation](docs/releasing.md#attestation) and a list of components (`Jaywalk-<version>-sbom.cdx.json`, [CycloneDX](https://cyclonedx.org)).

[Protocol](docs/protocol.md) describes the handshake and the pairing.
