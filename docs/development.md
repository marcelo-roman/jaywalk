# Development

## Building

```bash
make build      # this machine
make windows    # flit.exe + installer, cross-compiled from anywhere
make mac        # on the Mac itself: needs cgo
make check      # vet on linux and windows, then the tests
```

Windows cross-compiles from anywhere because it is all `syscall` with no C.
macOS does not: `internal/platform/mac.c` is real C against CoreGraphics, so
those five files are gated `//go:build darwin && cgo` and only a Mac can build
them. A `GOOS=darwin` build from elsewhere compiles the rest and silently skips
them — useful as a syntax check, not as proof.

## Testing

```bash
go test -race ./...
go test -cover ./...
```

Three layers, cheapest first:

**Unit, pure.** `geom`, `layout`, `hid`, `wire`, `config`, `setup` are tables and
arithmetic with no I/O. A bug here is cheapest to find, so this is where the
most tests live.

**Unit, with a fake device.** `internal/platform/fake` is a keyboard and mouse
made of channels. `internal/client` uses it to assert what a message replays as
— that a swapped key arrives swapped, that a modifier the client missed is
pressed before the key that needed it, that nothing is replayed before the
pointer has arrived.

**Integration, both halves over TCP.** `internal/server/server_test.go` and
`integration_test.go` start a real server on `127.0.0.1:0` and a real client
against it, both wired to fakes. They cross the pointer by moving into an edge
and assert what lands on the other side: crossings, typing, drags, the home and
lock hotkeys, a client that dies, a client with the wrong secret, discovery.

What has no test is what cannot have one here: `internal/platform` proper, the
Windows GUI and tray, and the installer. Those are the OS.

## Debugging in VS Code

`.vscode/launch.json` has a profile per role. On Windows, F5 works as is. On
macOS it does not, and the reason is worth knowing: `dlv` in `debug` mode
compiles a fresh binary into a temp directory on every run, so the Accessibility
grant never applies to the thing actually running.

The macOS profile therefore uses `mode: exec` over a binary built beforehand at
a fixed path:

```bash
make dev FLIT_SIGN=flit-dev
```

That builds with `-gcflags "all=-N -l"` — no inlining, no optimisation, so
variables survive to the breakpoint — and signs with a stable identity. See
[Permissions](permissions.md) for why the identity matters.

## Two traps specific to input hooks

**Do not breakpoint inside the Windows capture.** The `WH_MOUSE_LL` and
`WH_KEYBOARD_LL` callbacks have 300 ms (`LowLevelHooksTimeout`). Stop longer
than that and Windows removes the hook **without saying anything**: flit stays
alive, capturing nothing. It looks exactly like a bug in the capture logic and
it is the debugger.

**Breakpointing the client is safe.** A client only injects — no tap, no hook —
so stopping it freezes nothing. This is why debugging the client half is
comfortable on both platforms, and the server half is not.

On macOS the same shape of problem exists for the event tap: pausing inside the
tap callback with input grabbed means the keyboard is yours and the debugger's
at the same time. `home_hotkey` cannot save you there, because the process that
would handle it is the stopped one.

## Layout of the code

See [Architecture](architecture.md) for what each package owns. The rule that
keeps it honest: nothing under `internal/platform` reaches up, and the server
and client see it only through `Capture` and `Injector`.

## Style

No comments. What a reader needs belongs either in the name or in `docs/`. Code
that cannot be understood from its names is code to rewrite, not to annotate.
