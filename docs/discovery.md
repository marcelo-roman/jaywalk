# Discovery

The server announces the service `_jaywalk._tcp` with mDNS. A client without a
configured address searches for it:

```
$ jaywalk discover
mba              192.168.0.55:24801    mba,dell,studio
```

The client also queries the DNS record `_jaywalk._tcp` in the domains configured on the
computer. The results form one list, in **Settings > Connection**. The same address with
two names is one server.

A machine that is not paired connects to each server found and waits. The list of **Add
machine** shows these machines, so they do not need an open port. Other servers appear in
the list through their own announcement.

## Security

Discovery provides only an address. A connection requires a valid key, and a key is
created only when a user accepts on one machine and confirms on the other. A false server
on the network causes failed connection attempts and has no other effect.

The mDNS responder (`internal/mdns`) answers only for `_jaywalk._tcp`. It works together
with Bonjour and the Windows responder.

## Settings

| Setting | Effect |
|---|---|
| `client.server: <name>` | Selects one server when several answer |
| `client.connect: <address>` | Uses a fixed address, without discovery |
| `server.advertise: false` | Disables the announcement. Clients need `connect` |

The server checks its network addresses every 5 seconds and repeats the announcement when
they change.

## Corporate DNS

mDNS works only on the local network. For a server on another network, create an SRV
record:

```
_jaywalk._tcp.example.com.  3600  IN  SRV  0 0 24801 desk.example.com.
```

The client searches the DNS suffixes of the network connections and the domain of the
computer. To check the record:

```
nslookup -type=SRV _jaywalk._tcp.example.com
```

The firewall rule created by the installer allows only the local network. Allow the other
network on the server.

## Problems

| Cause | Symptom |
|---|---|
| VPN or tunnel (Tailscale, Zscaler) with the route for `224.0.0.0/4` | Queries go to the tunnel. Jaywalk sends on all interfaces to avoid this |
| Wi-Fi network that filters multicast between clients | No server is found |
| Multicast in only one direction | Other machines find this one, but it does not find them |

Solution: set `client.connect` with the address of the server. `jaywalk server -v` shows
the interfaces used by the announcement.
