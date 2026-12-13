# Play nearby: two tablets, no network

Two tablets play every two-tablet game (`kit.WayTablets`) with each other while no game room and no network
is there: on a train, at a holiday flat, in a garden. One tablet taps **Show a code**, the other taps
**Type a code** and types the six digits it sees. Then the Together tab works as with a game room: names,
invitations, Again, Another game.

Status: built on 2026-12-09 (G9a). Example names: Anna (shows the code) and Ben (types it).

## 1. The route, and why

The tablets carry a radio for nearby devices (low-energy, the kind keyboards and pens use). The system's radio
service (BlueZ 5.72 on the tablets) offers two things a program may use without pairing and without any change
that stays:

- an **advert**: a few bytes the radio repeats while the program asks for it (every 1.28 s on the tablets:
  the service's default when the advert names no interval, section 8);
- a **channel**: a connection-oriented channel with credit-based flow (L2CAP LE CoC, a socket of type
  `SOCK_SEQPACKET`) to a fixed number (PSM `0x00c5`) on the other tablet.

Play nearby uses both: the advert to be found, the channel to talk. The channel is a socket like a TCP
socket, so the game room's own HTTP and WebSocket traffic runs over it unchanged.

Rejected:

| Route | Why not |
|---|---|
| A Wi-Fi network made by one tablet (hotspot, Wi-Fi Direct) | changes the tablet's network setup; a tablet can lose its own network while it hosts; needs root tools the app should not call |
| GATT (characteristics read and written) | 20 to 500 bytes per write, slow, a service must be registered with the radio service; much more code for less |
| Classic radio sockets (RFCOMM) | need pairing on these tablets |
| A new wire format for the games | every game, the lobby and the room would need a second path; the channel carries the existing one |
| A key exchange without the code in it (version 1: X25519, then an HMAC of the code) | a stranger who got one proof of the code could try all million codes offline (review V, C-1); version 2 binds the code into the key exchange (SPAKE2, section 4) |

## 2. The room inside the helper

The tablet that shows the code runs a game room (`room.Room`, the same code as the game room on the network)
inside its helper. **No TCP port opens on a tablet in this pack.** The room's HTTP server serves one
`net.Listener` (`link/nearby.Host`) that hands it two kinds of connection:

- from the other tablet: a radio channel, after the code check, sealed (section 4);
- from this tablet's own lobby: an in-memory pipe (`net.Pipe`).

The room sees fixed addresses: `169.254.7.2` for the other tablet, `127.0.0.1` for its own tablet. Its
`Allow` and `LobbyAllow` hold exactly these two, so the room's own guards (one lobby seat per address, the
table limits) work as on the network. The room offers the two-tablet games this tablet has (`MaxTables` 4).

Both tablets use the usual lobby client (`link.Hall`) with the room address `nearby`. The link client knows
that address: it dials through the session's radio channel (`Settings.Near`, set by the helper while play
nearby runs, never saved) instead of TCP. A person can never type `nearby`
as a room address (`link.ParseAddress` refuses it), and the network room's code is unchanged: **the wire of
the room on the network is byte for byte what it was.**

A game's save keeps its room address, `nearby` too. The room of play nearby lives in the helper and ends with
the app, so after a restart such a save loads as an ended game (`link.Load`): its card says "Played nearby. It
ended when the app closed.", nothing dials, and it goes like any ended together game (Back brings the
tablet's own game back, New takes its place). It never says "The saved game did not load.".

Nothing of play nearby runs before a tap. The program never switches Bluetooth on or off, never pairs, never
changes the tablet's name or whether others can find it. Bluetooth is switched only by the person, in the
tablet's dropdown menu; when it is off, the card says so and what to do.

**Calls to the radio service.** These are all the calls the program makes on the system bus; it never writes
a property (no `Properties.Set`), and the service's calls to the program's advert object (`GetAll`, `Get`,
`Release`, `Introspect`) are answered, never made. `link/nearby/bluez_test.go` runs every use of the bus
against a stand-in bus that records each call and each property write, and fails on a call this table does
not list, on any write, and on a listed call no use makes; it also reads every call in the code.

<!-- radio-calls -->
| Call | When | What it changes |
|---|---|---|
| `org.freedesktop.DBus.Hello` | each connection to the bus | nothing |
| `org.freedesktop.DBus.AddMatch` | a search: hear the service's signals about devices | what this connection hears |
| `org.freedesktop.DBus.ObjectManager.GetManagedObjects` | the check, an advert, a search: find the adapter and read whether Bluetooth is on; the device list during a search | nothing (a read) |
| `org.freedesktop.DBus.Properties.GetAll` | a search: read a device it heard | nothing (a read) |
| `org.bluez.LEAdvertisingManager1.RegisterAdvertisement` | Show a code; again when the last channel of the other tablet closed | one advert of this connection; it ends with the connection |
| `org.bluez.LEAdvertisingManager1.UnregisterAdvertisement` | the other tablet came, Stop, the end of hosting | ends that advert |
| `org.bluez.Adapter1.SetDiscoveryFilter` | a search | the search filter of this connection only |
| `org.bluez.Adapter1.StartDiscovery` | a search | a search of this connection; it ends with the connection |
| `org.bluez.Adapter1.StopDiscovery` | the end of a search | ends that search |
<!-- /radio-calls -->

