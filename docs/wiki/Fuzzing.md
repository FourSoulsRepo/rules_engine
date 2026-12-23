# Fuzzing

The rules engine has three Go fuzz targets in the root package (`FuzzAllCards`, `FuzzFocused`, `FuzzSituation`), and seven more with the real card sets in `cards` (`FuzzSets`, `FuzzFocusedSets`, `FuzzChallengeSets`, `FuzzHostile`, `FuzzLoadState`, `FuzzSituationSets`, `FuzzSnapshotInto`). Most play random games and check after every step that the state is still valid; the others send bad intents, load changed saves or run changed situation payloads. They catch bugs nobody wrote a test for.

## What one fuzz input does

An input is a seed, a flags byte and a list of bytes. The game is set up from the seed and the flags (the player count, 2 + flags % 3, and the options of each target, below). At each step the engine lists what the waiting player may do (`Allowed`), and the next byte picks one of those intents:

* when several players may answer at once (start-of-game choices, 20.22), a byte of its own first picks who answers (EV-31);
* three bytes in four pick among the moves that do something: not a pass, an end of turn or an offer of ¢ (`pickIntent`, `fuzzPick`); the fourth picks among them all. So the game moves on, as the sims prefer acting (EV-28);
* an offer of ¢ takes one more byte for its amount, 1 to all the player's ¢ (ADR 041, item 4.1).

The harness of 34.8 reads the bytes this way; an input found before it plays a different game now. After every step the harness checks:

* the intent the engine offered is accepted (`Step` does not refuse it);
* `CheckInvariants()` passes: every object is in exactly one place matching its zone, no negative cents or damage, slot tops are in play, every object, seat, card and ability the state names exists, the game is waiting on someone, and the last max HP cache is the current max HP (EV-16) ([Rules engine](Rules-engine), Load validation);
* nothing any viewer receives, view or events, names a card hidden from them (A-07, `enginetest.LeakWatch`; see below);
* every object whose zone, damage or charge changed, and every player whose cents, damage or soul value changed, is named by one of the step's events (`CheckEvents`, 22.2 and 22.10; see below);
* the engine does not panic, and the run loop settles (the `maxRunSteps` guard turns an endless loop into a panic). `Apply` recovers a panic as an `*InternalError` (ADR 048), so it shows as a refused intent whose text holds the panic and its stack.

Every few steps a `Clone` must save to the same bytes and checksum as the game, and a `Save` must `Resume` to the same game (N-20, EV-30): every 16 to 128 steps with the test sets, every 64 to 512 with the real sets, by the seed (`alongEvery`). The real sets' check also asks `enginetest.NoSharing` that the clone shares no list, map or pointer. `Resume` is checked at a clean state only; a nested-ask save is the load check's (below).

One input in four, by seed (`seed % 4 == 0`, `deepCheck`), also checks the whole game at the end (EV-29):

