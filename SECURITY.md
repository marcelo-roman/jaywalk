# Security

Jaywalk lets one machine type and click on another, so a weakness in it matters.

## Reporting a weakness

Do not open a public issue. Use [Report a vulnerability](https://github.com/marcelo-roman/jaywalk/security/advisories/new), which only the maintainer reads. Say which version, which system, and how to make it happen.

You get an answer within a week. A fix comes out as a new version, and the advisory is published with it and with your name, if you want it there.

## Which versions get fixes

The latest one. Installed copies update on their own.

## What Jaywalk trusts

- A machine is who its key says. Keys are made when a machine is added, after two people saw the same code on both screens, and each machine has its own. The shared secret, for machines set up by hand, has at least 16 characters.
- Each connection has numbers of its own, thrown away at the end, so a recording cannot be opened later with a key that leaked.
- The machine that has the mouse and keyboard can type and click on the others. That is what the program is for, and it is why a machine only obeys the server it was added to.
- A machine that had the mouse and keyboard knows the keys of the others, and keeps knowing them after it hands over. Delete it and add the others again to change them.
- The machines of one arrangement share the clipboard, and can send files to each other. Files only land in the folder chosen for them, never replace one that is there, and both can be switched off on each machine.
- There is no service: everything runs as the person who is signed in, so the lock screen and the windows that ask for an administrator are out of reach.
- Updates come from the releases of this repository. See [Updates](docs/architecture.md#updates).

## What is checked on every change

- Tests on Linux, Windows and macOS, with the race detector on Linux.
- [staticcheck](https://staticcheck.dev) and [govulncheck](https://go.dev/doc/security/vuln/), also once a week without any change, so a weakness found later in Go or in a dependency shows up.
- Each release has `SHA256SUMS.txt`, a [build attestation](docs/releasing.md#attestation) and the list of what the program is made of, `Jaywalk-<version>-sbom.cdx.json`, in [CycloneDX](https://cyclonedx.org).

How the machines trust each other is in [Protocol](docs/protocol.md).
