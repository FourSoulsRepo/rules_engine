# Rules engine

Notes on the rules engine as it is now. The design and its reasons are in ADR 005 ([`docs/architecture/005-rules-engine-design.md`](https://github.com/FourSoulsRepo/four_souls/blob/main/docs/architecture/005-rules-engine-design.md) in the game repo); this page is a map of the code.

## The shape

The engine is a pure state machine. It has no files, network, clock or `math/rand` (enforced by `depguard`), so the same code runs on the server and in the browser (WASM).

```go
g, events, err := rulesengine.NewGame(setup) // deals, shuffles, asks the first throw
p := g.Prompt()                              // who must answer what
allowed := g.Allowed(p.Player)               // every intent that would be accepted
events, err = g.Apply(intent)                // validate, then run until input is needed
```

`NewGame` stops at the first-player roll (R-SETUP-11, 15.43): turn 0, `Game.FirstRoll` set, a throw prompt for seat 0 with the text `event.first_player_roll` (a message, see below). Each player throws in seat order (`Throw.First`); the lowest goes first, and the tied lowest throw again in a new round (`first_roll_tied`, its text the tied seats, "0,2"). Then `first_player` names the winner and the roll, `game_started` follows, and turn 1 begins. Start-of-game abilities come first (Eden's choice), then the roll (19.94); the roll's state and view start only once every such choice is made (`ActChooseFirstPlayer`, 19.142). Several start-of-game choices are open at the same time (20.22): `Game.StartChoices` holds one per player still choosing, in seat order, each with the next cards from the treasure deck's top, so no two players see one card. `Waiting` shows the first, and `Waiting.Players` names everyone who may answer now (`Prompt.Who`). `PromptFor(p)` is the prompt p answers: their own choice; `Allowed`, `check` and the view use it, so each chooser sees and answers their own, in any order. The order of the answers is in the record, so a replay is the same. The server's timer and kicked seats answer for each of them. A character with `GoesFirst` (Cain) skips the roll: `first_player` with text `character` and the card. The view has the roll as `first_roll`: round, players, this round's dice. Tests throw it with `enginetest.ThrowFirstRoll`.

`Setup.Banned` lists cards the host left out (GS-13): no copy goes into a deck, a banned character is never dealt, and the list stays in `Game.Banned`. A starting item cannot be banned; ban its character instead.

`Setup.Tops` and `Setup.Rolls` fix a start for tests and tutorials (ADR 043, Decision 3, 30.2). `Tops` puts cards on top of decks by deck name (`treasure`, `loot`, `monster`, `room`), top first, with the names and order of a situation's `decks` (`topDecks`, shared with `setUpDecks`). They go on after the shuffle, before the shop and monster slots fill and before the loot is dealt, so the slots take the first cards and the deal the next ones: seat 0 draws its 3 loot first, then seat 1 (R-SETUP-10). A copy the deck already holds moves up, so the game keeps its card counts; a situation always puts new copies. `Rolls` are the next dice, as `Game.ForceRolls`; the first-player roll draws from them too (`throwFirst` uses `d6`). Forced rolls are not part of the state (not in its JSON or `Checksum`), and `Clone` leaves them out (`forcedRolls!` in `CloneRules`): a copy is a bot's world or a preview, and a bot never knows a tutorial's dice. The real game keeps them, and `Save` writes the ones left beside the state (`forced_rolls`, and `forced_picks` for a situation's picks; both omitted when empty), so a loaded game rolls as the played one would (EV-13). At a nested ask they are the origin's, and the replay uses them up again.

`Apply` either refuses the intent with a `RuleError` (rule ID plus reason, state unchanged) or applies it and runs automatic work until the game waits on a player again. The engine never picks for a player, even when only one option exists.

`Apply` first makes the intent canonical (`Intent.canonical`, `intentUses` in `prompt.go`, ADR 048, Decision 1): it keeps `Player`, `Kind` and only the fields the kind uses, and clears the rest. `Discard`, `PlayLoot` and `Order` keep `Objects`; `Choose` keeps `Choice`; `Activate` keeps `Objects` and `Choice`; `Give` keeps `Choice` and `Amount`; `Pass`, `EndTurn`, `Attack`, `Purchase` and `Throw` keep none. The check, the save log and `Step`'s chain and `StepRecord` all see the clean intent, so junk a client sends (thousands of object ids, huge numbers) is never stored and every honest intent hashes the same (EV-01). The caller's value is not changed. Tests: `TestCanonicalIntents` (`cards/intent_canonical_test.go`), one per kind, and `TestCanonicalApplyLog`.

## State

`Game` (`state.go`) is plain data that encodes to JSON:

* players, objects, decks and discards, shop / monster / room slots;
* the action queue, the stack, pending triggers, the open priority window;
* turn, attack and purchase state, the current `Waiting` prompt or `Choice`;
* the RNG (PCG32) itself, so a saved game continues with the same rolls.

There are no maps in the saved state (map order is random). The card index is not saved; `Load` finds it from the card sets.

The card index (`cardIndex`, `cards.go`) is the same for every game with the same sets, so one index serves them all (EV-46, 34.12). `cachedIndex` builds it at the first `NewGame`, `Load`, `BuildTable` or `RatioShortfall` with a set list and keeps it, behind a mutex, since a server sets up games on many goroutines; `Clone` and `Snapshot` share the pointer. Two lists match only when each set is the same data: the same name and code, and the same storage for its cards, reprints, groups and the reprints' source sets. The cache keeps the sets it was built from, so their storage stays theirs, and holds at most 32 lists (tests and fuzzers make their own sets); the oldest goes first. A set's cards must not change once a game used it: a test that changes a card clones the set's slice first (`TestEdensAtOnce`), which gives it a new index.

So the index is read-only. `find` and `def` return a `*CardDef` into it, not a 400-byte copy (EV-45); nothing writes through that pointer, nor into the index, or every other game would see it. An unknown card gives a pointer to the zero `noDef`. The exported `Def` and `CardNumbers` still take and give values. `TestCardDefsReadOnly` (`cards`) plays whole games with every set and both challenges and checks that each object's definition still equals its set's own, field by field (functions and slices by identity); `TestCardIndexShared` and `TestCardIndexConcurrent` (root, run it with `-race`) check the sharing.

Every card is an object with an ID. Moving a card to another zone gives it a new ID, as the rules treat it as a new object. So `g.Objects` only grows. Code that looks at "what is in play" must use `g.inPlay()` (characters, play areas, slot tops), not scan all objects.

The attack duties live in `Turn` (R-ATK-03): `MustAttack` (one card, "must attack that monster": Monster Manual, Krampus, The Harbingers), `MustAttacks` (a count on any target: Envy, Portal), `MustAttackDeck` (on the monster deck) and `MustAttackOneOfCards` (one more attack on one of a few cards, set by `ForceAttackOn`: Boss Rush!'s two bosses, Friendly Ball's monster, Lust for Blood!'s player; 19.241). `MustAttackOneOfCards` names cards, not objects: a boss covered by the other comes up as a new object once the top one dies (R-ZONE-01) and is still "one of them" (owner, 2026-11-24). `owedTargets` (`guards.go`) is the one place that says which named cards are owed now: the `MustAttack` object while in play (a covered card is not, R-ZONE-10) and attackable, and every current attack target whose card is in `MustAttackOneOfCards` (one in a discard, a deck or souls is none). The target question offers only those, ending the turn is refused while one is left and an attack remains, and with none left the duty ends. An attack on one of `MustAttackOneOfCards` meets it (`startAttack`).

### Copies and new state fields

`Game.Clone` (`clone.go`) is a deep copy written by hand, no JSON (ADR 033, Decision 3): a bot copies the game for every move it tries, so it must stay cheap (`BenchmarkClone` in `cards/clone_test.go`: under 0.3 ms for a 4-player game with every set). The copy saves to the same bytes and has the same checksum, and shares no slice, map or pointer with the game; only the card definitions are shared. Like a save and a load, it drops the last step's events and the test dice.

`Clone` also copies the save log (the origin and the steps since it, see "Saving while a nested question waits"), so the copy saves at a nested ask and survives a panic like the game. `Game.Snapshot` is the same copy without it (EV-53): its tracking is off, as an imagined world's, so an engine bug in its `Apply` breaks it (`ErrBroken`) and a save at a nested ask fails; a save at a clean state works and turns the tracking on. Bots and previews take `Snapshot`: `Imagine`, the replacement and damage-order previews (`actions.go`, `damage_order.go`), and the game's bot worlds (`internal/world`). A copy's object list has room for 32 more objects (`objectsRoom`, EV-52): a move makes a new object, and without the room the first move of a bot's playout copied the whole list again.

`Game.SnapshotInto(dst)` is `Snapshot` written over a copy no one uses any more (GR-40, game step 35.11): a bot that copies its world for every playout or candidate keeps one scratch game and copies into it. It reuses only dst's object list, when it has the room above and is not the game's own list, and clears the old objects past the copy; everything else is copied as `Snapshot` copies it, by the same code (`cloneTo`). The object list is most of a copy (about 90 KB of 91 KB in `BenchmarkSnapshot`), so a copy into a used game makes about a tenth of the garbage. dst is lost, with anything read from it that points into it, such as a `*Object`. `TestSnapshotIntoIsSnapshot` (games of every set and challenge, every 10 steps, into a used copy of a longer game) and `FuzzSnapshotInto` check that the copy has `Snapshot`'s checksum and save bytes, shares nothing with the game (`enginetest.NoSharingSnapshot`, which leaves out the save log a snapshot drops on purpose), takes the same next steps, and leaves the game as it was.

A new field of `Game`, or of any type inside it, must add:

1. a copy line in `Game.Clone` when it holds a slice, map or pointer (`slices.Clone`, or the type's own `clone`); a plain value is copied with its struct;
2. its name in `CloneRules` (`enginetest/clone.go`), in field order: `Name` for a plain value, `Name*` for one Clone copies, `Name!` for one shared or left out on purpose;
3. a new struct type inside the state: its own line in `CloneRules`;
4. a line in the checksum's encoder (`hash.go`), in field order; a new struct type gets its own method there.

`TestCloneCoversEveryField` fails until the list matches the types, and `TestHashCoversEveryField` until the encoder writes the field (see "Checksums"). `TestCloneCopiesEveryField` fills every slice, map and pointer of a game, at every depth, and fails when the copy shares one: a `*` field Clone forgets. Both game tests check sharing with `enginetest.NoSharing`, which skips the `!` fields. `TestCloneSavesTheSame` (simulated games of every set and challenge) fails when the copy saves differently or shares memory with the game, and `TestCloneLeavesTheGame` plays 50 steps on a copy and checks the game is unchanged.

Single-card state goes into counters or marks, not new `Game` fields (EV-66). A card that remembers something about itself or its holder (a level, a charge left, "used this turn") keeps it on its object: named counters (`counters.go`, `AddNamedCounters`) or a mark the card sets and reads. `Game` already holds a few such flags (`Compost`, `ExtraTurn`, `FreeLoot`); they stay, but no new ones join them: each new `Game` field costs a JSON field, a `Clone` line, a `CloneRules` line and a save-format change for every game, not only those with the card.

### Object layout

An `Object` (`state.go`) is 96 bytes; it was 344 (EV-51, ADR 050, Decision 1, step 34.15). Every move makes a new object and the old one stays as a gone object, so a game holds many: about 1,500 after 3,000 steps, and about 95% of them are deck or discard cards or gone. `Clone` copies the whole list, so its size is most of a bot's copy.

The fields most objects set stay inline: `ID`, `Card`, `Zone`, `Role`, `Controller`, `Next` (set on every gone object, about a quarter of all) and eight bools, which fill the eight bytes one bool would take with its padding (`Charged`, `Eternal`, `LostEternal`, `StartingItem`, `Flipped`, `NoAbilities`, `DoubleRewards`, `NoSpoils`). The rest are in one `*ObjectExtra` (`object_extra.go`), nil until a write needs it: damage, hits this turn, counters, copies, gains, `ATKSet`, `Under`, the killer and the roll it died on, `Chosen`, `ShareRewards`. In seeded sims with every set and both challenges, under 1.2% of objects set any of them; about 2% carry a part, since a part stays when its fields go back to zero.

* Reads go through methods of the same names (`o.Damage()`, `o.Counters()`, `o.Under()`, …): a nil part reads as zero. A method shadows the promoted field, so `o.Damage` does not compile as a number; only `o.ObjectExtra.Damage` reaches the field, and it panics on nil.
* Writes go through `o.Extra()`, which makes the part on first use: `o.Extra().Damage += n`. A write of zero must not make one: `if x := o.ObjectExtra; x != nil { x.Damage = 0 }`, as the end of turn does (`healAll`), or `clearCounters`.
* `Clone` gives each copy its own part (`cloneExtra`), never a shared one; there is no copy-on-write.
* JSON: the part is an embedded pointer, so its fields stay flattened in the object's JSON, each `omitempty`. A load makes a part only for an object that has one of its fields.
* An empty part is the same state as none: a save writes none of it, so a loaded game has none. The checksum writes a presence byte that is 0 for both (`ObjectExtra.empty`), then the part's fields.

A new `Object` field goes into `ObjectExtra` unless most objects set it (measure it in sims first). It then needs: a read method in `object_extra.go`, a line in `ObjectExtra.empty` and, for a slice, in `cloneExtra`, a line in `hasher.objectExtra` (`hash.go`) and its name in the `ObjectExtra` line of `CloneRules`. `TestHashCoversEveryField` fails when `empty` or the hasher misses it: it sets each field of an empty part (the part must count) and of a part that counts already (the field must be hashed).

A new place that hides a card from a seat (a new face-down zone, a new peek) also needs a line in `hiddenFrom` or `seenBy` (`imagine.go`); see below.

### Imagined game

`Game.Imagine(p, seed, known)` (`imagine.go`) is the game as seat `p` may imagine it (ADR 033, Decision 2). A bot gets games only from it, never the real one. It clones the game and then:

1. lists the objects whose card `p` cannot see now (`hiddenFrom`): every deck card, bottom up; the hands of the other players, unless `p`'s view shows them (a revealed hand, or any hand in a co-op challenge); a challenge's face-down presents;
2. leaves out what `p` looks at now (`seenBy`), as `ViewFor` shows it: the treasure peek, and the cards of `p`'s own open question (its options' cards and targets, its subject, its order, its deck look at the top);
3. pools the hidden cards by deck (a card of no deck by its kind), so a hand keeps its kinds of cards: a monster card and an event card share the monster deck's pool;
4. deals `known` first: each remembered card goes to the hand or deck place `p` remembers, when that place is hidden and the card's pool still holds a copy; else it is skipped. The memory is never checked against the real game, so a wrong memory tells the bot nothing;
5. sorts each pool, shuffles the rest of it with a generator from `seed` and deals it to the remaining places in order; objects keep their IDs and every other field, only `Card` changes. Sorted first, the deal depends only on the pool's cards, `seed` and `known`, never on where the real cards lie (ADR 033, Decision 2.14);
6. renames each hidden card where the copy still names it, to a card drawn from its pool: past objects (`ZoneGone`) that nothing in the state points at (a card drawn unseen leaves its old object behind), and the option labels of another player's prompt; and the ability of a loot card another player is playing from hand (`Activating`, 19.221), which names the card dealt to its source and that card's loot ability; if the dealt card has none, it swaps cards with the first hidden card of its pool that has one, since everyone sees the card has one (`dealActivatedLoot`). A past object the state still points at, say a trigger of a monster that left play, keeps its card: the stack shows it;
7. reseeds the copy's RNG from the same generator: no real dice or draws.

`Known` holds the cards of each hand by seat, and of each deck's top (top first) and bottom (bottom up); `""` is a place not remembered. Its zero value remembers nothing.

What stays as it is, because `p` sees it or may know it: everything in play, slots and covered cards, discards, below the top too (open by R-ZONE-07; the view sends only the top, but every card went there in sight), bonus souls, cards outside the game, the revealed monster of a deck attack, deck and hand sizes, `p`'s own hand. Events are not part of the state; what they showed is the memory's work (`Known`, `world.Memory`, step 23.15). For it a `looked_at` of a deck card names the card's deck and depth (`Event.Deck`, hidden with the card), and a deck whose cards change places out of sight tells it: `ShuffleDeck` (a refill from the discard and setup too) sends `shuffled` (19.178); `SetDeckTop` and `DeckToBottom` send `deck_order`. Moves told by their own event (`top_choice`, `deck_bottom`: `deckToBottom`) send neither. A new such move needs `emitDeckOrder` (see [Bots](https://github.com/FourSoulsRepo/four_souls/wiki/Bots), Memory).

A new move into `ZoneOutside` or an `Under` list from a hand or a deck, face down, needs a line in `hiddenFrom`: today only a challenge's presents do that.

Tests in `cards/imagine_test.go`: `TestImagineKeepsTheView` imagines every step of simulated games of every set, 2 to 4 players, and each challenge, for every seat, and checks that the seat's `ViewFor` and, when it must answer, its `Allowed` are the game's, that the copy holds the same cards and passes `CheckInvariants`, and that the game's checksum stays. `TestImagineForgetsTheDeal` imagines the same steps twice, once from an imagined copy, and checks that one seed gives the same save, view and allowed intents: the copy does not depend on the real layout; `TestImagineForgetsTheDealKnown` does it with remembered cards. `TestImagineNamesNoHiddenCard` scans each copy's state as JSON for a card the seat cannot know (in a deck, another hand or outside the game, and not in its view or a discard), outside the redealt places; a copy with another player's play open must then play 60 random steps (19.221). `TestImaginePlayout` plays 200 random steps on imagined games. `TestImagineSeedsDiffer` and `TestImagineKnown` check the deal.

## Where things happen

| File | What |
|------|------|
| `turn.go` | turn steps, priority windows, the `run()` loop, win check |
| `stack.go` | stack items, resolving, dice rolls |
| `actions.go` | the action queue and replacement effects |
| `combat.go` | attacks, damage, death, rewards |
| `shop.go` | purchasing |
| `ability.go`, `activate.go` | effect blocks, activating abilities, targets |
| `triggers.go`, `statics.go` | triggered and static abilities |
| `choice.go` | `Choose` prompts (targets, order of replacements and triggers, penalties) |
| `allowed.go`, `aims.go`, `blocked.go`, `view.go` | allowed intents, their first targets, and why the rest are not; per-viewer hidden information |
| `record.go`, `situation.go` | step records, replay, resume; situation payloads |
| `explore.go` | a situation's table one move at a time: `Explore` (ADR 039), the website's step-by-step stack |
| `save.go` | save and load, also while a nested question waits (19.177) |
| `invariants.go` | state checks: `Load`, tests and fuzzing |

Cards are Go values built from effect blocks; see [Effect blocks](Effect-blocks).

## Card sets

Each set is a package under `cards/`, e.g. `cards/b2`, with one file per card. `cards.Sets()` lists every set and `cards.Find("b2")` returns one.

`mise exec -- go run ./cmd/cardgen -set b2` (from the root of the [game repo](https://github.com/FourSoulsRepo/four_souls), after `mise run engine-link` there, ADR 055) writes the files into this repo's clone from `card_db` data:

* each card file holds the printed text as a comment, the game data (kind, copies, stats, soul, rewards, keywords) and a `TODO(card):` line;
* a file with that line is a stub and is rewritten on every run;
* when you implement a card, delete the line: the file is yours and the generator never touches it again;
* `set_gen.go` lists every card of the set and is always rewritten, so keep the variable name the generator chose;
* data it cannot read (e.g. a printed `X` or a rolled reward) is listed as `Not generated:` in the comment.

The generator lives in the game repo's app module because the engine never imports `card_db`.

## Card status report

`mise exec -- go run ./cmd/cardgen -report` (in the game repo, linked as above) rewrites `docs/card-status.md`: progress per set, per engine kind, per printed type and per card.

* Not started: the card file still has the `TODO(card):` line.
* Implemented: the line is gone.
* Tested: the card also has `<card>_test.go` next to it, or situation files in its set's `testdata/situations/<card>/` (ADR 034); an `interactions/` file does not count.

A test fails when the committed report is out of date, so run the command after finishing a card.

## Challenges

A co-op challenge (ADR 028; rules in `docs/rules/challenges.md`) is a regular game with `Setup.Challenge` (an `*engine.ChallengeDef`) and `Setup.Difficulty` (`normal`, `hard`, `ultra`). `cards.Challenges()` lists the known ones and `cards.FindChallenge(id)` finds one; each lives in `cards/challenge` beside its cards. The challenge's card set is no playable set (`cards.Sets()` leaves it out), so the caller adds it to `Setup.Sets`. `NewGame` refuses a challenge without exactly 2 players (R-COOP-01), with bonus souls (R-COOP-02), without its set, or with a difficulty it lacks.

`ChallengeDef` holds the ID, the set's code, and per difficulty (`Levels`) the final boss and the rule card. After the regular setup, `NewGame` makes `Game.Challenge` (`challenge.go`): the timer at 8, the rule card as an object outside the game, then the def's own `Setup(g, difficulty)`. `inPlay` lists the rule card last, so its abilities work like any card's. Every `ChallengeState` field is `omitempty`, so a regular game saves exactly as before (`testdata/regular_save.json`, ADR 019).

* Timer: `startNextTurn` ticks it (`challenge_timer`, the rounds left) before the starting player's next regular turn, skipped or not; an extra turn adds no tick (R-COOP-08, Q-34). At 0 the game is lost at once.
* End: `WinChallenge()` (`challenge_won`, both players in `Winners`) or `LoseChallenge(reason)` (`challenge_lost`, the reason as its label and in `Challenge.Reason`, no winners). `checkWin` and `WinGame` do nothing in a challenge (R-CHAL-14).
* Rooms: after the room step, a room whose top object is older than the active player's previous turn goes to discard (R-COOP-11, Q-39). Object IDs only grow, so `TurnFrom` and `RoundFrom` keep the first object ID of each player's last two turns.
* View: `GameView.Challenge` (ID, difficulty, timer, rule card, presents, lost and reason) for everyone; each player also sees the partner's hand (R-COOP-07, Q-42). Hand events stay private as in any game.

### Final boss and minion slots

A challenge has two more slot rows beside the monster slots (`boss_slots.go`, R-CHAL-02 to R-CHAL-12): `Game.Bosses` (`FinalBossSlot`) and `Game.Minions` (`MinionSlot`). Both are `omitempty`, so a regular game saves as before; the view has `GameView.Bosses` and `GameView.Minions`.

* "Monsters in play" is `g.MonstersInPlay()`: the tops of the monster, final boss and minion slots, in that order (`MonsterRows()`). Attack targets, Mom's Eye Shadow, `TargetMonster` choices, "each monster" and every card's `monstersInPlay` (cardkit) use it.
* "Monster slot" effects stay on `g.Monsters`: covering, refilling, expanding, putting a card into a monster slot, deck attacks, Indomitable, Ace of Diamonds' count. So a final boss is never covered, and neither row is refilled.
* `Held(id)` is a final boss or minion: it can't leave unless it is killed (R-CHAL-04, R-CHAL-10, Q-37). `DiscardMonster`, `PutIntoDeck`, `SlotToDeckBottom` (and so `ToBottomRandom`) do nothing to it; `PutUnder` takes monster slots only.
* Boss armor (R-CHAL-05) is one rule in two places: `killObject` (both `Kill` and `KillObject`) gives a final boss 3 damage instead; `resolveDamage` caps one non-combat instance at 3 (`armored`). Combat damage is never capped.
* A dead final boss leaves its slot empty. A minion slot is removed when its card leaves (`takeFromSlot`); later minions' `Zone.Index` shift down (`dropMinionSlot`). `CheckInvariants` checks that every slot card's zone names its row and slot.
* `PutInFinalBossSlot(card)` is for a challenge's setup. `PutInMinionSlot(id)` (a monster deck card) and `MinionFromDeck()` give the card a new minion slot; an event there resolves, goes to discard, and its slot goes (R-CHAL-12).
* A minion dies like any monster; challenge-specific rewards are the challenge's job (R-KRAMPUS-14).
* `PutInMinionSlot` and `MinionFromDeck` emit `minion_arrived` (after the slot's `card_revealed`).

### How the Krampus Stole Christmas

The first challenge (14.22; rules R-KRAMPUS-01 to 15, open cases Q-30 to Q-41) lives in `cards/challenge`: `krampus.go` holds `Krampus` (the `ChallengeDef`), its setup and the shared parts; each card file builds its card from them. Nothing in the engine names Krampus: the cards use generic `CardDef` hooks and the presents API (ADR 028, Decision 6.4).

* Setup (`krampusSetup`): `PutInFinalBossSlot` with the difficulty's Pilfering Krampus, then `AddPresent` four times: the top treasure card goes outside the game, face down, with its counters (8/2/3/3, 12/4/3/3, 16/4/3/3).
* Presents (`challenge.go`): `ChallengeState.Presents` keeps kind, card, `Destroyed` and `Flipped`. Only the challenge's cards call `AddPresentCounters` (never below 0, nothing on a gone present; emits `present_counters`), `DestroyPresent` (to the treasure discard; `present_destroyed`; reports whether all 4 are gone), `FlipPresents` (once: `Holidays`, counters off, `presents_flipped`), `GivePresent` (a charged item, like any gained item; `present_given`) and `Forgo` (`forgone`, then the counters). `SoulsInPlay` is both players' soul value, characters too (Q-30).
* The boss cards print the boss rules, so they hold them:
  * `Guarded` (new hook): while it returns true the monster can't be attacked and takes no damage. `CanBeAttacked` checks it with `Unattackable` for attack targets, Mom's Eye Shadow's redirect and Monster Manual's forced attack; `resolveDamage` prevents the damage (`prevented`). Boss armor turns an outright kill into 3 damage first, so a guarded boss takes none (R-KRAMPUS-11).
  * The start-of-turn roll is a triggered ability with `RollTimes`: 1 roll, plus `minions / 2` on Hard or `minions` on Ultra Hard, counted once as it resolves (R-KRAMPUS-12, Q-41). Each roll resolves with its table result before the next.
  * `MustAttackRandom` (new hook, Normal only): while it lists attackable monsters and the duty is unmet (`Turn.RandomAttackMade`), the active player who can attack can't end the turn, and a declared attack goes to one of them picked at random (`random_pick`), with no deck option. With another forced attack (Monster Manual, the regular Krampus, Blind Rage's deck attack) the target choice offers it plus `ask.attack_random` (`Choice.Random`); a deck attack picked away stays owed (R-KRAMPUS-13, Q-31). The view sends the owed duty as `random_attack` (`randomAttackDue` of the active player), so the client can say it (18.35).
  * `NoSpoils` (new hook): asked as a monster dies, still in its slot; the dead card is marked `NoSpoils`, gets no rewards step and goes to discard instead of becoming a soul (R-KRAMPUS-14).
* The rule card holds the global modifiers and the goal; its triggered abilities are the active player's (`abilityController`):
  * All I Want for Christmas is an optional replacement: `Replacement.May` (new) asks the affected player yes or no (`ChooseMayReplace`) before it applies; a no counts as applied. `Replacement.Answers` may name the two answers instead of Yes and No, in the same order: take, decline (19.303). Krampus's are "Put N counters on the ¢ present" and "Gain N¢" (per kind); the client draws a `ChooseMayReplace` decline plain, as "View board" (`choice.ts` `plainAnswer`). It replaces a monster's reward part (`Action.Reward`, set by the rewards step and by roll rewards after the roll) or a dead card's soul (`ActBecomeSoul`; the card then goes to discard), only while that kind's present is face down (R-KRAMPUS-07, Q-32, Q-33). Other gains, and an item or event that becomes a soul, are not offered. With other replacements (Lucky Toe) the player orders them as usual, and the forgo is asked when its turn comes.
  * What's in the Box? triggers on `present_counters` that leave a present at 0; as it resolves, a present still at 0 is destroyed, then 3 or 4 `MinionFromDeck`; the fourth destroyed present calls `LoseChallenge` with `event.challenge_lost.presents` instead (R-KRAMPUS-08, R-KRAMPUS-09).
  * Happy Holidays! triggers on `gained_soul` while `SoulsInPlay` reaches 5, 6 or 7 and it has not happened; it flips the presents first, then asks the active player who gains each, ¢, loot, treasure, soul; a gone present is skipped (R-KRAMPUS-10, Q-40).
  * The goal: when the difficulty's Pilfering Krampus dies, `WinChallenge` (R-KRAMPUS-01).
* View: `ChallengeView.Presents` shows kind and counters face down; `destroyed`, `flipped`, the card once face up, and the player who gained it.
* Tests: situation files in `cards/challenge/testdata/situations/<card>/` (`setup.game`, 24.27, 24.34); Go for what they can't say: `krampus_test.go` (setup, whole seeded games won and lost, replay and load) and the views. `FuzzChallengeSets` flags 1 to 3 and `TestSimulations` play Krampus too (wiki [Fuzzing](Fuzzing)).

### Trick or Treat blocks

The generic pieces Trick or Treat needs (14.31; rules R-TRICK-01 to 17, open cases Q-43 to Q-54). Each is one shared rule in the engine; the challenge's cards (14.32) only use them, and any other card may too. Tests with test cards: `cards/trick_blocks_test.go`.

* Counters on players (`player_counters.go`): `Player.Counters`, on the player, not the character, so they stay on a death and a character change (R-MECH-13, Q-45). `AddPlayerCounters(p, name, n)` (never below 0; returns the change; emits `player_counters`), `PlayerCounters(p, name)`, `PlayersWithCounters(name)` (the choices of "remove a fear counter from a player", Q-51). The view has `PlayerView.Counters`. Objects and players share the counter list code (`countOf`, `addCount`). "Counters" of an object with no kind named are every kind (`counters.go`, R-MECH-12, 19.270): `AnyCounters` and `CounterKinds` leave out marks (`Mark`: a card's own bookkeeping kept among its counters, such as Lemegeton's owed items); `RemoveCounters` (a cost) and `RemoveCountersFromThis` (an effect) ask the player the kind of each counter while the choice matters (`ChooseCounters` during an activation, `Activation.Counters` keeps the picks); `RemoveAnyCounters` takes general ones first where no question fits (The Dead Cat's prevention); `RemoveAllCounters` takes all. Level counters are `LevelCounter`; Bum-Bo!'s `ActAddCounters` puts them.
* Evasion from counters: the static `MonstersHavePerCounters(StatMonsterDC, "fear", 2)` gives every monster in play (all three rows) +1 per 2 counters on the active player. It is a normal static, so `Evasion` reads it when each attack roll resolves, clamps it at 6, and the V-41 parts name its card (Q-52).
* Attack start: `startAttack` emits `attack_start` after `attack_target` when the target is a monster, so for a deck attack only once the revealed monster is in its slot; an event, a player or an item gets none. `AtStartOfAttackOnMonster()` triggers on it. `nextTriggerGroup` places attack-start triggers first, so they lie below the target's own triggers and resolve after them; the first roll waits for the empty stack (R-ATK-25, Q-53).
* Reward changes (`rewards.go`): `AddReward(id, kind, n, source)` and `SetRewardsToCents(id, n, source)` go into `Game.RewardChanges` (till end of turn; `rewards_changed`). `Rewards(id)` applies them in the order made: "become ¢" replaces everything before it, later additions add (Q-48). A dying monster's changes move to its dead card, and the rewards step reads `Rewards`, so doubling (Dinga) and the Krampus forgo (`Action.Reward`) work on the changed rewards. The soul is no reward.
* More damage taken: `StatDamageTaken`. `IncreaseDamageTaken(p, n, source)` is a boost till end of turn; Daddy Haunt is `YouHave(StatDamageTaken, 1)`. `resolveDamage` adds it to each instance a player takes after shields, before the `DamageMod` cards that lower damage (Dry Baby, The Dead Cat). Several add up (Q-46).
* Reveal till: `RevealTill(d, n, match)` reveals deck cards to everyone till `n` match (Boss Rush!'s 2 bosses). Matches wait at the deck's bottom for the caller to place them; the rest go to the discard. Once only matches are left the deck counts as empty and refills from its shuffled discard on top of them (R-ZONE-05, 19.290); after one refill it stops when the deck runs out again (Q-81).
* Damage order (`damage_order.go`, R-ABIL-33, 19.286): the target's next shield and each `DamageMod` card are a `DamageStep` of a `PendingDamage`. While more than one would change the damage (a shield always counts: it is used up; a mod is tried on a copy of the game), the player who takes it is asked `ChooseDamageOrder`: each option is the card, and its preview (`ReplacementPreview.Damage`, sent as `outcome.damage`) is the damage then taken. Each step applies once (R-ABIL-32). `StatDamageTaken` keeps its place: after a shield that went first, before any `DamageMod`. The answer finishes the damage and gives priority to the active player, as after any resolution. Bots pick an order with the least damage.
* Gained monster abilities: `RevealUntilMonster(p)` reveals monster deck cards (`card_revealed`) until a non-event monster, refilling from the discard if needed, then puts every revealed card on the bottom in random order (Q-22, `deck_bottom`); "" if none. `GainRevealedMonster(id, p)` gains that card's abilities till end of turn (Q-47). `GainAbilities` now adds gains up: the first stays in `Object.Gained`, later ones in `MoreGained`, each with its own end. Gained faces also bring `CombatMod` and `Unattackable`; other `CardDef` hooks stay the card's own. A gained "when this dies" triggers, since the death looks at the old object.
* Flip of the rule card: `Flip` also turns the challenge's rule card, which is outside the game; then only its face up has abilities (`CardOf`, ADR 023). `FlipThis()` is the shared "flip this" effect (Anima Sola uses it); "you may" wraps it in `cardkit.May`. `AtStartOfEachTurn()` is the trigger. The view's `ChallengeView.Card` shows the face up with `flipped` (ADR 023, option 5).
* Triggers 14.32 needs: `WhenAPlayerTakesDamage()` (new; one `damaged` per instance, none when prevented, Q-50), `WhenAMonsterDies()` (`died`, Q-54), and `rewards_gained` once per dead card whose rewards the receiver gains; `len(Rewards(e.Object))` tells whether there were any (Q-54.5).

### Trick or Treat

The second challenge (14.32; rules R-TRICK-01 to 17, open cases Q-43 to Q-54) lives in `cards/challenge`: `trick_or_treat.go` holds `TrickOrTreat` (the `ChallengeDef`, ID `trick_or_treat`), its setup and the shared abilities; the card files build on them. It uses the blocks above and nothing else new but one event.

* Setup (`trickSetup`): `PutInFinalBossSlot` with the difficulty's Mischievous The Haunt, then 12, 14 or 14 `trick` counters on it (`AddNamedCounters`). All three levels share the rule card `trick_treat_normhardultra`, Trick side up. The regular The Haunt stays in the monster deck (Q-49).
* The boss cards (`haunt`) hold:
  * `Guarded` while its trick counters exceed `SoulsInPlay` (R-TRICK-06, Q-30); equal is no guard. Boss armor turns an outright kill into 3 damage first, so a guarded boss takes none.
  * Fear: `WhenAPlayerTakesDamage` puts a `fear` counter on the damaged player, on each player at Ultra Hard; one per instance (R-TRICK-07, Q-50).
  * `MonstersHavePerCounters(StatMonsterDC, "fear", 2)` (R-TRICK-09, Q-52).
  * The death roll: on each monster death the active player rolls; 4–6 asks them which player with a fear counter loses one (`card.trick_treat.remove_fear`; no fear anywhere, no question; R-TRICK-10, Q-51).
* The rule card: both faces hold the optional flip (`AtStartOfEachTurn`, `cardkit.May`, `FlipThis`; the question names the side it would show) and the goal (any Mischievous The Haunt dies: `WinChallenge`), so a flip never drops them. Its triggers are the active player's (Q-44).
  * Trick: Nobody's Fool (`WhenAMonsterDies`: a trick counter off each final boss; Q-54) and Ghostly Trickery (`AtStartOfAttackOnMonster`, `RollTimes` 1, 2 or 3 by `Challenge.Difficulty`): 1–2 `IncreaseDamageTaken` on the active player, 3–4 `GainRevealedMonster` on the attacked monster, 5–6 `SetRewardsToCents(1)` (Q-46 to Q-48, Q-53).
  * Treat: You Don't Scare Me (`rewards_gained` of the active player whose dead card has `Rewards`; the same fear question; Q-54) and Hallows' Eve Bounty (one roll at every difficulty: `AddReward` 3¢, loot 1 or 1 treasure).
* Events: `GainRevealedMonster` now emits `abilities_gained` (Text: the gained card). History lines: fear gained and lost, trick counters off, damage taken up, rewards changed, abilities gained; a flip has its line already.
* There is no loss of its own: only the timer (R-TRICK-01).
* Tests: situation files in `cards/challenge/testdata/situations/<card>/` and `cards/challenge/*_test.go` plus `trick_or_treat_test.go` (setup, whole games), one test per rule and open case, with real cards (Boom Fly gained, Dinga and Blessing of the Sack on 1¢, Daddy Haunt, Chaos Card and Bomb! on the guarded boss), and seeded whole games won and lost. `FuzzChallengeSets` flag bit 3 and `TestSimulations` play it at every difficulty.

## Teams (2 vs 2)

A 2 vs 2 game (ADR 040; rules R-WIN-05 to R-WIN-09 in `docs/rules/win.md`) is a regular game with `Setup.Teams`: the team, 0 or 1, of each seat. `NewGame` refuses teams unless there are 4 players, two in each team, and no challenge (`checkTeams`, `teams.go`). Turn order stays seat order; the server seats the players so the order is A A B B or A B A B (R-WIN-06).

* State: `Game.Teams` keeps the teams, so saves, clones and rollback keep them; nil in a free-for-all game, which saves as before. `Game.Teammate(p)` is the other seat of p's team, `NoPlayer` without teams.
* Win: `checkWin` and `WinGame` add each winner's teammate, alive or dead, in seat order (`withTeammates`, R-WIN-07), with a `game_won` event for each. Two winners of different teams at one check make all four tie (R-WIN-03). Cards that win a player (Mom's Heart, Mega Satan) get this through `WinGame`; nothing else changes (R-WIN-08, R-WIN-09).
* View: `GameView.Teams` for every viewer.
* Records: `record.Setup.Teams`; a replay passes it back to `Setup.Teams`.
* Tests: situation files in `testdata/situations/win/` and `cards/fsp2/testdata/situations/moms_heart/` (`setup.game` type `team`, wiki [Situation payload](Situation-payload#game-type)); `teams_test.go` for setup refusals, clone, save and view; `TestTeamRecordReplays` in the game repo's `internal/server`.

## Giving ¢

A player gives ¢ to another player (ADR 041; rules R-BARTER-05 to R-BARTER-12 in `docs/rules/win.md`). `gift.go` holds the flow.

* Option: `Setup.GiveCents`, kept as `Game.Giving`; a challenge never has it (R-BARTER-10). Off, every offer is refused. Saves and records from before it read as off.
* Offer: `IntentGive`, `Choice` the receiver's seat, `Intent.Amount` the ¢. `check` sends it to `checkGift` before the usual priority check, so each refusal cites its R-BARTER rule and has player words (`refuse.give.*`; no priority gives `waitSay`'s words).
* Answer: the offer emits `gift_offered` (Player the giver, Amount, By the receiver + 1) and opens a `ChooseGift` question for the receiver, alive or dead: option 0 `ask.decline`, option 1 `ask.accept`, so the response timer and a kicked seat decline. `Choice.Owner` is the giver, `Choice.Amount` the ¢.
* Accept calls `GiveCents`, so `gave_cents` and its triggers (Social Goals goal 3) follow; giving is not gaining (R-BARTER-11). Decline emits `gift_declined`, same fields as the offer, and nothing else.
* Then the giver holds priority again with `Priority` untouched: the passes in a row stay (R-BARTER-08). Triggers of the gift go on the stack first, through `openWindow`.
* `Allowed`: one `IntentGive` per other player, `Amount` all the giver's ¢; send any `Amount` from 1 to it. `CanAct` ignores `IntentGive`, so the server still skips a player who could only pass or give (ADR 041, item 4.2).
* Situations: a `give` action, step or Explore move with `to` and `amount`; `setup.game.give_cents` (wiki [Situation payload](Situation-payload#giving-)).
* Records: `record.Setup.GiveCents`; `Intent.Amount` is left out of old intents, so old records replay unchanged.
* Limit: `maxGiftDeclines` (3) declined offers per player in one turn, to all receivers together (R-BARTER-12, EV-04). Accepted offers and amounts have no limit. `answerGift` counts a decline in `Player.GiftDeclines`; `healAll`, in the cleanup step after the end step, resets every player's count. After the 3rd decline an offer is refused with `refuse.give.declined`, so `Allowed` lists no `IntentGive` for that player until the next turn.
* Tests: `testdata/situations/barter/`, `cards/r/testdata/situations/social_goals/`, the Krampus challenge's `giving-cents-is-refused.json`, and `gift_test.go` (`Allowed` and `CanAct`, kept passes, challenge, a replayed record). `FuzzAllCards` gives on even seeds.

## How triggers are found

Every event goes through `emit` to `collectTriggers` (`triggers.go`). The card index (`newCardIndex`) also indexes the triggered and "as" abilities by the event they wait for (`triggerKinds`, EV-44, 34.13): `on[i]` lists the event kinds of card `i`'s abilities, each once, and `anyOn` holds every kind any card of the game waits for. An event whose kind no card waits for visits no object at all; otherwise `eachWorking` walks play with `eachInPlay` and each object's faces with `eachFace`, building no list, and a face with nothing for this kind is skipped before its abilities are read. The order stays the one of the full scan (play order, then faces, then abilities), so the trigger order of R-ABIL-15 does not change; `TestTriggerIndexSame` compares both on seeded games. Lingering abilities are not in the index: they are read apart, after the cards.

## The run loop must always settle

`run()` keeps doing automatic work (queued actions, triggers, step changes) until the game waits on a prompt. Any path that leaves no prompt and changes nothing spins forever. Rules for new code:

* every step either opens a priority window, asks something, or moves to the next step;
* a window step with no open window opens one again instead of returning;
* priority given while actions are queued is deferred (`Priority.Deferred`) and opened once the queue is empty;
* `maxRunSteps` turns an endless loop into a panic with a clear message, so tests and fuzzing fail instead of hanging. `Apply` recovers it like any other panic (below). The bound is 10,000: the sims' longest loop is 32 iterations (3000 games and 1500 challenges), so ten times that is far below it (ADR 048, Decision 3); a server spends milliseconds on a stuck loop, not a second.

## A panic costs one intent

A panic inside `Apply` is an engine bug. `Apply` recovers it (ADR 048, Decision 2) and returns an `*InternalError`: the panic value, the stack and the intent; its text holds the stack, so a failing test or fuzz run shows where. The game is then as it was before the intent: `restore` (`panic.go`) decodes the save origin and replays the steps since it (`Game.saved`, see "Saving while a nested question waits"), the same data a nested-ask save uses. It costs nothing until a panic happens; a clone before every step would cost about 100 µs and 400 KB.

The replay must rebuild the unsaved state too. So the origin keeps its unsaved side (`originSide`): the max HP cache, the forced rolls and the forced picks at that moment; `ForceRolls` after the origin adds to it. The rebuilt game must show the same cheap facts as before the step (`stepMark`: RNG, chain, step count, object count, ask number, log length, forced rolls left), or the restore counts as failed. A panic inside `check`, before the step changed anything, needs no restore.

With no save log (an imagined world has tracking off) or a failed restore, the game is broken: `InternalError.Broken` is set and every later `Apply` and `Step` returns `ErrBroken`. The flag is not saved. A game changed outside `Apply` since its origin (a test's direct call without a `Save`) fails its restore the same way. The same move panics again after a restore, so players must pick another. Fuzzers and sims still fail on an `InternalError`: an offered intent must be accepted.

`Step` computes its chain and the anchor's full checksum before it changes the save log, and puts `Chain` and `Applied` back if the checksum fails (EV-05).

## Max HP going down

HP left is max HP minus marked damage, and max HP comes from bonuses that can go away at any time (an item leaves play, a counter goes, a room changes). R-MECH-21 says a lower max HP also removes that much damage, so the HP left only drops when there was less damage than the loss. `checkMaxHP()` (`combat.go`) applies this for players and for in-play objects with HP: it runs at the start of `Apply`, after the intent, and on every `run()` step, and compares each max HP with the one from its last run. A player or monster that ends at 0 HP this way gets its death on the stack (R-DEATH-01). The last max HP (`g.maxHP`) is not saved and not in the checksum: between `Apply` calls it always equals the current max HP (19.46). So `run()` checks once more when it stops on a prompt: work done in its last pass (a card that left play) would otherwise leave the cache stale, and a loaded game, whose first check only records, would miss the drop (EV-16). `CheckInvariants` reports a stale cache (`staleMaxHP`; skipped before the first check and once the game is over). A test that puts a card in play by a direct call calls `Run()` before it checks the invariants. The check lists play into a buffer on the stack, and reports whether it changed anything; when the check after the intent changed nothing, the state is as it left it, so `run()` skips its own first check, which would find the same (EV-49, 34.13). A dirty flag that skips checks after unrelated changes is not used: a static's HP bonus may read any part of the state, so no list of changes that move max HP is provably complete.

## Free loot plays

Distant Admiration plays a given loot card "if able" without a loot play. `ActPlayLootFree` first runs the play checks except the loot play count (`lootPlayable()`, shared with the `IntentPlayLoot` check); a card that fails them, such as Butter Bean! with nothing on the stack, stays in hand. A playable card is marked in `Game.FreeLoot`, and the play spends no loot play for it (`spendLootPlay()`). A cancelled mode, target, or copy prompt clears the mark, so the card stays in hand at no cost (19.60).

## Replay and rollback

With rollback on, the History panel has an Undo button, and undone steps stay greyed:

![Undone rows greyed, with the rollback row](images/screen-rollback-undone.png)

`Step` returns a `StepRecord`: the intent, its events, and its checksum. The checksum extends a hash chain (`Game.Chain`, ADR 025): each step hashes the chain so far with its intent, its events and the RNG. Every 100th applied step (`Game.Applied`, `anchorEvery`) also mixes in a hash of the whole state, so a state that differs without showing in the history is caught there. `Game.Checksum()` is that whole-state hash. `Replay(setup, steps)` rebuilds a game from its setup; `ReplayFrom(state, steps, sets...)` rebuilds it from a saved base state (`Save`) instead. Both stop at the first step that is refused or whose checksum differs (`ErrMismatch`). Before an anchor the chain does not see a field that changed without an event (EV-15), so a `StepRecord` may carry `Full`, the whole state's `Checksum()` after the step; a replay checks every step that has it. `Step` leaves it 0: it costs one encode of the whole state. A rollback that sets `Full` on its last step knows the rebuilt game is the one played then.

### Checksums

Both hashes are FNV-64a over a binary form of the state, written by hand in `hash.go` (ADR 050, Decision 2, step 34.15): no reflection, no JSON, no buffer. `Checksum` writes the whole `Game`; the chain step (`chainWith`) writes the chain so far, the intent, each event and the RNG. Fields go in the order their struct declares them. An integer is a zigzag varint (the bytes of `encoding/binary`'s `PutVarint`), so the many zero and small fields take one byte; a `uint64` (the chain, the RNG) is eight bytes, little-endian. A bool is one byte, a string or slice its length and then its bytes or elements, a pointer a presence byte and then its value (an object's empty `ObjectExtra` hashes as nil, see "Object layout"), a message its key's name and each value with a kind byte (int, string, card, player). The form is the same on every platform: `int` is 64 bits on js/wasm too, and `mise run wasm-test` plays `TestGolden` there.

The checksum covers what the saved state holds: every exported field without `json:"-"`. The unexported fields are not state (`asks`, `saved`, `maxHP`, `cards`, `events`, the forced rolls and picks, `broken`), as before with the JSON hash. A nil and an empty slice hash the same. A message value of another kind than the four `msg.Args` reads back fails `Checksum` (and so `Step`) with an error, as it would fail a load.

`TestHashCoversEveryField` (`hash_test.go`) is the guard: by reflection over the types, it changes one field at a time, at every depth (a slice gets one element, a pointer a value), and fails with the field's path when the hash does not change. It walks `Game` for `Checksum` and `Intent`, `Event` and the RNG for the chain, so a field added later and not written in `hash.go` fails it. `TestHasherIsFNV64a` checks the inline hash against `hash/fnv`.

On an M4, `Checksum` of a mid-game state takes about 56 µs and allocates nothing (the JSON hash: about 380 µs and 5 allocations); `Step` costs about 1.1 times `Apply` (it was 1.9 times). Numbers: [Benchmarks](Benchmarks).

A rollback to before step k is `ReplayFrom(base, steps[:k], sets...)` (ADR 020, item 7). The base keeps the RNG, so the rebuilt game rolls and shuffles exactly as it did: a roll that is rolled back comes out the same again. Nothing reseeds. `undo_test.go` covers undoing a loot play, an attack and a purchase; the fuzz targets undo and redo at a random step.

`Barrier(Event)` (`barrier.go`) says whether an event stops a Soft rollback (ADR 020, item 4): dice, damage and death, hidden information seen, a turn's end, the game's start and end, and any private event but two: a card a player puts from their hand on the loot deck (private `moved_to_deck`, `privateNoBarrier`) shows no deck card, so a played card before it stays undoable (17.6); a kept or bottomed top card (`top_choice`, 19.90) follows its `looked_at`, which already is a barrier. Every event kind is sorted in `barrierKinds`; `TestBarrierKinds` pins the list and fails on a new kind until it is sorted.

`Load` needs the same engine; a base saved by another engine goes through `Resume` first (ADR 019).

### Load validation

`Load` (and so `Resume` and `ReplayFrom`) runs `CheckInvariants` on the decoded state, and again after a nested-ask replay; a broken state fails with `ErrInvalidState`, so a bad save is refused at load instead of panicking on its first use (ADR 048, Decision 5; EV-08). `CheckInvariants` never panics, on any state:

* shape: 2 to 4 players; `Players[i].ID == i` and `Objects[i].ID == i`; at least one object; teams as `checkTeams` wants; a challenge keeps one turn start per seat;
* references, found by type (`checkRefs`, a plan built once from the `Game` type, so a new field is covered without a line here): every `ObjectID` names an object, every `PlayerID` a seat or `NoPlayer`, every `CardRef` a defined card, every `AbilityRef` an ability its card has; a target that is a player names a seat. `ChallengeState.TurnFrom` and `RoundFrom` are object counts, so they may be one past the last object (`markFields`);
* seats the game reads: `Turn.Active`, `Priority.Holder`, `Waiting.Player` and `Waiting.Players` (nobody once the game is over), the open choice's player, the controller of a loot, ability or roll on the stack;
* counts never below 0: counters, the turn's loot plays, attacks and purchases, a player's per-turn counts, `MaxHand`, `WinSouls`; known enum values for zones, steps, prompts and stack kinds;
* an open choice can carry out every option the prompt lists (`answerLimit`) and holds what its answer reads (`Activating`, `Ask`, `Damage`);
* a waiting `Asking` the game does not hold by key finds its effect again: ability, mode, roll result and effect index (`askEffectOf`); a stack item's mode is one its ability has;
* then the zone checks fuzzing always ran.

A panic in card code it calls (HP statics) comes back as an error. On a 4-player game of every set with about 750 objects it takes about 75 µs; it runs at load, and after every step only in tests and fuzzing. `TestCheckInvariantsCatches` breaks a valid state once per invariant; `TestLoadRefusesBrokenSaves` loads the review's probe saves; `TestLoadMutatedSaves` changes one number of a save at a time and plays 50 steps on each save that loads.

`NewGame` gives a character to at most as many seats as the game has copies of it (`Setup.Characters`, EV-07).

### Saving while a nested question waits

An `Ask` keeps its answers in the state (`Asking`), but its questions and its `do` are Go code. While the game runs, `Game.asks` finds that code by `Asking.Key`. After a load the map is empty, and `Asking.Effect` finds the ask again only when it is the ability's own effect, the one `resolveAbility` applied (`Ctx.direct`). An ask made while another effect runs is nested: inside an Ask's `do` (Gimpy's "Loot 1, then discard"), inside a wrapper (`DestroyThis` of Plan C, Mom's Shovel, Forget Me Now) or inside a card's own `EffectFunc` (Berkano). No saved state can hold it (19.143, 19.177).

So `save.go` keeps such states out of saves (ADR 020, item 13). A state is clean when no nested ask waits (`clean()`, `NestedAsk()`). `Save` of a clean game writes the state as before. While a nested ask waits it writes the last clean state plus `replay`: the intents applied since then (`ReplayStep`; `apply` marks one that came from `Apply`, not `Step`, which only tests do). `Load` decodes the clean state and applies those intents, so the card's own code asks the nested question again, closures included. `ReplayFrom` and `Resume` go through `Load`, so a rollback base and a game kept over a restart work the same way.

To write the last clean state without copying the state on every step, the game keeps in memory (`Game.saved`, not saved) an origin: a clean state's bytes, taken at the first `Apply`, at a load, or at a clean `Save`. `Apply` logs each intent after it and notes the last clean point. The origin also moves forward on its own (EV-53): once `originEvery` (256) steps are logged, the next `Apply` at a clean state encodes the state as the new origin and starts an empty log, after its check and before it marks the state for a panic restore. So the log stays short all game, whatever the server does: a `Clone` copies at most about 256 steps (about 17 KB), and a nested-ask save and the panic restore replay at most about that many (about 5 ms). A new origin is one `json.Marshal`, about 0.4 ms and 400 KB, once in 256 steps: about 1 µs and 1.4 KB a step. The log can pass 256 only while a nested ask waits, as the origin moves at clean states only. A save at a nested ask replays the log from the origin up to that point, then replays the rest and checks the result is the game itself (`Checksum`); a game changed outside `Apply` since its origin (a test's direct call) fails the save rather than saving a wrong state. The save also writes that checksum (`sum`); `Load` checks the replay ends there and refuses with `ErrIncompatible` otherwise (EV-14): the steps ran differently on this engine, so the game is not the one saved. A save without `sum` (from before step 34.6) loads unchecked; a restart file with one fails `Resume` once, as its write-back now has the sum. A nested ask lasts a few steps (4 at most in 200 random games), and the origin is at most about 256 steps old, so the replay is short (`TestSaveLogStaysShort`). `StateMeaning` 3: a state kept by an older server may hold a nested ask, which would load as the wrong question. `StateMeaning` 5 (34.15): the chain and `sum` are binary hashes now, so a kept state's `sum` means another hash. `StateMeaning` 6 (34.15): an object's rare fields hash behind a presence byte, so the hashes changed again.

A rollback need not replay the whole game from its base (EV-47). Any `Save` is a base for `ReplayFrom`, a nested-ask one too (its replay runs first, then the steps). So a server keeps checkpoints: every K steps (256, say) a `Save` of the live game, best at a clean state (`!NestedAsk()`, cheaper), with the step it was taken at. A rollback to before step k replays from the latest checkpoint at or before k, with only the steps since it: at most K steps, about 31 µs each on an M4. A clean `Save` also moves the origin forward, so it costs the game nothing more. Checkpoints after the rollback target are dropped with the undone steps, and ones before the earliest step a rollback may reach can go, except the latest of them.

## Testing

* Rules tests name the rule they check (`R-…` IDs from the rules document).
* [Situation payload](Situation-payload): build a position from JSON, run intents, compare the result.
* [Fuzzing](Fuzzing): random games with invariant, leak and replay checks.
* Determinism: replaying the same setup and intents must give the same checksum after every step.
* Golden checksums: `TestGolden` and `TestRNGKnownAnswer` pin seeded games and the RNG; a change to them needs a `Version` bump, then `GOLDEN=update` ([Fuzzing](Fuzzing), ADR 048).

## Choice options in views

A choice shows its options as big cards over the dimmed board:

![A choice: big cards over the dimmed board](images/screen-choice-big.png)

`GameView.Options` tells the chooser what each option of a choose prompt points at (`OptionView`: an object, a player, a deck, or a stack item), one per `Waiting.Options`. Clients use it to let the player pick on the table. It is built from `g.Choice` at view time, so it is not saved state and does not change checksums.

`GameView.Activating` names the card whose mode, targets or counter kinds (`ChooseCounters`, 19.270) the open choice asks for, while a play or use is being put on the stack (`g.Activating`). Only the chooser gets it, like `Options`, so a hand card is never named to others. Clients aim from that card (15.34).

## Why an intent is not allowed

`Game.BlockedTurn(p)` (`blocked.go`, 15.29) lists what player p can't do now for the turn actions, each with a short reason for the player; `Game.BlockedCard(p, id)` gives the reasons for one card, asked for on a click; `Game.Blocked(p)` is both: every loot card in their hand, every card of theirs with an activated ability, every room with one, and attack, purchase and end turn. Allowed intents are left out. Each intent is run through `check` as if p held priority, with `Waiting` put back after: a refusal then gives the real reason, from `RuleError.Say`; no refusal means p only waits (`refuse.wait_priority`, or `refuse.answer_prompt` while p has another prompt open). The turn actions first say why the turn itself stops them (`refuse.not_your_turn`, `refuse.wait_stack`). `Say` is a message set with `deny` at the refusals a player meets; a cost that can't be paid says which (`costSay`). A refusal without words reads `refuse.not_usable` (`RuleError.Msg`). `Reason` stays English, for logs and developers. It is formatted only when read (EV-48, 34.13): `refuse` and `deny` keep the format and its arguments, `Error()` formats them, and `Apply` fills `Reason` on the refusal it returns, so callers outside the engine read the field as before; the many refusals `Allowed` and `Blocked` throw away are never formatted. Their arguments must be plain values (numbers, strings, card refs) that do not change later. Reasons never name a card, so they leak nothing. The server sends them as `update.blocked`; the engine itself never reads them.

## Counts in views

`PlayerView.LootPlays`, `Attacks` and `Purchases` are what a player may still do now, bonuses included (attacks and purchases only for the active player). `CardView.Counters` copies the object's counters. `CardView.Stats` is set on monsters only: live `HP`, `DC` and `ATK` from `HP`, `Evasion` and `MonsterATK`, and the printed ones from the card definition (the printed DC clamped like `Evasion`). Like `Options`, they are computed at view time.

Stat sources (V-41, 15.54): every stat bonus goes through `bonus()` in `statics.go`, which sums `eachPart()`: each boost of this turn and each static ability in play that applies now. `Parts()` lists the same rows, so the shown sum can never drift from the one the rules use. A `Part` names its `Source` object, its `Amount`, how long it lasts (`LastsInPlay` for statics, `LastsTurn` for boosts, `LastsNextRoll` for "next attack roll" boosts) and an optional `When` from the static (`"first attack roll"`). A conditional static is listed only while it applies. The shown ATK reads `atkGame()` (19.67): the game itself while the active player's combat damage is on the stack, else a shallow copy with the next attack roll made. So Champion Belt's +1 ATK shows ahead of the first attack roll and while its damage is on the stack, and goes once that damage is dealt or the roll missed; the rules still count it only for that damage. `Boost.Source` is the ability's source object (`Ctx.Source`); only used marks (`StatUsed`) leave it 0. The view sends the rows as `sources`: on `PlayerView` every effect on the player (ADR 037, 18.30) next to `printed_hp` and `printed_atk`, and on a monster's `stats` (HP, DC, ATK, plus the attacker's "monsters you attack" change while it is the target, as `Evasion` counts it). A source in a hand or deck shows neither its card nor its id (`publicCard`). `playerSources` (`view.go`) reads HP, ATK (from `atkGame`), then every stat in order except those in `notPlayerStats`: monster stats, `StatUsed`, `StatEternal` (one object, ADR 037 item 1.7), the game-wide `StatDoubleRewards`, `StatRollToOne` and `StatTwoDiceLeftChooses`, and the ones read their own way. Each has a key in `statKeys` (`TestEveryPlayerStatHasAKey`). A flag stat (`flagStats`: locks, no souls, the death-penalty item's receiver) sends amount 1. The DC to attack the player sends only the effect `PlayerAttackDC` uses (`playerAttackDCPart`, newest wins, R-MECH-06). Then the next attack roll's boosts, then one source per shield on the player from `Game.Shields` (`shieldViews`): stat `shield` with the prevented amount (none for the whole next damage) or `shield_cap` with the cap, lasting `turn`. A conditional static (a room on the fewest-souls players) is sent only to the players its `Applies` picks now; till-end-of-turn boosts keep their source after the card is discarded (Get Out of Jail Card). The view tests are in `cards/player_effects_view_test.go`. Last come the hidden effects that are no stats (`hiddenViews`, ADR 037 items 1.12, 1.13, 18.36): `skip_turn` (amount: turns, one source per run of one card, from `Player.SkipSources`; `Game.SkipNextTurn` keeps them), `extra_turn` (`Game.ExtraTurnSource`), `copy_next_loot` (`Player.CopySource`) and `lingering` (each `Game.Lingering` whose ability has `ShownOn`; nil shows it on no player, as Red Candle, whose number is its card's `dice`). The game-wide ones carry `everyone` and go to the player who made them (`madeBy`: the source's controller, which a card that left play keeps): `double_rewards` and `roll_to_one` boosts (`roll_to_one` sends its "2 or 3 becomes 1" as `numbers`, as Magic Marker left them, ADR 046 item 16; a static, Blessing of the Sack or Cursed Lil Haunt, lies on the table and is not sent), `compost` (`Game.CompostSource`, lasts `next_loot`), `many_dice` (Mutant Spider's dice not yet bound to a roll, lasts `next_roll`), and the lingering abilities shown with `ShownForEveryone`. A skip lasts `next_turn`. `next_attack_helper` (18.38) is on Sibling Rivalry's chosen player while `Turn.NextHelpers` holds them, and through that attack while `Attack.Share` does, lasting `turn`; its card is `Player.HelpSource`, which `HelpNextAttack` sets. Monsters that add helpers (Gus, Sisters Vis, Ultra Greed) lie on the table and share no rewards, so they send nothing. Their tests are in `cards/hidden_effects_view_test.go`.

Attack odds (15.94): `rollResult()` (`stack.go`) is a die with its changes as the roll resolves: 1 to 6, then Eternal D6's 2 or 3 to 1. The resolution and the view share it. `rollParts()` lists what a roll counts: roll changes, and for an attack roll the attack-roll changes and the next attack roll's boosts, as `useNextAttackRoll` uses them. `AttackView.Odds` is set once the attack is aimed at a card in play: the target's `Evasion`, the faces 1–6 whose `rollResult` reaches it (`Hits`), and the ATK of a hit, from a shallow copy of the game with `AttackRolls` one higher, so "first attack roll" statics count before the roll is made. Combat changes of the target or attacker (`CombatMod`) and helpers' rolls are not in the odds. A thrown roll's stack item gets `Sources` and, when they change it, `Final` in the view; `EvRollResolved` carries the same `Sources`, taken before the next-roll boosts are used.

How a view reads stats (34.11, EV-40, EV-42, EV-50): `ViewBase` asks `viewStats()` once. It lists every static of the cards in play (`staticsInPlay` in `statics.go`, in the order `eachPart` visits them), and each player's and monster's sources filter that list with `partsOf` instead of scanning play once per stat: the same boosts first, then the same statics, so the rows match `Parts` row for row. The game with the next attack roll made (`nextRollGame`) is copied once per view, when first needed, for every player's shown ATK and the attack odds; before, each player copied the whole `Game` twice. The list and the copy live only while one view is built; nothing is stored in `Game`, so a view still writes nothing into the game. `ViewBase` also reads once per player whether their hand is revealed (`revealsHand`), so `ViewFor` does not scan play per viewer. The stat tables `flagStats`, `notPlayerStats`, `notNumberStats` and `statKeys` are arrays by stat (`statSet`), not maps. Other stat reads of a view (HP, DC, ATK of a monster, loot plays, the stack's rolls) still go through `bonus()`. `TestViewStatsSame` (root package) plays real-set games and compares every player's sources and ATK, every monster's sources and the odds with the scanning reads kept in `view_cost_old_test.go`. `BenchmarkViewCost*` in `cards/view_cost_bench_test.go` measures one 4-player `ViewBase` and a whole server action. A server should build `ViewBase` once per step and take the judge's view from it with `ViewFor` too (EV-41).

## Who the stack waits for

In an open priority window, `GameView.Passed` lists the players who passed in a row (first passer first) and `GameView.Responding` lists those who may still respond, the waiting player first (V-11). Priority goes round once in turn order, so both come from `Priority.Holder` and `Priority.Passes`. Outside a window (a choice, a discard) both are empty. The server's automatic passes (N-05, N-16) go through the engine, so skipped players show up in `Passed`.

`Game.Threatens(item, player)` (`threat.go`) says whether a stack item may hurt a player: it targets them or their cards (unless the target was spent as a cost), it is damage to them or their cards, or its ability's `Takes` names them because it picks its victim only as it resolves. An item of the player's own, or of nobody (a death), never does. The server uses it to end "Wait for my turn" (15.84 – 15.86).

`GameView.Attack` is the active player's attack while it lasts: its target once chosen, and `Deck` for an attack declared on the monster deck. `GameView.Buying` is a declared purchase. Both come from `Game.Attack` and `Game.Purchase`, are public, and let every seat say what the active player does (15.30).

`GameView.Owed` is the attack the active player must still make this turn (R-ATK-03, step 37.26): `Targets`, `Deck`, `Left` and `Random`. `owedView` (`guards.go`) builds it from the same lists the engine enforces: `manualTargets`, `owedTargets`, `randomAttackDue` and `canAttack`. So a client draws it and works nothing out from the `Turn` fields. It is nil while the turn holds no duty, and empty while it holds one that can't be met now: a guarded boss, a card that can't be attacked, no attack left ("if able", R-ABIL-12), the end phase. An attack that is declared and has no target yet still owes its targets. Everyone sees it. The older `GameView.RandomAttack` and the `Turn` fields stay for older clients. `TestOwedViewIsWhatTheEngineEnforces` (`cards/owed_view_test.go`) plays seeded games and compares it with what refuses the end of the turn.

An event of a card from outside the game (R-ZONE-13) says so with the text `TextOutside`. On `card_revealed` it means that no deck gave the card: Dogma's The Harbingers (`PlaceFromOutside`), a challenge's final boss, and the monster under Friendly Ball (`FromUnder`), whose event also names the ball as `Source`. On `discarded` it means that no pile took the card: The Clicker's old item, and The Harbingers put into discard (R-CARD-40). The Harbingers drawn from the monster deck (Emergency Contact, Q-79) has no such text. One case keeps its deck's name: The Harbingers milled off that deck, as a bot's memory reads the name.

`GameView.WinSouls` is the soul value that wins (`Game.WinSouls`, R-WIN-01), so clients can show how close each player is (V-30).

## Private events

An event with `Private` shows its card only to `Player` and to the players in `SeenBy`; `FilterEvents` blanks `Card` and `Object` for everyone else (judges see all). `GiveHandCard` sets `SeenBy` to the giver, so a steal shows the card to the thief and the victim only (V-14). `Text` keeps the giver for all viewers. A death event's `By` is the killer plus 1, for the history (15.88). `Prev` is the object an event moved away under a new ID: the dead card of `died`, the stack card of a `discarded`, and the covered card of an uncovered slot's `card_revealed` (`uncover`, 19.72); a refill, a deck attack or setup leaves it 0. A dead card's held object is the `Prev` of its `discarded` (`ActDiscardObject`, with no player) or its `gained_soul` (`GainSoul`), so the client flies it from where it died (19.73). `TestEventKindsListed` keeps `testdata/event_kinds.txt`, every `EventKind`, for the client's history table.

## Messages

Every word a player reads from the engine is a message (ADR 021, 16.4): `Msg{Key, Args}` in the package `msg` (`rules_engine/msg`, EV-59), sent as `{"key": "refuse.attack_cost", "args": {"n": 2}}`. The words are only in the game repo's `frontend/src/locales/en.json`; each client shows the line in its own language, so records and saves hold no language. Values are numbers, plain strings, cards (`CardArg`, `{"card": ref}`) and players (`PlayerArg`, `{"player": seat}`); `Args` keeps their order and encodes as one object, so the state has no Go map.

Keys are declared once, at package level, with `NewKey("area.name")`; `Keys()` lists them. Areas: `refuse` (reasons: `Block`, `Aim`, `RuleError.Say`, deck ratios), `prompt` (the engine's own questions), `event` (stack labels: `StackItem.Label`, on `stack_added`, `stack_resolved`, `cancelled` and `dice_rolled` as `Event.Label`), `ask` (options and questions many cards share), `card.<card id>.<name>` (a card's own lines) and `error` (server and app errors). The engine's keys are in `keys.go`; shared options (`AskYes`, `CardOption`, …) in `msg/options.go`, the pile options (`DeckOption`, `DiscardOption`) in the root `msg.go`; shared card questions in `cards/cardkit`. `Key` is a struct, so a bare string never compiles as a key, and `CheckInvariants` fails on a prompt or stack label whose key was not declared.

The package `msg` needs no game: it holds `Key`, `Msg`, `Arg`, `Args` and their JSON, the key registry (`NewKey`, `Keys`, `Declared`), the value builders, the shared options and `PlainWith`. `PlayerID` and `CardRef` live there too, so it imports nothing of the engine. The root package aliases them (`type Msg = msg.Msg`, `type PlayerID = msg.PlayerID`, …) and forwards the functions, so card code and the game keep writing `engine.Msg`, `engine.NewKey` and `engine.CardOption`. What needs a game stays in the root: `Game.Plain`, `PlainOptions`, `OptionIndex`, and the pile options, which need `DeckKind`. `FuzzArgsJSON` (`msg/args_json_test.go`) checks the hand-written `Args` JSON against `encoding/json` and reads it back.

What stays a plain string: `Event.Text`, a code for the client and for card triggers ("combat", "attack", "starting item"), never shown as it is; an ability's and a mode's words, which are card data (`StackItem.Text`, `ModeView.Text`, the `{text}` of `ask.words`, `ask.ability` and `event.words`) until card texts are translated (16.5 and later); `RuleError.Reason` and other Go errors, for logs.

Tests and situation payloads answer prompts by an option's plain form (`Game.Plain`): a card's ref, `"player 2 (cain)"`, a number, a card's own words, `"card: words"` for an ability, else the key and its values (`"ask.yes"`, `"ask.slot_card 1 fly"`). `Msg.String()` is the same without the game, for logs and test failures.

`TestServerKeys` (`keys_test.go` in the game repo's app module, which links the engine, every card set, the server and the app) writes the registry to the game repo's `frontend/src/locales/server-keys.json`; `mise exec -- go test . -run TestServerKeys -update` rewrites it (linked, for a new key of this clone), and the test fails while it is stale. `TestServerKeysInEnglish` fails on a declared key with no line in `en.json`; the client's `i18n.test.ts` reads the file for its unused-key check.

Engine 0.4.0 made this change; `StateMeaning` 2 ends games kept over a restart from before it. The engine keeps no old formats: it replays only records of its own `Version` (ADR 049).