## 3. The protocol over the channel

The channel keeps message borders (SEQPACKET), the room speaks a byte stream (HTTP, WebSocket). The layers:

1. **Channel** (`l2cap_linux.go`): each read gives one packet of at most 1024 bytes (the receive MTU is set
   to 1024); the code reads packets into a buffer and gives a stream. Writes go out in pieces of the send
   MTU. A read or write interrupted by a signal is repeated.
2. **Records** (`secure.go`): a 2-byte length, then the sealed bytes (AES-256-GCM, at most 1024 plain bytes
   per record, nonce from a counter, a key per direction). A record over 1040 bytes or a record that does not
   open ends the channel; a record replayed, dropped or swapped does not open (the counter is the nonce).
   A record with no plain bytes is the **goodbye**: the session ends on purpose. Data never makes one (a
   write of nothing sends nothing), and a reader of the first version skipped an empty record, so the format
   is the same.
3. **The room's own traffic**: HTTP requests and WebSocket frames, as on the network.

The guest opens a channel for each connection the link client wants (the lobby's WebSocket, a table's
WebSocket, a request). The first channel proves the code; every later channel proves a **ticket** (16 random
bytes the host gave after the code). So the code is typed once and works once.

## 4. Finding each other, and the code

**Advert.** The service number `4fbb1cf8-a542-4658-8ed1-81008d43e2dc` with 5 bytes: the version (2) and a
4-byte tag. The tag is random for each Show a code and has nothing to do with the code, so the advert tells a
listener nothing about the code. The guest takes the one tablet it hears that shows a code at this version.
When it hears two or more, it dials none and says "Two tablets nearby show a code. Move away from the other
one, or try again in a minute." It dials that one tablet with the code; on any failure it says so and stops,
and never moves on to another address. When that tablet closes the channel before its hello (its handshake
place is taken, or it pauses after a failed try), nothing of the code went out yet, and the guest dials the
same tablet again every 250 ms until the join time ends. The guest's guess of the code (its confirmation, see
Handshake) leaves it at most once. A joined guest finds the same host again by its tag and proves itself with
the ticket, never with the code.

**Timing.**

- The host advertises only while no guest channel is open. When the last guest channel closes, it advertises
  again, so the guest finds it after a sleep or a step out of range.
- The guest searches for at most 20 s; after the first matching advert it listens 1.5 s more, to hear a
  second tablet that shows a code. The search orders what it heard by signal strength; an advert the radio
  service reports without one reads as -127, the weakest. A channel gets 15 s to open. The whole of it (search, channel, code check) ends after 30 s
  at most, with "No tablet with a code found. …" (nothing heard) or "The other tablet did not answer. …";
  Cancel ends it at once, also in the middle of a code check.
- The guest opens its ticket channels one after the other, never two at once: two calls at the same moment to
  one tablet make the radio service drop one. A ticket channel whose code check broke is tried again, up to
  three times; a channel that does not open is not (the host may be gone).
