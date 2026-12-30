# Contributing

Bug reports, translations, documentation and code are accepted, in English or Portuguese.

## Before you start

| Subject | Action |
|---|---|
| Bug | Open an issue with the bug form |
| New feature | Open an issue before writing code |
| New dependency | Open an issue before adding it |
| Vulnerability | Do not open an issue. Follow [SECURITY.md](SECURITY.md) |

## Setup

Requirements: [Go](https://go.dev/dl/), in the version of `go.mod`. `make check` also requires [staticcheck](https://staticcheck.dev) and [govulncheck](https://go.dev/doc/security/vuln/).

```bash
make build      # this machine
make windows    # jaywalk.exe, from any system
make check      # gofmt, vet, linters and tests
```

Most tests do not need a second machine. See [Development](docs/development.md).

## Pull requests

1. Fork the repository and create a branch from `main`, such as `fix/wheel-speed`.
2. Make one change in **one commit**. Add a test when the behavior changes.
3. For a change visible to users, add a line under `Unreleased` in [CHANGELOG.md](CHANGELOG.md).
4. Open the pull request against `main`, with a title in the [Conventional Commits](https://www.conventionalcommits.org/) format, such as `fix: keep the wheel speed of each machine`.

To update an open pull request, amend the commit. Do not add commits and do not merge `main` into the branch:

```bash
git remote add upstream https://github.com/marcelo-roman/jaywalk.git   # once
git fetch upstream
git rebase upstream/main
git commit --amend
git push --force-with-lease
```

CI checks the title, the number of commits, the linters, the tests on Linux, Windows and macOS, and the installer. All checks must pass. For first-time contributors, a maintainer approves the CI run.

## Repository rules

- `main` accepts changes only by pull request, with squash merge. This includes the maintainers.
- The title of the pull request is the commit message. The description is the commit body.
- The branch is deleted after the merge.
- Releases are `v*` tags on `main`. Tags cannot be moved, reused or deleted. See [Releasing](docs/releasing.md).
- The rulesets in [`.github/rulesets`](.github/rulesets) enforce these rules.

## Code rules

- **Comments:** none. Names and tests describe the behavior. `docs/` contains the design decisions.
- **Tests:** the name is a sentence that describes the behavior, such as `TestAKeyThatIsTooShortOpensNothing`.
- **Packages:** `internal/platform` does not import the server, the client or the window. See [Architecture](docs/architecture.md).
- **Protocol:** document every message in [Protocol](docs/protocol.md). A new message uses the next number. An incompatible change increments `wire.Version`.
- **Security:** a change in the handshake, the pairing or the validation of received data requires a test with invalid or malicious input.
- **Secrets:** never write a secret or a key to the log, to an error or to the screen.
- **Interface texts:** in `internal/i18n`, in English, Portuguese and Spanish. A test fails if a translation is missing.
- **System calls:** use `uintptr(unsafe.Pointer(...))` only inside the call arguments. See [Development](docs/development.md#pointers-in-system-calls).

## Writing rules

These rules apply to interface texts, documentation, commits and pull requests.

- Write code, commits and documentation in English.
- Use short sentences and standard technical terms. Use the same term for the same concept: **server** and **client**.
- State what happens and what to do. Do not use wordplay, metaphors or unnecessary explanations.
- Labels contain the name of the action or the setting. Errors contain the problem and the solution.

## New language

Open an issue first. A language requires:

1. Window and menus: a new entry in `internal/i18n/i18n.go`, in `Tongues` and in `For`.
2. Installer: language and messages in `installer/jaywalk.iss`.
3. Microsoft Store package: a folder in `installer/msix/Strings`.
4. Privacy policy: `docs/privacy.<language>.md`.

## License

Contributions are licensed under the [MIT License](LICENSE). Participants must follow the [code of conduct](CODE_OF_CONDUCT.md).
