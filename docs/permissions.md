# Permissions

Reading and injecting input is the privileged part. Each OS gates it
differently, and the failure modes look nothing alike.

## macOS

Pointerdeck needs **Accessibility**: System Settings → Privacy & Security →
Accessibility, then switch the binary on. Without it, `pointerdeck` says so and exits
rather than running deaf.

The grant is bound to the binary's **code signature**, which is the detail that
costs the most time. With an ad-hoc signature (`codesign -s -`, what `make mac`
does), the requirement the system stores is the hash of the file itself. Every
rebuild is a different hash, so every rebuild is a stranger, and the permission
has to be granted again — often after removing the stale entry with the minus
button, because two entries with the same name cannot be told apart by eye.

With a **self-signed certificate** instead, the stored requirement becomes the
identifier plus the certificate leaf, and it survives rebuilds. Make one once
in Keychain Access → Certificate Assistant → Create a Certificate, as a
self-signed code signing certificate, then:

```bash
make dev POINTERDECK_SIGN=pointerdeck-dev
```

See [Development](development.md) for how that fits the debug loop.

## Windows

Nothing to grant, but two limits are structural:

**A low-level hook in an ordinary process does not see elevated windows.** If
the server has to send keys to an elevated window, run Pointerdeck elevated too.
Otherwise the keys simply go nowhere, with no error anywhere.

**`ctrl+alt+del` and `win+l` can never be intercepted.** They are the secure
attention sequence; the OS handles them before any hook runs. This is a
security property, not a gap to work around.

### The lock screen

The lock screen lives on a separate, secure desktop that ordinary processes
cannot touch. Reaching it needs a service, which is what `pointerdeck service install`
sets up:

```bash
pointerdeck service install     # asks for elevation
pointerdeck service status
pointerdeck service remove
```

The service itself cannot do the work either — services live in session 0,
which sees nobody's screen. What it does is create a system process *inside* the
session of whoever is at the machine, and that process reaches both desktops,
the ordinary one and the secure one. It is recreated when the user switches or
when it dies.

## Linux

There is no capture on Linux — `pointerdeck server` refuses. A board in USB gadget mode
can act as a **client**, replaying onto another machine over `/dev/hidg*`,
because there it *is* the keyboard and mouse rather than watching one.
