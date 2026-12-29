# Discovery

The server announces itself as `_jaywalk._tcp` over mDNS, and a client with no
address goes looking:

```
$ jaywalk discover
mba              192.168.0.55:24801    mba,dell,studio
```

This matters most where names do not help. A Mac answers to `name.local` out of
the box; a Windows machine does not announce its own name at all. With Jaywalk
announcing, it stops mattering which side the server is on.

## What it is, and is not

The responder is Jaywalk's own — `internal/mdns`, no library — and it answers only
for names under `_jaywalk._tcp`. That is deliberate: it has to live alongside
Bonjour on macOS and whatever Windows already has, without claiming to be a
general responder for the machine.

**Discovery is not trust.** Whoever answers only states an address. Anyone
without the secret does not get past the handshake. A fake server on the network
makes a client try and give up, and nothing more.

Controls:

- `client.server: <name>` picks one when several answer.
- `server.advertise: false` turns the announcement off; clients then need
  `connect:` with an address.

## Where it fails

Not every network allows it. Two traps that turn up in practice:

**A tunnel steals the multicast route.** With Tailscale, Zscaler and the like,
the route for `224.0.0.0/4` tends to point at the `utun` interface, and the
question disappears into the tunnel. Jaywalk sends on every interface for exactly
this reason, but a Wi-Fi network that filters client multicast still kills the
outbound half.

**Multicast is often one-way.** A machine can be discoverable and still be
unable to discover anyone — the announcements it sends arrive, and the ones it
asks for never come back. It looks like a broken responder and it is a broken
network path.

When either happens, `connect: <ip>` settles it, and `jaywalk server -v` shows
which interfaces the announcement actually went out on.
