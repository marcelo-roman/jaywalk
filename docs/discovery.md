# Discovery

The server announces itself as `_jaywalk._tcp` over mDNS, and a client with no
address goes looking:

```
$ jaywalk discover
mba              192.168.0.55:24801    mba,dell,studio
```

The client also asks the DNS for the record `_jaywalk._tcp` in the domains that
the computer already uses. Everything that answers goes to one list, in the page
Connection of the window. The same address under two names is one server.

A machine that was not added yet looks for servers too, and introduces itself to
each one. That is how it gets into the list of **Add machine** without opening a
port. Another server shows up in that list by its own announcement.

This matters most where names do not help. A Mac answers to `name.local` out of
the box; a Windows machine does not announce its own name at all. With Jaywalk
announcing, it stops mattering which side the server is on.

## What it is, and is not

The responder is Jaywalk's own — `internal/mdns`, no library — and it answers only
for names under `_jaywalk._tcp`. That is deliberate: it has to live alongside
Bonjour on macOS and whatever Windows already has, without claiming to be a
general responder for the machine.

**Discovery is not trust.** Whoever answers only states an address. Anyone
without a key does not get past the handshake, and a key is only given after
somebody accepts on one machine and confirms on the other. A fake server on the network
makes a client try and give up, and nothing more.

Controls:

- `client.server: <name>` picks one when several answer.
- `server.advertise: false` turns the announcement off; clients then need
  `connect:` with an address.

The server checks the addresses of the computer every 5 seconds. When they change,
or when the network was not ready as Jaywalk started, it announces itself again.

## With the DNS of a company

mDNS does not leave the local network. Where the server is on another one, a
record in the DNS is enough, and nobody writes an address:

```
_jaywalk._tcp.example.com.  3600  IN  SRV  0 0 24801 desk.example.com.
```

The client looks in the suffixes of its network connections and in the domain of
the computer. `nslookup -type=SRV _jaywalk._tcp.example.com` shows what it will
find. The firewall of the server must allow that other network: the rule of the
installer allows only the local one.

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
