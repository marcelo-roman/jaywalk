# Protocol

One TCP connection per client for the mouse and the keyboard, and a second one for
the clipboard and files, both sealed end to end. Everything below is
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

The magic is `PDCK` for a machine that has a key, and `JWPR` for one that has none
yet and is only there to be [added](#pairing).

A peer whose magic does not match is not Jaywalk. A peer whose version does not
match fails with `ErrVersion`, naming both versions, because two machines
running different builds is the common cause.

The two nonces are concatenated **client half first**, and that 32-byte salt
feeds HKDF-SHA256 over the key of the client, producing two AES-256-GCM keys from
two different info strings:

```
c2s = HKDF(key, salt, "jaywalk v1 client to server")
s2c = HKDF(key, salt, "jaywalk v1 server to client")
```

Each direction gets its own key, so a frame can never be replayed back at its
sender. There is no certificate and no identity beyond the key: whoever holds it
is trusted, which is why the files are written `0600` and why discovery alone
proves nothing.

The client does not say which key it uses. The server tries the ones it knows on
the first frame, and the one that opens it says which machine this is. A machine
can only use the name that its key belongs to. The shared secret, for machines
set up by hand, opens the door to any name that has no key of its own and was not
deleted. A key that nobody knows opens nothing, and the server hangs up.

## Pairing

A machine with no key looks for the servers on the network and connects to each
one as a stranger. So the machine that is added needs no open port. A stranger
never reaches the mouse, the keyboard or the files: it is a separate conversation
that only knows the messages below.

Both sides exchange X25519 public keys, and everything after that is sealed. That
keeps out whoever only listens, but not whoever sits in the middle, talking to
both. The code is for that:

```
server                                         machine
  Here  ───────────────  name, version  ─────────────── Here
  Invite ── SHA-256 of a random number A ──▶
         ◀──────────── random number B ──────────────── Nonce
  Nonce ─────────── random number A ───────▶   checks A against the Invite
  code = f(conversation, A, B)                 code = f(conversation, A, B)
         ◀──────── a person accepted ────────────────── Consent
  a person confirmed that the code is the same
  Grant ─────────── the new key ───────────▶   writes it down
         ◀───────────────────────────────────────────── Kept
```

The conversation is the hash of both greetings and both public keys. Somebody in
the middle has two conversations, one with each side, so the two screens show
different codes. They cannot look for numbers that make them equal either: A is
fixed before B is known, and B is sent before A is shown. What is left is luck, one
in a million, and a machine takes one invitation every 3 seconds.

The key is 256 bits, new for each machine, and never leaves the two of them. If
`Kept` does not arrive, the server throws the key away.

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
| 1 | `Hello` | client → server | name, desktop rect, version, one rect per monitor, keyboard layout |
| 2 | `Welcome` | server → client | the server's name, and a ticket for the second connection |
| 3 | `Enter` | server → client | absolute landing point, and the rect the pointer may walk in |
| 4 | `Leave` | server → client | nothing; the pointer is going home |
| 5 | `Mouse` | server → client | absolute X, Y |
| 6 | `Button` | server → client | button number, up or down |
| 7 | `Wheel` | server → client | DX, DY |
| 8 | `Key` | server → client | HID usage, up or down, modifier state, the character and whether it is a dead key |
| 9 | `Reset` | server → client | release everything held |
| 10 | `Ping` | server → client | a stamp |
| 11 | `Pong` | client → server | the same stamp |
| 12 | `Bye` | either | a clean goodbye |
| 13 | `Layout` | server → client | the arrangement as text, one screen per line |
| 14 | `MouseRel` | server → client | relative DX, DY |
| 15 | `Pos` | client → server | where the pointer actually ended up |
| 16 | `State` | client → server | whether the client is paused |
| 17 | `Share` | client → server | name and ticket; the first message of a second connection |
| 18 | `Offer` | either | the start of a transfer: what it is, its size and the names |
| 19 | `Answer` | either | accepted, or why not |
| 20 | `Chunk` | either | up to 32 KB of a transfer |
| 21 | `Done` | either | the end of a transfer, or the reason it stopped |
| 22 | `Removed` | server → client | this machine was deleted; its key no longer works |
| 23 | `Here` | either | pairing: name, version and whether it is a server |
| 24 | `Invite` | server → machine | pairing: the hash of the number of the server |
| 25 | `Nonce` | either | pairing: a random number |
| 26 | `Consent` | machine → server | pairing: accepted or refused |
| 27 | `Grant` | server → machine | pairing: the new key, and the port of the server |
| 28 | `Kept` | machine → server | pairing: the key was written down |

A side that does not know a message ignores it, and the fields that were added
later are optional. Versions of Jaywalk that differ in these still work together.

### Why `Key` carries modifiers

The usage says which physical key moved; `Mods` says what the server believes is
held right now. A client that missed a key-down — it connected mid-chord, or a
frame arrived while it was starting — would otherwise stay stuck with a phantom
shift. On every key the client reconciles its own modifier state against `Mods`
before replaying, which makes the stuck-modifier class of bug impossible rather
than rare.

### Why `Key` carries a character

The same key makes different characters on different layouts. The server sends
both, and the client compares the character with the one its own layout would
make. When they are equal, the key is replayed as it is, so programs that look at
keys see a normal keyboard. When they are not, the client types the character.

### Why a second connection

TCP delivers in order. A file in the same connection would hold every movement of
the mouse behind it. The ticket is random, belongs to one client and proves that
the second connection comes from the same machine as the first.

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
