# Protocol

One TCP connection per client for the mouse and the keyboard, and a second one for
the clipboard and files, both sealed end to end. Everything below is
`internal/wire`.

## Handshake

Both sides send the same 21 bytes at once, then read the other's:

```
 0      3  4        5                     20
┌────────┬──┬─────────────────────────────┐
│ "PDCK" │ 2│  16 random bytes (nonce)    │
└────────┴──┴─────────────────────────────┘
  magic   version
```

The magic is `PDCK` for a machine that has a key, and `JWPR` for one that has none
yet and is only there to be [added](#pairing).

A peer whose magic does not match is not Jaywalk. A peer whose version does not
match fails with `ErrVersion`, naming both versions, because two machines
running different builds is the common cause.

Then both sides send an X25519 public key, made for this connection alone and
thrown away with it, and work out the number that only the two of them can
(`dh`). The conversation is the hash of what was said so far, **client half first**:

```
conversation = SHA-256("jaywalk session v2" ‖ client greeting ‖ server greeting
                       ‖ client public key ‖ server public key)
c2s = HKDF-SHA256(dh ‖ key, conversation, "jaywalk v2 client to server")
s2c = HKDF-SHA256(dh ‖ key, conversation, "jaywalk v2 server to client")
```

Each direction gets its own AES-256-GCM key, so a frame can never be replayed back
at its sender. The key of the machine says who it is, and the numbers of the
connection keep what was said: somebody who recorded the traffic and gets hold of
the key later still cannot read the recording, and listening alone gives nothing to
try guesses against.

There is no certificate and no identity beyond the key: whoever holds it is
trusted, which is why the files are written `0600` and why discovery alone proves
nothing. A machine that connects to somebody who pretends to be the server gives
that somebody one frame to try guesses against, so a shared secret that a person
typed has to be long: fewer than 16 characters is refused, and the ones that
Jaywalk makes have 256 bits. The keys of pairing are always made by Jaywalk.

The client does not say which key it uses. The server tries the ones it knows on
the first frame, and the one that opens it says which machine this is. A machine
can only use the name that its key belongs to. The shared secret, for machines
set up by hand, opens the door to any name that has no key of its own and was not
deleted. A key that nobody knows opens nothing, and the server hangs up. So does a
key that is empty or shorter than 32 characters, which is never tried.

A name has to be readable alone. The other monitors of `laptop` are called
`laptop-2`, `laptop-3` and so on, so a machine called `laptop-2` is turned away
with `Refused` while `laptop` is known, and the other way around. One of the two
needs another name.

The server greets 64 connections at a time that have not shown a key yet, and
closes the ones beyond that at once.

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

The conversation is the hash of both greetings and both public keys, and the code
is six digits taken from the hash of the conversation, A and B themselves. Somebody
in the middle has two conversations, one with each side, so the two screens show
different codes. They cannot look for numbers that make them equal either: A is
fixed before B is known, and B is sent before A is shown, so neither side can work
out the code while it can still choose its number. Both numbers have exactly 32
bytes; anything else ends the attempt. What is left is luck, one in a million, and a
machine takes one invitation every 3 seconds.

A machine only shows the question when it is free: a client that is connected to
its server, and a server that already has another machine on its desk, answer no
without asking anybody. The question shows the address that asks. A server keeps at
most 32 strangers waiting, two from the same address, and a name that is waiting
cannot be taken by another address.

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
| 3 | `Enter` | server → client | absolute landing point, the rect the pointer may walk in, and the state of Caps Lock, Num Lock and Scroll Lock when the server knows it |
| 4 | `Leave` | server → client | nothing; the pointer is going home |
| 5 | `Mouse` | server → client | absolute X, Y |
| 6 | `Button` | server → client | button number, up or down |
| 7 | `Wheel` | server → client | DX, DY |
| 8 | `Key` | server → client | HID usage, or `0x8000` + scan code (`0x0100` for extended) for a key without one, up or down, modifier state, the character and whether it is a dead key |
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
| 26 | `Consent` | machine → server | pairing: accepted or refused. From the server to a client, later on: its request for the mouse and keyboard was refused |
| 27 | `Grant` | server → machine | pairing: the new key, and the port of the server |
| 28 | `Kept` | machine → server | pairing: the key was written down |
| 29 | `Lead` | server → client | this client is the server from now on: the arrangement, the settings of each machine and the keys of the others |
| 30 | `Ready` | client → server | it is listening, and on which port, or why it cannot |
| 31 | `Moved` | server → client | another machine has the mouse and keyboard now: its name and its address |
| 32 | `Ask` | client → server | this machine wants the mouse and keyboard |
| 33 | `Lock` | server → client | lock the session of this machine |
| 34 | `Refused` | server → client | this machine is not let in, and why: `1` is a name that reads as a monitor of another machine, which is named |

A side that does not know a message ignores it, and the fields that were added
later are optional. Versions of Jaywalk that differ in these still work together.

### The arrangement

`Layout` is text, so the window of a client can draw the desk without knowing how
the server keeps it. A line is one of:

```
aos 0 0 1920 1080 desktop        a screen: marks, x, y, width, height, name
o 1920 240 1366 768 notebook
x 4000 900 1280 800 studio
n Living room<TAB>notebook       the name that a machine has on the desk
m 0 0 1920 1080 desktop          a monitor of the server, when it has several
```

The marks are `a` for where the pointer is, `o` for connected, `p` for paused, `s`
for the server, `x` for switched off, and `-` when none applies. A line that a
client does not know is skipped.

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

### Handing the mouse and keyboard over

The server can stop being the server and let one of its clients take its place,
without anybody pairing again:

```
old server                     the client that takes over            the other clients
  Lead ── the plan ─────────▶  writes it down and starts listening
       ◀───────────── Ready ─  the port, or why not
  Moved ──────────────────────────────────────────────────────────▶  look for the new server
  becomes a client of it
```

The plan is the arrangement, the settings of each machine and the keys of the other
machines, so each of them is let in by the new server with the key it already has.
The key between the two machines that trade places stays the same and is used the
other way around. `Lead` and `Moved` only come from the server and inside the sealed
connection: a machine obeys them from the server it already trusts, and from nobody
else. The new server is trusted by the others because it shows the key that only the
old server and each of them had.

The client reads the plan before it changes anything. Names that cannot be shown,
a key that is not a key, a secret that is too short, an address or a shortcut that
makes no sense, or a desk without the client itself, and the answer is `Ready` with
the reason: nothing is written.

If `Ready` does not arrive in 10 seconds, or says no, nothing changes.

A machine that had the mouse and keyboard keeps knowing the keys of the others. It
was trusted with them, and handing over does not take that back. Deleting that
machine and adding the others again makes new keys.

A client asks with `Ask`. The server shows the question to a person, who allows or
refuses. A refusal goes back as `Consent`, and the same machine is not asked about
again for a minute.

### Liveness

The server sends `Ping` every 2s and gives up on a client after 8s. Giving up
means the pointer comes home: a frozen client must never keep the keyboard.