- A joined guest that does not hear its host's tag listens 5 s and tries again after 1, 2, then every 3 s;
  during play nearby the link client never goes offline and never says "Trying again" (the helper ends the
  session: the other tablet's goodbye, or section 7).
- The guest knows that the host stopped when its goodbye comes, or when a channel finds nobody listening
  there ("refused") and no advert of its tag comes while none of its own channels is open, or when the host
  refuses the ticket with a proof only the holder of the ticket can make (it answers while it stops). A
  plain "busy" or "wrong" on a ticket channel proves nothing (any tablet in range can send it): that channel
  fails, the guest does not dial that address again before a search hears the tag there or elsewhere, and the
  session goes on. When that tablet shows a new code, its old tag is gone: the guest looks for it as for a
  tablet out of range and ends after 3 minutes with "The other tablet is gone. …" (`GoneAfter`).
- The radio service tells a program about a device it already knows only when its data or signal changes a
  lot; so the search also reads the service's device list once a second.

**How the advert ends.** Each advert and each search has its own connection to the radio service. The
service drops an advert when the connection that made it closes, also when the process is killed (checked:
`kill -9` on the tablet, `ActiveInstances` 0 within a second). So when the helper ends in any way (Stop, the
app closes, the helper crashes), the tablet does not advertise and nobody listens on the channel number.
Stop also closes the listener, every channel and the room.

**Handshake** (version 2, on every channel, before anything else): SPAKE2 as RFC 9382 gives it
(P256-SHA256-HKDF-HMAC, `spake2.go`), over the code on the first channel and over the ticket on every later
one. The secret `w` comes from SHA-512 over the version, the kind (code or ticket) and the secret, reduced
modulo the group's order; the identities are "guest" and "host", each followed by the advert's tag. `w` comes
from a plain hash, not from a slow (memory-hard) one as RFC 9382 recommends for passwords: no tablet stores `w`
or anything made from the code, a code lives for one hosting, and the only way to test a guess is a live
channel, which a slow hash would not slow down (review X, N-1).

1. The guest sends its hello (39 bytes): `GPN1`, the version, the kind, and `pA = x·G + w·M` (33 bytes).
2. The host answers its hello: `GPN1`, the version, OK and `pB = y·G + w·N` (39 bytes); or a short hello of
   6 bytes, "busy" (it takes no code or ticket of this kind now) or "old" (another version), and closes.
   The host has 1 s for the guest's hello (`Hello`) and 3 s for the rest (`Handshake`).
3. Both compute the transcript TT and from it the key `Ke` and the two confirmation keys. The guest sends
   `cA = HMAC(KcA, TT)`: its one guess of the secret. It sends it only after `pB` came.
4. The host checks `cA`. It answers "wrong"; or "busy" with `HMAC(KcB, "refused" | busy | TT)` (the host
   stops and refuses a ticket it knows); or OK with `cB = HMAC(KcB, TT)` and the ticket in a sealed record
   (keys from HKDF-SHA256 over `Ke`, salted with the hash of both hellos, one key per direction). The guest
   takes no key and no ticket before `cB` checks.

`pA` and `pB` hide `w`: a point masked with `w·M` or `w·N` looks like any other. A tablet that does not
know the code learns from one run whether its one guess was right, and nothing more: there is no proof to
try codes against offline. The test vectors of RFC 9382 (its appendix) give the same `pA`, `pB`, `Ke`,
`KcA`, `KcB`, `cA` and `cB` (`TestSpake2Vectors`). The steps where the game departs from the RFC on purpose
(`w` from a plain hash with the version and the kind, the tagged names, the AAD, the compressed shares in the
hellos, the record keys and the refusal) are pinned to bytes computed a second way, by a pure-Python P-256
(`TestNearbyPinned`), and the test's own SPAKE2, which the guard tests' host uses, is checked against all four
vectors (`TestSpecAgainstRFC9382`). The ticket (128 random bits) makes a guess of the ticket
hopeless, and a refusal proved with it ends the guest's session at once; a plain refusal does not (Timing).
A tablet of version 1 sent an X25519 key in a 38-byte hello: version 2 reads its version and answers "old".

## 5. Who may join

| Guard | Value | Test (`link/nearby`) |
|---|---|---|
| The code | 6 digits from the system's random source; it works once, after that only the ticket | `TestCodes`, `TestJoinTalkAndTickets` |
| The exchange | SPAKE2 (RFC 9382, P-256) over the code or the ticket: one guess per channel, nothing to try offline. Each run draws fresh shares. The secret and the keys are bound to the version and the kind; a received point off the curve does not parse; a share that cancels the secret to the identity gives no key (the host counts a try, the guest sends no guess) | `TestSpake2Vectors`, `TestSpake2Checks`, `TestSpake2Cancels`, `TestGuardFreshShares`, `TestGuardAADCarriesTheKind` |
| One tablet | the guest refuses when it hears two tablets that show a code ("Two tablets nearby show a code. …"); it dials one tablet with the code and never another address; its guess of the code goes out at most once; a stranger heard alone, or at the real host's address, gets that one guess and nothing to search offline; a joined guest looks for its host by tag, with the ticket only | `TestTwoHostsRefused`, `TestFakeHostGetsNoProof`, `TestChainGetsNoProof`, `TestJoinOnce`, `TestRefindUsesTheTicket`, `TestRevVLoneFakeHost`, `TestRevVSameAddress` |
| Failed tries | before the guest is in, each wrong code, each caller that sends no hello within 1 s or no guess within 3 s, each that breaks off, each ticket (nobody holds one yet), each share that cancels and each hello of another version is one try, with a 1 s pause; the try and the pause are set before "old" goes out (check review X, M-1). After 10 tries hosting ends: "Too many tries to get in failed. Play nearby stopped: tap Show a code for a new code." While tries are above 0 and nobody is in, the host's card says "A tablet nearby tried to get in and did not." | `TestWrongCode`, `TestTooManyTries`, `TestPauseAfterWrongTry`, `TestSilentCaller`, `TestSilentCallerCostsATry`, `TestBrokenAndOversized`, `TestWrongTicket`, `TestHelloDeadlineAndPause`, `TestLateHellos`, `TestOtherVersion`, `TestVersionFloodEnds` |
| One locked step | the try, the pause and the freed handshake place are set in one locked step before the answer goes out: a caller right after a wrong code meets the pause; an early ticket's try is counted before its "busy", a hello of another version's before its "old". A right code whose answer does not go out is not spent; when the 10 minutes of the code ran out meanwhile, hosting ends ("Nobody typed the code. …") | `TestBookkeepingBeforeAnswer`, `TestEarlyTicketCountedBeforeBusy`, `TestVersionCountedBeforeOld`, `TestWaitWhileAnswerFails` |
| After the guest is in | a code gets "busy" at its hello, a hello of another version "old"; a wrong ticket, a silent or broken caller get a close. None counts a try and none sets the pause (check review X, H-1), and none writes a log line or changes the card. Every place under the channel cap takes a handshake. When all are taken, a caller from a radio address that holds fewer handshakes than another address takes a place of that other address (one without a hello first, else the oldest), and that handshake closes without a word or a count (review Z, M-1). A stranger who fills the cap from one radio address, at any rate, does not keep the guest's ticket channels out, in play or when it comes back: they open at the first dial; a stranger with as many addresses at once as there are places (8) or more still can (threat model; one radio can take new addresses). When the code's answer does not go out, the code is not spent, and the channels that came meanwhile close without a word or a count (review Z, N-4) | `TestAnswerFailsWithOthersInFlight`, `TestWrongTicketsKeepTheGame`, `TestSilentCallerAfterTheJoin`, `TestAfterJoinHold`, `TestWrongTicket`, `TestStrangerAfterJoinInPlay`, `TestStrangerAfterJoinComeback`, `TestStrangerFloodAfterJoin` |
| One at a time | one handshake at a time before the join; after it as many as the channel cap leaves free, and when none is free a caller from an address with fewer handshakes takes a place of the address with the most (above). A caller over that, or during the pause (set only before the join), is closed at once with no answer; the guest that meets this before the hello dials the same tablet again every 250 ms within its join time | `TestOneHandshakeAtATime`, `TestPauseAfterWrongTry`, `TestLateHellos`, `TestStrangerAfterJoinInPlay`, `TestStrangerFloodAfterJoin` |
| Busy | the host answers "busy" to a code once the guest is in or while it stops, and to a ticket before anybody is in (a try). On the code: "That tablet plays with another tablet already." On a ticket channel a plain "busy" or "wrong" fails that one channel and the session goes on; only a refusal proved with the ticket (the host stops) ends it | `TestThirdCaller`, `TestHostStops`, `TestRefindStrangerRefusal`, `TestSameAddressStrangerRefusal`, `TestProvedRefusalEnds`, `TestClosingHostProvesRefusal`, `TestGuardRefusalNeedsItsProof` |
| Calls | at most 8 channels at once (handshakes, answers on their way, and open); more are closed at once, or after the join take the place of a handshake of an address that holds more (above). A game uses up to five at once (the lobby, a table, requests) | `TestChannelCap`, `TestStrangerFloodAfterJoin` |
| Time | the hello must come within 1 s, the rest of the handshake within 3 s, or the channel closes (before the guest is in, a try); after the join a handshake whose place a caller from another address takes closes sooner. Each call to the radio service in Show a code and Type a code has 5 s; one that does not answer ends with "This tablet has no Bluetooth." | `TestHandshakeDeadline`, `TestSilentCallerCostsATry`, `TestHelloDeadlineAndPause`, `TestRadioTime` |
| Size | a hello is 39 bytes (6 for "busy" and "old"), a confirmation 32, a record at most 1040 bytes; a larger length ends the channel | `TestBrokenAndOversized`, `TestRecords` |
| Other versions | a hello with another version (also version 1's) gets "old" and the channel closes; before the guest is in it is a failed try (above); the screen says to update | `TestOtherVersion`, `TestHelloDeadlineAndPause`, `TestVersionFloodEnds` |
| Proofs and keys | the two confirmations have their own keys and identities ("guest", "host", each with the advert's tag): one sent back is refused. Each direction has its own record key; records do not open once replayed, dropped, swapped or changed | `TestReflectedProof`, `TestKeysDiffer`, `TestRecordTampered`, `TestFakeHost`, `TestGuardIDsCarryTheTag` |
| The advert's end | a code nobody types ends after 10 min; after the guest was in and its last channel closed, the host advertises again for 3 min (`GoneAfter`), never more than 5 min (`Again`), then hosting ends: "The other tablet is gone. Show a code to play again." | `TestNobodyJoins`, `TestHostingEnds` |
| Signal strength | an advert reported without one reads as -127 and goes last | `TestMissingRSSIGoesLast` |
| The bus reader | a message of at most 8 MB and 32 levels; at most 1<<18 values in a reply (the radio service's device list) and 1<<16 in any other message (a signal), counted before anything is kept; a message over a bound is read past and left out, and the connection goes on. A search takes signals only from the radio service: the unique bus name that answered `GetManagedObjects` | `TestTooManyValues`, `TestUnderBound`, `TestOversizedSkipped`, `TestSignalsOnlyFromTheService`, `TestRadioServiceCalls` |

**Threat model.**

- *What the exchange gives.* The code goes into the key exchange itself (SPAKE2). A tablet without the code
  gets, from each channel, one guess of the code: it learns whether that guess was right, and nothing it can
  try other codes against afterwards. The host allows 10 failed tries, so a stranger has 10 guesses of a
  million per code: 1 in 100,000. A guest that dials the wrong tablet gives that tablet one guess, no more.
- *A stranger in range* (a few metres, the train seat behind): sees the advert and can open channels. Before
  the guest is in, each failed try costs them a second and one of the 10: a wrong code, a call that says
  nothing (1 s for the hello, 3 s for the rest), a ticket, a hello of another version, or one that breaks
  off. After 10, hosting ends and the card has said that somebody tried. They cannot read or change anything
  of the game. What they can still do, and what it costs them:
  - *Block every join* (review V, N-8): advertise the service number with any tag. The guest hears two
    tablets and refuses ("Two tablets nearby show a code. …"), every time. It costs them one running advert
    and gains them nothing but the block; the guest can only move away. The advert does not tell a real host
    from a fake one, so this is not stopped.
  - *Fill the channel cap in play* (check review X, H-1; review Z, M-1): after the join no channel of theirs
    costs a try or sets a pause, and a place is held 1 s at most without a hello and 3 s after a ticket's
    hello. When all 8 places are taken, a caller from a radio address that holds fewer handshakes than
    another address takes a place of that other address. From one radio address, at any rate, they hold at most the
    places the guest does not use, and never the place of a handshake of the guest's: its new channels (a
    table, a request, the way back after a sleep) open at the first dial (the test: within one hello time,
    with 2, 10 and 50 channels a second for 60 s, silent or with a ticket's hello; before this fix the game
    ended at 10 a second). Each channel costs the host a close, and each ticket hello it lets in its share and
    key schedule (about 0.25 ms on a desktop processor, more on a tablet; at most 8 at once, about 14 KB
    each). A ticket of 128 bits needs no count of tries, and their channels write no log line and change
    nothing on the card.
  - *Fill the channel cap from as many addresses at once as there are places (8) or more* (not stopped; one
    radio can take new addresses): channels from that many radio addresses, each new one taking a place,
    faster than the guest's handshake ends (a few round trips). With up to 7 addresses at once a stand-in run
    had no dial of the guest fail or repeat (check review AC). Before its ticket checks,
    the host does not tell the guest's handshake from theirs, so the guest's channel may close and its lobby
    dials again (3 tries, 0.4 and 0.8 s apart); a stand-in run with a fresh address for each of 50 channels a
    second had the guest in at every dial, at most after 0.4 s. During play the host does not advertise, so
    this needs radio links made before; how many links a tablet's radio holds at once is to be measured on
    the tablets. While it lasts and the guest has no channel open, the hosting ends after 3 minutes ("The
    other tablet is gone. …"); while the lobby's channel stays open, it does not end.
  - *Make a join slower*: hold the one handshake place before the join. Each holder costs them a try and the
    1 s pause: a silent caller, one that breaks off, a ticket or a hello of another version (check review X,
    M-1). The guest dials again every 250 ms within its 30 s; after 10 tries hosting ends ("Too many tries to
    get in failed. …"), and the card has said that a tablet tried.
  - *Answer the guest's ticket channel* (at the host's address, or under the host's tag while the host is
    away): a plain "busy" or "wrong" fails that one channel; the guest does not dial that address again before
    a search hears the tag, and keeps a found address only after the ticket checked. Only the host can prove
    a refusal (it needs the ticket).
  - *Pretend to show a code* (advertise with a tag of their own, or with the real host's address and tag)
    while the guest hears only them: the guest's one channel and one guess, 1 in a million; the guest says the
    code is not right or the other tablet did not answer, and dials nobody else with that code.
  - *Relay the radio both ways* (hide the real host's advert, advertise in its place, and pass the bytes on in
    both directions): passed on unchanged, the two tablets finish the exchange with each other and the relay
    holds no key to the sealed records; changed, it has one guess against each side, as above. It can only
    delay or drop: a slower or failed join. It needs two radios at the right moment.
- *A host heard as two tablets* (review V, N-9): a tablet whose radio changes its own address during the
  search can be heard at two addresses with one tag; the guest then refuses with "Two tablets nearby show a
  code. …". Whether these tablets change their address while they advertise is to be measured on the tablets.
- *A sniffer* (records the radio): sees that two tablets talk and how much. The hellos carry points that hide
  the code, the confirmations are MACs under keys from the exchange, the traffic is sealed: nothing to try
  codes against.
- *A program on the tablet* (another user's process on the system bus): it can send this program signals of
  its own, which the search leaves out (only the radio service's are taken), and messages of any size up to
  the bus's limit. One over 8 MB, or over its values, is read past without being kept and left out, and the
  connection goes on. One just under its bound costs at most about 30 MB in a reply and 8 MB in a signal while
  it is read (`TestUnderBound`: 29.9 and 7.4 MB). A radio service that does not answer holds Show a code or
  Type a code 5 s at most per call.
- *What is not protected*: that two tablets play nearby, and roughly how much they send; that a stranger in
  range can block a join, make it slower or end it with 10 failed tries, and in play, with channels from many
  radio addresses at once, slow the guest's new channels or keep them out (above); jamming the radio.

## 6. Energy and sleep

- Nothing runs before the tap. While the code shows, the advert costs a little; joining (search and code
  check) runs at most 30 s.
- A code nobody takes ends after 10 minutes: one timer, set when the code shows, stops the advert and closes
  the listener (host: `ErrNobodyJoined`), and the card says "Nobody typed the code. Show a code again.".
  While the code waits nothing loops or polls: the helper waits on the listener and that one timer, and takes
  no wake lock. The first join stops the timer.
- An open channel costs little; the room on the tablet does work only when a move comes.
- When a tablet goes to sleep or out of range the radio stops and the channels close, with no goodbye. Both
  sides count from the last channel's close: after 3 s the card and an open game say "Looking for the other
  tablet…" (the game stays; the card's state is `away`). The host advertises again as soon as no channel is
  open; the guest's link client tries again (after 0, 1, 2, then every 3 s) and opens new channels with its
  ticket. A new channel ends the count: the game goes on, with no new code. After 3 minutes without one
  (the host's advert lasts 5 minutes at most then, `Again`, whatever `GoneAfter` is) both sessions end with "The other tablet is gone. Show a code to play again." (host: `ErrGone`, which ends
  the hosting; guest: the joiner ends with `ErrGone`). The count runs on the program's timers, which stand
  still while the tablet sleeps: a guest that slept longer than 3 minutes and finds nobody listening says
  "gone" by the wall clock, not "stopped". The away state comes from the radio (no channel open), not from a
  failed request: a held request after the other tablet came back is no failure.
- What a tablet does with an advert and a listener across its own sleep was not measured (it needs a person
  at the tablet); the guard against a lasting advert is that every advert ends with the helper.
- After Stop or when the app closes, nothing of play nearby runs.

## 7. Screen words and page flow

On the Together tab a card **Play nearby**: upright under the lobby, in the lobby's frame under a line;
beside the lobby card, in a frame of its own, when the tablet lies on its side. At rest it is one row, no
taller than a button: the title and its sentence beside the two buttons. So upright the tab keeps five rows of
tiles while the lobby and play nearby rest (`tools/qmltest/tst_togetherroom.qml`). With a code, the key pad or
a long sentence the card grows and the tiles move down; no tile is cut and the pager stays on the screen.

```
┌─ Play nearby ──────────────────────────────────────────────────────┐
│ Two tablets, no network needed.       [Show a code]  [Type a code] │
└────────────────────────────────────────────────────────────────────┘

Anna, after Show a code:
┌─ Play nearby ──────────────────────────────────────────────────────┐
│                     4 8 2  9 1 3                                    │
│ On the other tablet: Together, Play nearby, Type a code.           │
│ Keep the two tablets close.                                [Stop]  │
└────────────────────────────────────────────────────────────────────┘

Ben, after Type a code: the key pad (six digits) with [Start] and [Cancel], then
┌─ Play nearby ──────────────────────────────────────────────────────┐
│ Looking for the other tablet…                           [Cancel]  │
└────────────────────────────────────────────────────────────────────┘
```

When the code worked, both lobby cards show the other tablet's name, as with a game room, and the card says
"The other tablet is here." with [Stop]. Inviting goes through the game's New sheet, Two tablets.

**Every sentence of play nearby.** The card, the lobby and a game say these during play nearby, and only
these of play nearby; the lobby's and a game's other lines are those of a game room on the network, and none
of them names a game room (section 2). "Anna" stands for the other person's name. Next is what the person can
do next: the sentence says it, or the card offers it as a button. `helper/nearby_words_test.go` reads this
table: each sentence of the code (`helper/nearby.go`, the `Near` sentences of `link/client.go`, the card's
own lines in `shell/NearbyCard.qml`) is in it once, each sentence here is in the code, each is short, says
"Bluetooth" for the radio and has its next step, and the card's page test shows each card sentence whole.

<!-- nearby-words -->
| Where | When | Words | Next |
|---|---|---|---|
| card | before a tap, and after Stop | "Two tablets, no network needed." | [Show a code], [Type a code] |
| card | the key pad, after Type a code | "Type the six digits the other tablet shows." | the digits, [Start]; [Cancel] |
| card | a code of other than six digits came to the helper | "A code is six digits." | [Type a code] |
| card | a tap without a name for this tablet | "Give this tablet a name first, in Settings." | in the sentence |
| card | Show a code, until the advert runs | "Getting ready …" | [Stop] |
| card | the code shows, until the other tablet comes (at most 10 minutes) | "On the other tablet: Together, Play nearby, Type a code. Keep the two tablets close." | in the sentence; [Stop] |
| card, game | Start, while the search and the code check run (at most 30 s); and on both tablets 3 s after the other tablet was last reached (asleep, out of range), until it is back or gone | "Looking for the other tablet…" | [Cancel] while searching, [Stop] when away |
| game | under "Looking for the other tablet…" | "Keep the two tablets close" | in the hint |
| card | the code worked, on both tablets | "The other tablet is here." | [Stop] |
| lobby, game | the lobby or a game connects through the radio | "Connecting to the other tablet…" | wait; it takes a moment |
| card | Bluetooth is off (Show a code or Start) | "Bluetooth is off. Switch it on in the tablet's dropdown menu, then tap again." | in the sentence |
| card | the tablet has no Bluetooth adapter | "This tablet has no Bluetooth." | none: the lobby of a game room still works |
| card | the search heard no tablet with a code in its time | "No tablet with a code found. Hold the tablets close, check that the other shows its code and that Bluetooth is on on both." | in the sentence |
| card | the search heard more than one tablet that shows a code; the guest dials none | "Two tablets nearby show a code. Move away from the other one, or try again in a minute." | in the sentence |
| card | a tablet with a code was heard, but its channel or its code check did not answer | "The other tablet did not answer. Bring the two tablets closer and try again." | in the sentence |
| card | the code check refused the code | "The code is not right. Look at the other tablet and type it again." | in the sentence |
| card | the tablet with the code plays with another tablet | "That tablet plays with another tablet already." | [Show a code], [Type a code] |
| card | the other tablet's Games speaks another version of play nearby | "The other tablet has another version of Games. Update Games on both tablets to play nearby." | in the sentence |
| card | the host's card while the code shows, after a try to get in failed (a wrong code, or a caller that said nothing, broke off, sent a ticket or spoke another version) | "A tablet nearby tried to get in and did not." | the code stays; [Stop] |
| card | the host's card after the tenth failed try before the other tablet came in: wrong codes, and callers that said nothing, broke off, sent a ticket or spoke another version (its code ends) | "Too many tries to get in failed. Play nearby stopped: tap Show a code for a new code." | in the sentence |
| card | the host: 10 minutes with the code and nobody typed it | "Nobody typed the code. Show a code again." | in the sentence |
| card | anything else that ends the start | "Play nearby did not start. Tap again." | in the sentence |
| card, lobby, game | the host: the other tablet said goodbye (its Stop, its app closed) | "The other tablet left." | [Show a code] |
| card, lobby, game | the guest: the host said goodbye, or nobody listens where it was | "The other tablet stopped play nearby." | [Show a code], [Type a code]; the lobby is back |
| game | the tablet that tapped Stop, its own open game | "You stopped play nearby." | [Another game] |
| card, lobby, game | both tablets: 3 minutes without reaching the other | "The other tablet is gone. Show a code to play again." | in the sentence |
| game | the room inside the helper no longer has the game | "This game ended." | [Another game] |
| game | a game ran for 4 hours | "This game ran for 4 hours. A game ends after 4 hours." | [Another game] |
| game | after a restart of the app, a game saved during play nearby | "Played nearby. It ended when the app closed." | [Another game], [Back to the list] |
| game | as with a game room: Anna ended the game | "Anna ended the game." | [Another game] |
| game | as with a game room: Anna chose another game | "Anna chose another game." | [Another game] |
| game | as with a game room: both tablets slept more than 20 minutes | "Both tablets slept more than 20 minutes. The game ended." | [Another game] |
<!-- /nearby-words -->

The titles are "Play nearby" (the card, and a game's card during play nearby) and "The game ended"; the
buttons [Show a code], [Type a code], [Start], [Cancel] and [Stop].

An older Games without play nearby does not advertise and does not listen: the newer tablet says "No tablet
with a code found. …". A Games with another protocol version answers "old", and both sides say the version
line.

A name is needed first, as for the lobby. While play nearby runs, the network lobby is left; Stop returns to
it.

The code works once. When the guest taps Stop or its app closes, it says goodbye inside the sealed channel
(on each open channel; with none open, it opens one with its ticket for it, at most 2 seconds): the host's
hosting ends at once and its card says "The other tablet left." with Show a code, for a new code. When the
host taps Stop or its app closes, it says goodbye on each open channel of the guest (or the guest finds nobody
listening, section 4): the guest's card, its lobby and an open game say "The other tablet stopped play
nearby."; its session ends and its lobby goes back to its own settings. The host's own open game says "You
stopped play nearby.". During play nearby no line of a game room shows ("Trying again", "does not answer",
"The game room stopped."): the link client uses the words of play nearby for the room address `nearby`.
A tablet that drops without a goodbye (sleep, out of range) is section 6: "Looking for the other tablet…" on
both cards and in an open game, the game goes on when it is back, and after 3 minutes "The other tablet is
gone. Show a code to play again."

## 8. Numbers from the two tablets

Measured on 2026-12-09 between the two tablets about a metre apart, with the probe that uses the same package
(`link/nearby`), and with `entry --nearby-host` and `entry --nearby-join` (section 9).
These numbers are of version 1 (X25519); the code check and the ticket channels of version 2 (SPAKE2) are
still to be measured on the tablets.

| What | Value |
|---|---|
| search until the guest has the host (incl. 1.5 s settle) | 1.7 s, 1.8 s, 2.4 s, 4.3 s; one try heard nothing in 20 s (right after a failed channel during the build) |
| channel opens | 71 to 82 ms |
| code check (handshake) | 181 ms |
| a later channel with the ticket | 270 to 580 ms |
| 20 bytes there and back | 89 ms (worst 134 ms) |
| 300 bytes there and back | 91 ms |
| 2000 bytes there and back | 190 to 215 ms |
| 20000 bytes there and back | 600 to 700 ms (worst 896 ms) |
| probe memory: before, hosting | 3.2 MB, 3.7 MB |

The whole helper, `entry --nearby-host` and `entry --nearby-join`, a calm round of Four in a row, twice, each
tablet once on each side:

| What | Run 1 | Run 2 |
|---|---|---|
| search until the guest has the host | 2254 ms | 12268 ms |
| channel opens, code check | 62 ms, 181 ms | 83 ms, 181 ms |
| code typed until the lobby is on (guest) | 2.9 s | 12.8 s |
| guest's own move there and back (room on the other tablet) | 10 moves: mean 427 ms, worst 516 ms | 13 moves: mean 420 ms, worst 473 ms |
| host's own move there and back (room in its own helper) | 11 moves: mean 22 ms, worst 23 ms | 13 moves: mean 22 ms, worst 23 ms |
| largest reply over the radio | 2225 bytes | 2236 bytes |
| helper memory (resident), host: before, code shown, after the game | 11.1 MB, 13.0 MB, 16.6 MB | 12.8 MB, 14.5 MB, 19.2 MB |
| helper memory (resident), guest: before, with the other tablet, after the game | 12.8 MB, 14.5 MB, 16.3 MB | 11.2 MB, 14.2 MB, 16.4 MB |

After each run: no process of the test, no advert (`ActiveInstances` 0), the radio not discoverable. The
search time varies: 1.7 s to 4.3 s in most tries, 12.3 s once.

**20 joins (2026-12-09, pack G9b).** Each from a fresh code, the probe as host on one tablet and as guest on
the other, 1.5 s settle after the code shows, the tablets about a metre apart:

| Direction | Join times (search, channel and code check) |
|---|---|
| first tablet shows the code | 1866, 1864, 1823, **not found** (20.0 s), 1851, **not found** (20.0 s), 1852, 1820, 1836, 1884 ms |
| second tablet shows the code | **no answer** (17.3 s), 15357, 2576, 3877, 2581, 16584, 2554, 2539, 5143, 3870 ms |

15 of 20 under 6 s, none over 30 s: the goal of 18 of 20 is not met. In ten more tries with the radio traced
on both tablets: 7 under 6 s, one 12.1 s, one not found (the guest went to sleep right after), one no answer.

Why, from the traces (`btmon`): the host's advert goes out every 1.28 s (BlueZ's default for an advert
without `MinInterval`/`MaxInterval`). The guest's radio scans on two kinds of signal in turn (1M 11.25 ms,
the long-range kind 33.75 ms; for the connection 60 ms and 180 ms), so it listens on the advert's kind about
a quarter of the time. The search waits for one advert to land in such a window; then the kernel opens the
channel only after it hears a further advert in its own scan. Long gaps there make the slow and failed
tries: in one failed try the next advert came 14 s after the search had found the host; in another 8.7 s,
and the connection request after it was not answered before the channel's 15 s ran out. The discovery filter
(`Transport le`, `DuplicateData`) plays no part: no filter key changes the scan's timing or the kernel's
connection scan. Not changed here: a shorter advert interval set in the program's own advert (`MinInterval`,
`MaxInterval`, marked experimental in BlueZ 5.72; the tablets' service runs without the experimental switch)
would be the program's lever, at the price of more radio work while a code waits (section 6). The scan's
split comes from the adapter's PHY settings, which the program leaves alone.

**Energy with a code shown** (the real helper through the app's socket, 120 s, read from `/proc`): 0 ticks
of CPU time (under 10 ms), 33 context switches over its 7 threads (0.28 a second), 1 advert. The same helper
idle without a code: 2 ticks, 58 switches, 5 threads. A code shown on the tablet ended after exactly 10
minutes, with no advert after it.

## 9. Without the screen

`entry --nearby-host --code NNNNNN` and `entry --nearby-join --code NNNNNN` run the actor (`docs/actor.md`)
with play nearby instead of a game room: the host plan on one tablet, the guest plan on the other, a calm
round of Four in a row. They print the search, the channel and the code check, each own move there and back,
the largest reply over the radio and the helper's memory before, while and after.

## 10. Tests

- `link/nearby`: the handshake, every guard with a hostile caller, the advert and listener ending on every
  exit path, all over a stand-in radio (`standin.go`: socket pairs of the same kind as the channel). The
  guards of security reviews S and V and of check review X each have their own test (section 5's table;
  `guards_test.go`, `guards_host_test.go`, `guards_secure_test.go`, `guards_dbus_test.go`, for review V
  `guards_pake_test.go`, `guards_refuse_test.go`, `guards_hello_test.go`, `guards_afterjoin_test.go`,
  `guards_low_test.go`, for review X `guards_spec_test.go`: the exchange's four guards against a host
  written from RFC 9382, and for review Z `guards_flood_test.go`: a stranger's channels at 2, 10 and 50 a
  second after the join, and `guards_rfcvector_test.go`: a second SPAKE2 written from the RFC, which the host
  of `guards_spec_test.go` uses, and the game's bytes pinned); each fails with its guard taken out. SPAKE2 against the test vectors of RFC 9382. The bus reader against a stand-in bus (`bluez_test.go`): hostile and oversized messages, and signals
  of another program.
- `helper`: a whole game between two helpers through the room inside the helper, over the stand-in.
- `helper`, away and back: a tablet drops without a goodbye at five points (before the first move, in a move,
  while the other thinks, at the end card, during Again) and comes back; and one that does not come back.
- `link/nearby` and `helper`, the end of a wait: a code nobody takes ends after its wait (shortened in the
  test), the advert and the listener end, and the card says "Nobody typed the code. Show a code again."; a
  search that hears nothing and a silent code check end within the join time, and Cancel ends either at once.
- `link`: the address `nearby` cannot be typed or saved, and dials only through the session's radio channel.
- `link` and `helper`, a restart: a saved game of play nearby comes back ended with its sentence, dials
  nothing, and goes with Back or New; never the notice of a save that did not load.
- `shell`: the Play nearby card's states and words (`tools/qmltest/tst_nearbycard.qml`): each state and each
  card sentence of the table, upright and on its side: the line whole, no button over another or the line.
- `shell`, the Together tab (`tools/qmltest/tst_togetherroom.qml`): five rows of tiles upright while the lobby
  and play nearby rest, on its side no fewer tiles a page than before; with a code, the pad, a long sentence
  or others in the lobby every text whole, no tile cut, the pager on the screen.
- `helper/nearby_words_test.go`: the table of sentences (section 7) and the code are the same.