* the recorded steps are replayed from the same setup and every checksum must match (A-08);
* the game is rolled back to before one step (picked by the input's last byte) and the undone steps are played again, both with `ReplayFrom` from the state after setup. The redo must end in the same bytes as the game (ADR 020, item 7).

Those two checks cost two more games, so the other inputs skip them and the fuzzer runs more of them.

A game is capped at `maxFuzzSteps` (2000) steps. Every step hashes the whole state, so longer inputs only slow the fuzzer down. A random game to 4 souls takes about 1,000 to 7,500 steps, so few would end in 2000: of 60 random inputs of 3000 bytes with the real sets, 10 ended with the old harness and 11 with the bias against passing. So a flag makes a short game: the soul target is 2 instead of 4 (R-WIN-01; `shortSouls`), and 48 of the same 60 ended. The end of the game is the same code at any target. A short game's replay starts from its save after setup, not from the `Setup`, which knows no soul target.

Each game target has long seeds (3000 bytes, `longSeed`) among its seeds, most with the replay and the undo, so the seed corpus that CI runs plays whole games. `FuzzLoadState` reads at most eight changes, and the situation targets take whole payloads, so their seeds are short.

## Every change has an event

`FuzzAllCards`, `FuzzFocused`, every `playSets` target (`FuzzSets`, `FuzzFocusedSets`, `FuzzChallengeSets`) and `TestSimulations` (`mise run sims`, 22.10) take a snapshot before each step (`Game.TakeSnapshot`) and call `Game.CheckEvents` with the step's events after it. The code is in `event_check.go`. A change the client is never told about can't be drawn; this check finds it before a play test does (TS-09).

What it compares:

* each object's zone, damage and charge;
* every move: a move makes a new object (R-ZONE-01), and the snapshot turns on a log of moves in `Game.move`, so a card that moves twice in one step is checked twice;
* the order of every deck: the cards off the longest run kept in order count as moved, so a card put on the bottom with `DeckToBottom` is caught;
* shuffles: `ShuffleDeck` logs the deck, and its new order is one "shuffle" change; its `shuffled` event names it (19.178).
* each player's cents, damage and soul value (22.10). The soul value is what the win counts (`SoulValue`): an item that becomes a soul where it is, or a soul stolen in place, moves no card, so the object check alone misses it.

An event names an object by its `Object`, `Prev`, `Source` or stack item source. Object 0 is a real card, the first deck card made at setup, and an unset field is 0 too; so an event names object 0 only when its `Card` is object 0's card (22.10). Object 0 never leaves its deck under its own ID, and every event that names a deck card carries the card. A move is named when an event names the new object, or the old object at or after the move; an event before the move does not count. A hidden move (a deck card, a hand card) still needs its event: a private event names the object too.

A player's change needs an event of its own kind (`playerKinds`) whose `Player` is that player:

* cents: the step's cents events must add up to the change exactly: `gained_cents`, `lost_cents`, `paid` (not HP), `stole` (its `Text` is the robbed player) and `gave_cents` (`By` is the receiver plus 1). A popup that shows the wrong amount is caught too, as 19.2 was for HP;
* damage: `damaged`, `healed`, `paid`, `prevented` (a death ward), `death_pending` (a kill) or `died`;
* soul value: `gained_soul`, `destroyed`, `discarded`, `gained_treasure` or `character_dealt` (a character with a soul value); a stolen `gained_treasure` also names the player it was taken from in `By` (19.193).

An event of another kind (`passed_priority`, say) does not name a player's change, so a player who acts in the same step does not hide a silent change of their own cents.

Some events name many objects at once (`wideEvents`): `recharged` and `deactivated` with no object name every thing their player controls, `deck_bottom` names the cards that went into its deck, `moved_to_deck` with no object names the cards an empty deck took back from its discard (R-ZONE-05, 19.174), `shuffled` names the whole new order of its deck (19.178), and `turn_ended` names every heal to 0, players' too (R-TURN-13).

Changes that need no event are on the `silentChanges` list, each with its reason. A gap the check found that is not fixed yet is on the list too, with its 19.N item in `Bug`; 22.3 fixes those and removes them. Silent on purpose:

* a slot card covered by the card that enters the slot on top; its `entered_play` names the slot (R-ZONE-10);
* minion slots renumbered after one is removed; no card moves (R-CHAL-11);
* damage removed by a lower max HP: not healing, and the HP left stays the same (R-MECH-21). The snapshot keeps each object's and each player's max HP, so only a drop no larger than the max HP's fall passes (22.3). A max HP can fall and rise again in one step (six items rerolled at once): `checkMaxHP` logs the damage each fall removes while a snapshot is on, and that counts too (22.10).

When the check fails, the message lists each change no event names, then the step's event kinds. Find the code that made the change; give it an event (log a 19.N item first, as for any bug), or, if it is silent on purpose, add it to the list with its reason.

## Nothing hidden leaks

Every fuzz target (`FuzzAllCards`, `FuzzFocused`, `FuzzSets`, `FuzzFocusedSets`, `FuzzChallengeSets`) and `TestSimulations` make an `enginetest.LeakWatch` at the start and call its `Check` with each step's events (EV-19, 34.7). The code is in `enginetest/leaks.go`; the root package's fuzz targets get it through `leak_watch_test.go`, as an in-package test cannot import `enginetest`.

For each viewer (a spectator, the judge, each seat) it walks, by reflection, the whole `ViewFor` result and every event after `FilterEvents`: every field that holds an object ID or a card ref, message args and stack items included (EV-20). A leak is:

* a struct that pairs a hidden object's ID with a card (a `CardView`, an event's `Object` and `Card`, a stack item's `Source` and `Card`);
* a bare ID of a hidden deck card: setup makes the deck objects in card order, so the ID names the card (EV-22). A hand card's or a present's ID is new and names nothing;
* a card ref (a message's card arg too) whose every live copy is hidden from the viewer and that they never saw; for an event, also hidden before the step, as a card discarded and then shuffled back in one step was public;
* in an event `FilterEvents` hid from the viewer: any object ID or card it still holds (EV-22: `Prev`, `Source`).

Hidden is: deck cards (R-ZONE-04), face-down presents (R-KRAMPUS-05) and the hands the viewer may not see. A seat sees its own hand (R-ZONE-08), every hand in a co-op challenge (R-COOP-07) and a hand Guppy's Eye reveals; never a teammate's (R-WIN-09). A spectator sees no hand (SP-01); the judge sees every hand (SP-02) and what each seat looks at now, never the rest of a deck.

What a viewer may still be told, each with its rule, is listed on `LeakWatch`: the cards of their own open question (its objects, subject, order, deck look, and the question's own words and options: the card says what they look at or reveal, R-ABIL-05), the There's Options peek, a private event's audience, the public `card_revealed`, `moved_to_deck` and loot "from the discard", and what they were shown before, while it stays the same object. A card every seat looks at in one step is a reveal: the spectator knows it too.

`enginetest/leaks_test.go` plants leaks (a fake event, a filtered event with `Prev`, a state that shows a deck card) and checks each is found. The check makes `TestSimulations` about 2.5 times slower (100 games: 12 s before, 31 s after, on an Apple M4); about two thirds of that is building the views (`ViewBase`, EV-40).

## Saves at a nested question

`playSets` (so `FuzzSets`, `FuzzFocusedSets`, `FuzzChallengeSets`) and `TestSimulations` also save and load the game whenever a nested question waits (`Game.NestedAsk`, 19.177): one asked inside another effect, such as Gimpy's "Loot 1, then discard" or Plan C's `DestroyThis`. `Load` itself checks the replay ends in the saved game's checksum (`sum`, EV-14). The loaded twin must have the same whole-state checksum, then step with the same intents and stay the same until no nested question waits (`loadCheck`, `cards/load_check_test.go`). `TestSimulations` logs how many such saves it made and for how many cards; 100 games reach about 30 cards. The input that found 19.143 and 19.177 is in the `FuzzSets` corpus (`55bb281b0c9ed398`); since 34.8 it plays another game, and the card tests of Gimpy and Plan C keep both bugs fixed.

## Targets

* `FuzzAllCards` — every card in the fuzz sets can show up. The flags: bit 2 giving ¢, bit 3 a short game.
* `FuzzFocused` — the given cards are put into every player's play area at the start, so their abilities come up often. Use it for a new card. The focused game is not replayed, because a replay starts without those items.
* `FuzzSets` (in `cards`) — the same checks with the real card sets, all of them together. The flags (`setsSetup`): bit 2 rooms, bit 3 deck ratios, bit 6 giving ¢ (ADR 041), bit 7 a short game. With 4 players bit 4 plays 2 vs 2 (ADR 040), bit 5 picking the teams: seats 0 and 2 against 1 and 3, or 0 and 1 against 2 and 3. A 2 vs 2 game that ends must have whole teams as winners (R-WIN-07).
* `FuzzFocusedSets` (same package) — `FuzzSets` with only the sets named in `FOUR_SOULS_SETS`, the room deck on in most games. Use it for a new set: `SETS=b2,r` puts the Base Game with Requiem, so the new cards come up often. It keeps its own corpus, so a run fuzzes new inputs at once instead of replaying the big `FuzzSets` corpus first.
* `FuzzChallengeSets` (same package) — `FuzzSets` as a 2-player challenge (14.21): a test challenge puts a final boss into its slot and two monsters into minion slots, and the top monster card into a new minion slot at the end of each turn, so events in minion slots and removed slots come up often. The invariants also check that every slot card's zone names its row and slot number. The room deck is on in some games. Flags 1 to 3 play How the Krampus Stole Christmas instead, at Normal, Hard or Ultra Hard (14.22): presents, the start-of-turn rolls, minions, the forced attack and the forgo questions. Flag bit 3 (8 to 11) plays Trick or Treat instead (14.32), the difficulty from bits 0 and 1 as for Krampus, 0 as Normal: fear, trick counters, the flip and the attack-start rolls.

* `FuzzHostile` (in `cards`) — `FuzzSets` games, with one step in four an intent a bad client may send (EV-23): any kind, unknown ones too; ids that are negative, past the end or twice; huge or negative `Choice` and `Amount`; another seat's name, or none; an allowed intent changed a little. The engine must not panic or return an `*InternalError` (ADR 048); a refused intent must leave the `Save` bytes as they were; an accepted one must be in `Allowed` as its comment reads it (a discard of `Count` different cards of the template, an order of the template's cards, an offer of 1 to all the ¢), and its `StepRecord` must hold only the fields its kind uses (ADR 048, Decision 1). One step in eight also asks `Blocked`, `BlockedCard` with any id, `BlockedTurn`, `Aims` and two views, which must not change the state. One input in four replays its clean records.
* `FuzzLoadState` (in `cards`) — changes saves of real-set games at the JSON level and loads them (EV-24). The saves are made when the target starts (`loadBases`): early and late games of 2 to 4 players, 2 vs 2 with giving ¢, a Krampus game and one saved at a nested question. Up to eight changes, each read from the input: an edge value anywhere (0, -1, the largest numbers, a string, null, an empty list), a number moved by one, a value copied from another place (an id, a zone, a seat), a field or list element removed or doubled. `Load` either refuses the save (`ErrInvalidState` and the rest), or the game passes `CheckInvariants` and 50 `Allowed` and `Step` calls, the views and a save, with no panic and no `*InternalError`. About one changed save in sixteen loads.
* `FuzzSituation` (root, test sets) and `FuzzSituationSets` (in `cards`, every real set and the challenges) — run changed situation payloads (EV-25): the website and the sandbox run any JSON a user writes (ADR 034). `RunSituation` may refuse a payload, but never panics, and no step ends in an `*InternalError`. The seeds are the root's rule files; for the real sets, every cross-set file and every eighth file of each set's tree, so a plain `go test` stays short.
* `FuzzSnapshotInto` (in `cards`) — a game of the real sets after a random number of steps, copied with `SnapshotInto` into a used copy of another game (GR-40): the copy must have `Snapshot`'s checksum and save bytes, share nothing with the game and take the same next steps. Its seeds play up to 600 steps; run it by hand with `go test -run '^$' -fuzz=FuzzSnapshotInto ./cards/`.
* `FuzzArgsJSON` (in `msg`) — a message's values as `Args` JSON: each value's bytes must be `json.Marshal`'s, and the object must read back to the same values (EV-59). It needs no game, so a plain `go test` runs its seeds in no time.

## Simulations

`TestSimulations` (in `cards`) plays whole games with random legal moves for 2, 3 and 4 players and checks the invariants and the events (`CheckEvents`, 22.10) after every step. Whole games reach late-game states a short fuzz input rarely does: big piles of cents, stolen souls, auctions. It prefers acting over passing, so most games end with a winner. A quarter as many Krampus challenge games follow, the difficulties in turn (14.22), then as many Trick or Treat games (14.32); random players mostly lose them. CI plays 100 games; locally:

```sh
FOUR_SOULS_SIMS=3000 go test -count=1 -timeout 30m -run TestSimulations ./cards/
```

3000 games take a few minutes. The games are independent, so they play in parallel lanes, one per CPU (`TestSimulations/lanes/N`), each with its own load check. A game's moves come from its seed alone, so the summary lines are the same as when they played one after another. A failure names its seed.

The game repo's `mise run sims` then runs `TestMemoryStress` (in its `internal/world`): the bot memory's check of `TestMemoryIsTrue` (ADR 033, Decision 19.18) on 800 simulated games of every set and challenge, up to 2000 steps each; every seat's memory is checked against the real game at every step. Plain `go test` plays 100 games of 500 steps; the long run needs `FOUR_SOULS_MEMORY_STRESS` set and never runs with `-short`:

```sh
FOUR_SOULS_MEMORY_STRESS=1 go test -count=1 -timeout 60m -run TestMemoryStress ./internal/world
```

## Golden checksums

Records play forever (ADR 048, Decision 6): a replay can only tell an older engine's record apart by its `Version`. So the engine pins its own behavior in two tests, and `mise run check` runs both:

* `TestRNGKnownAnswer` (`rng_test.go`) pins the first `Intn(1_000_000)` values of `NewRNG(42)`, a `Shuffle` of 0..9 and a `D6`. These numbers are the generator's own output, written down once: here the sequence itself is the spec. A change to PCG, `Intn` or `Shuffle` fails it.
* `TestGolden` (`cards/golden_test.go`) plays eight seeded games with every real set, up to 1200 steps each (`goldenSteps`): 2, 3 and 4 players, two 2 vs 2 games, giving ¢, rooms, bonus souls and deck ratios in some, and one Krampus game. The moves come from `pick`, as in `TestSimulations`, fed by the engine's own `RNG`, so they depend on nothing outside the engine. Each game's last `StepRecord` checksum (the chain) and its full `Checksum()` are compared with `cards/testdata/golden.json`, which also holds the `Version` it was made at. The whole test takes well under a second.

Changed checksums at the file's `Version` fail with "rules behavior changed: bump Version in version.go, then GOLDEN=update". A change that alters any game is a rules change, even a fix: bump `Version`, then rewrite the file:

```sh
GOLDEN=update go test -count=1 -run TestGolden ./cards/
```

`GOLDEN=update` writes the file only when `Version` differs from the file's; at the same `Version` it refuses while any game's results differ. Adding or removing a golden game needs no bump: the games both lists hold still match. A file made at another `Version` fails until it is rewritten, so the file always names the `Version` that made it.

`mise run wasm-test` runs both tests on js/wasm under node (`go_js_wasm_exec`), so the browser engine is checked to play the same games (EV-18) and to hash them the same: the checksums are a binary form written by hand (`hash.go`, ADR 050), not JSON ([Rules engine](Rules-engine), Checksums). `mise run check` and CI run it after the wasm build; `mise install` installs node.

## Running

CI runs only the seed corpus, as normal tests (`go test ./...`). Real fuzzing runs on your machine. From the repo root:

```sh
mise run fuzz                          # fuzz-engine, -sets, -challenge, -hostile, -load, -situation; 10 minutes each
FUZZTIME=2m mise run fuzz-hostile      # bad intents (FuzzHostile)
FUZZTIME=2m mise run fuzz-load         # changed saves (FuzzLoadState)
FUZZTIME=2m mise run fuzz-situation    # changed payloads: test sets, then real sets
FUZZTIME=2m mise run fuzz-sets
FUZZTIME=2m mise run fuzz-challenge    # a final boss and minions; Krampus; Trick or Treat
FOCUS=razor,d6 mise run fuzz-focused   # cards of the engine's test sets
SETS=b2,r mise run fuzz-new            # a new set with the Base Game
SIMS=3000 mise run sims
```

Or by hand, from the repo root:

```sh
go test -run '^$' -fuzz=FuzzAllCards -fuzztime=10m -fuzzminimizetime=5s .
FOUR_SOULS_FOCUS=razor,d6 go test -run '^$' -fuzz=FuzzFocused -fuzztime=5m -fuzzminimizetime=5s .
```

`FOUR_SOULS_FOCUS` takes card refs separated by commas. `mise run fuzz` takes about an hour at the default `FUZZTIME`: seven runs, as `fuzz-situation` runs two targets.

### The fuzz cache

Go keeps every input a run found interesting in its fuzz cache (`$(go env GOCACHE)/fuzz`, one folder per package and target), apart from the corpus in `testdata/fuzz`, which is in git. Each run first replays the whole cached corpus as its baseline, so a big cache spends the start of every run there: with 5,244 cached `FuzzSets` inputs (31 MB) a 45 s run never left its baseline (EV-29). After a harness change that reads the bytes differently (34.8 did) the old inputs no longer play the games they were kept for. Delete the cache then, or when a run's baseline takes minutes:

```sh
mise run fuzz-clean                    # go clean -fuzzcache: every package's and target's cache
```

It never touches `testdata/fuzz`. A failing input is always written there, so nothing that failed is lost. To try a run without the shared cache, give the test binary its own: `go test ./cards/ -run '^$' -fuzz='^FuzzSets$' -test.fuzzcachedir=$PWD/.cache/fuzz` (`.cache/` is not in git).

The log sometimes shows `0/sec` for a while, right after `new interesting` grows. That is the fuzzer shrinking the new input; those runs are not counted. `-fuzzminimizetime=5s` keeps those pauses short (the default is a minute).

## When it fails

Go writes the failing input to `testdata/fuzz/<Target>/<hash>` and prints the command to rerun it:

```sh
go test -run 'FuzzAllCards/<hash>' .
```

Fix the bug, then either keep the file, which makes it part of the seed corpus that CI runs, or better, turn it into a small rules test or a [situation payload](Situation-payload) that shows the bug clearly.
