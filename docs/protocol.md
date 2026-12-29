# Protocol

One TCP connection per client, sealed end to end. Everything below is
`internal/wire`.

## Handshake

Both sides send the same 21 bytes at once, then read the other's:

```
 0      3  4        5                     20
┌────────┬──┬─────────────────────────────┐
│ "PDCK" │ 1│  16 random bytes (nonce)    │
└────────┴──┴─────────────────────────────┘
  magic   version        salt half
```

A peer whose magic does not match is not Jaywalk. A peer whose version does not
match fails with `ErrVersion`, naming both versions, because two machines
running different builds is the common cause.

The two nonces are concatenated **client half first**, and that 32-byte salt
feeds HKDF-SHA256 over the shared secret, producing two AES-256-GCM keys from
two different info strings:

```
c2s = HKDF(secret, salt, "jaywalk v1 client to server")
s2c = HKDF(secret, salt, "jaywalk v1 server to client")
```

Each direction gets its own key, so a frame can never be replayed back at its
sender. There is no certificate and no identity beyond the secret: whoever holds
the file is trusted, which is why `jaywalk keygen` writes it `0600` and why
discovery alone proves nothing.

The handshake itself is in the clear, so a wrong secret shows up on the first
frame, not here: `wire: decrypt failed, secrets do not match`.

## Frames

```
┌───────────┬──────────────────────────────────┐
│ uint32 BE │  AES-GCM(ciphertext ‖ 16B tag)   │
│  length   │                                   │
└───────────┴──────────────────────────────────┘
```

The length counts the sealed body only, and is capped at 64 KiB. The nonce is
never sent: each side derives it from its own frame counter, which both sides
increment in lockstep. A dropped or reordered frame therefore breaks the stream
rather than being silently accepted — correct for a transport that is already
ordered by TCP.

`SetNoDelay(true)` is on. Every message is small and latency is the whole point.

## Messages

The first byte of the plaintext is the type.

| # | Message | Direction | Carries |
|---|---|---|---|
| 1 | `Hello` | client → server | name, desktop rect, version, one rect per monitor |
| 2 | `Welcome` | server → client | the server's name |
| 3 | `Enter` | server → client | absolute landing point, and the rect the pointer may walk in |
| 4 | `Leave` | server → client | nothing; the pointer is going home |
| 5 | `Mouse` | server → client | absolute X, Y |
| 6 | `Button` | server → client | button number, up or down |
| 7 | `Wheel` | server → client | DX, DY |
| 8 | `Key` | server → client | HID usage, up or down, modifier state |
| 9 | `Reset` | server → client | release everything held |
| 10 | `Ping` | server → client | a stamp |
| 11 | `Pong` | client → server | the same stamp |
| 12 | `Bye` | either | a clean goodbye |
| 13 | `Layout` | server → client | the arrangement as text, one `from>side>to` per line |
| 14 | `MouseRel` | server → client | relative DX, DY |
| 15 | `Pos` | client → server | where the pointer actually ended up |

### Why `Key` carries modifiers

The usage says which physical key moved; `Mods` says what the server believes is
held right now. A client that missed a key-down — it connected mid-chord, or a
frame arrived while it was starting — would otherwise stay stuck with a phantom
shift. On every key the client reconciles its own modifier state against `Mods`
before replaying, which makes the stuck-modifier class of bug impossible rather
than rare.

### Why both `Mouse` and `MouseRel`

`Mouse` is absolute and authoritative: it is what the server computed inside the
client's rect. `MouseRel` carries the raw device delta, before any acceleration
curve, so the client can apply its own sensitivity once instead of inheriting
the server's. `Pos` closes the loop — the client reports where the pointer truly
landed, because a client desktop can refuse a coordinate (a display went away,
or the OS clamped it).

The client sends `Pos` for every move that ends on an edge, which is where the
server decides to cross, and at most every 50 ms anywhere else. Answering all of
them would double the traffic of a 1000 Hz mouse for nothing.

Moves that are already waiting to be sent, or already received, become one with
the sum of their deltas. Nothing waits for company: a move that is alone goes at
once, and a move never passes a key or a button.

### Liveness

The server sends `Ping` every 2s and gives up on a client after 8s. Giving up
means the pointer comes home: a frozen client must never keep the keyboard.
