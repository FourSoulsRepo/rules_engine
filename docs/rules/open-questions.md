# Open questions

Cases the sources do not settle, or old rulings to re-check (R-03).
Each case: question, sources, options, status.
Resolved cases later become situation payload tests (step 4.11).

Status: **Owner** = needs the owner's decision; **Resolved**; **Parked**.

Basis of an answer (see "Rulings to revisit" at the end):
1. **Official**: the rulebook (S-OFF), the designers or the rules team.
2. **Community**: only players answered (Discord, Reddit); we follow them.
3. **House**: no ruling found, or the sources disagree; the owner chose.

On 2026-10-09 the owner parked every open decision for later.
On 2026-12-22 the owner said of Q-80 to Q-99: "I don't know; research from what we already have or keep them for the future."

## Decisions for the owner

### Q-01 Mulligan

1. Question: may players redraw their starting hand?
2. Sources: no mulligan in S-OFF or S-RU; the TTS table has a house-rule button.
3. Options: (a) no mulligan, as official; (b) optional host setting.
4. Proposal: (a), per R-SETUP-13.
5. Status: **Parked** again by the owner (2026-10-09); the engine has no mulligan.

### Q-02 First player

1. Question: how is the first player chosen?
2. Sources: S-OFF suggests "the saddest player", or the lowest dice roll, or any fair method.
3. Proposal: every player rolls a D6; lowest goes first; reroll ties (GS-06).
4. Status: **Resolved** (2026-10-09): the lowest roll, as the engine does; Cain overrides it.

### Q-03 Two vs two teams (GS-05)

1. Question: how do teams play? The official rules have no team mode.
2. Open points:
   1. Turn order: alternate teams (A1, B1, A2, B2)?
   2. Win: combined souls of the team, and how many?
   3. Can teammates give each other items or loot (bartering forbids it)?
   4. Who gets rewards and souls when a teammate kills a monster?
3. Options: (a) design house rules; (b) park 2 vs 2 until later.
4. Status: **Parked** until after the MVP (2026-10-09).
5. Status: **Resolved** (2026-12-04): (a), R-WIN-05 to R-WIN-09; step 27, ADR 040.
   1. Turn order: the host picks A A B B or A B A B.
   2. Win: a player with 4 souls wins; the teammate wins too.
   3. No giving between teammates.
   4. Rewards and souls go to the killer, as usual; card text unchanged.
   5. Teams: the host sets them in the lobby, or random seats.
6. Basis: **House**.

### Q-04 Co-op timer on death

1. Question: does the co-op timer drop on any death, or only a death during that character's own turn?
2. Sources: S-OFF says "during their turn"; S-RU says on any death.
3. Proposal: follow S-OFF (trust order).
4. Status: **Parked** (co-op is future, GS-11).
5. Challenges never tick on a death; see Q-35 (2026-11-10).

### Q-05 Bartering in a digital game

1. Question: how do players barter (R-BARTER-01)?
2. Proposal: a "give ¢" action usable any time, even without priority; promises stay in chat or voice, unenforced (R-BARTER-04).
3. Status: **Resolved** (2026-10-09): no bartering for now; the engine keeps room for it (ADR 005).
4. Reopened (owner, 2026-12-14): Social Goals! needs giving ¢.
5. Status: **Resolved** (owner, 2026-12-14): R-BARTER-05 to R-BARTER-11; ADR 041.
   1. Only while holding priority, not "any time".
   2. The receiver accepts or declines.
   3. A host option, on by default; off in challenges.

### Q-06 Official variants as host options

1. Question: offer the official variants Mini-draft (R-SETUP-14) and Eden Only (R-SETUP-15) in detailed setup (GS-10)?
2. Note: S-OFF recommends Mini-draft for 2-player games.
3. Status: **Resolved** (2026-10-09): neither variant for now; standard setup only.

### Q-07 Choosing a dead player

1. Question: may "choose a player" pick a player who is already dead this turn?
2. Sources:
   1. Ed (2018, R-07 #4): you can damage dead players ("beating the corpse").
   2. Yuggy (S-YUG, Reddit etdouue, fmz4v53; Ed's tweet 1085299878199062528): you can't choose a dead player; only damage that picks no one (all players, the player to your left) hits them. The Isaac boss then makes you damage yourself.
3. Engine now: dead players stay valid choices (R-07 #4).
4. Options: (a) keep; (b) dead players can't be chosen when a living one could be.
5. Proposal: (b), with the source note; R-07 #4 then means untargeted damage only.
6. Status: **Resolved** (2026-10-12): (b), as Yuggy rules (R-ABIL-35).
7. Basis: **Official**: Yuggy and Edmund.

### Q-08 The 3+ player symbol

1. Question: R-CARD-32 removes 3+ player cards in 2-player games; which Base Game cards have the symbol?
2. Sources: S-OFF (3+ Player Only Symbol); Yuggy (Reddit kh7ze7n, jdlljs9): no loot card has it; Satan does.
3. Gap (closed): card_db now has `three_plus`, read by the scraper from foursouls.com.
4. Proposal: the scraper in `FourSoulsRepo/tools` reads the symbol into card_db; the engine then removes those cards in 2-player games.
5. Status: **Resolved** (2026-10-12): (proposal) R-CARD-32 applies.
6. Base Game V2 cards with the symbol (11):
   1. Monsters: Dople, Evil Twin, Rage Creep, Satan.
   2. Treasure: Brimstone, Curse of the Tower, Golden Razor Blade, Monster Manual.
   3. Treasure: Razor Blade, Remote Detonator, Trinity Shield.
7. Basis: **Official**: S-OFF and Yuggy.

### Q-09 Two of Clubs twice

1. Question: does a second Two of Clubs this turn double the loot again?
2. Sources:
   1. No: Ed; the S-RU FAQ (row 1 below); the tournament server's practice (S-DIS, 2024-05-30).
   2. Yes: Yuggy and another rules lead, as quoted on that server.
3. Engine now: no; a replacement applies once per event (R-ABIL-32).
4. Proposal: keep "no" until Yuggy's ruling is found in writing.
5. Status: **Resolved** (2026-10-12): (a) no stacking (R-ABIL-36).
   1. The S-RU FAQ says the wording matters; the card doubles once.
6. FAQ: explain this case in the rules FAQ (11.7); players often ask.
7. Basis: **House**: the sources disagree (Ed and S-RU against Yuggy as quoted).

### Q-10 Fruitcake: whose rolls are "in a row"

1. Question: "Each time a player rolls the same result twice in a row on the same turn".
   1. Does it look at each player's own rolls, or at the last two rolls of anyone?
2. Sources:
   1. No ruling in S-OFF, S-YUG, Reddit, X, or the web (searched 2026-10-13).
   2. S-DIS (2023-12-06): each pair counts; three in a row recharge twice.
   3. S-DIS: of Mutant Spider's dice only the chosen result counts.
   4. S-YUG on Euthanasia: final results after changes count.
3. Options: (a) per player; (b) any two rolls in a row.
4. Engine now: (a), as R-DICE-08.
5. Status: **Owner**, open (2026-10-13); keep (a) until a ruling is found.
6. Basis: **House**: no ruling found; the engine keeps (a) meanwhile.

### Q-11 PHD: once per roll

1. Question: "You may add or subtract 1 from any of your non-attack rolls."
   1. A changed roll lets "would roll" effects look again (R-DICE-05).
   2. May PHD change the same roll again, 2 → 3 → 4?
2. Sources: no ruling in S-OFF, S-YUG, S-DIS, Reddit, X, or the web (2026-10-13).
3. Options: (a) once per roll; (b) any number of times.
4. Status: **Resolved** (2026-10-13): (a); (b) looks like a bug (R-DICE-10).
5. Basis: **House**: no ruling found.

### Q-12 Euthanasia: which rolls are "in a row"

1. Question: "Each time you roll the same result twice in a row on an attack roll on the same turn".
   1. Must both rolls be attack rolls, or any roll then an attack roll?
2. Sources:
   1. No ruling on this point in S-OFF, S-YUG, Reddit, X, or the web (2026-10-13).
   2. S-DIS: it works on bosses; a rerolled second roll counts by its final value.
   3. S-DIS: it triggers before combat damage; you must control it as the roll resolves.
3. Options: (a) two attack rolls in a row; (b) any roll, then an attack roll (as R-DICE-08).
4. Engine now: (a), as R-DICE-09.
5. Status: **Owner**, open (2026-10-13); keep (a) until a ruling is found.
6. FAQ: explain the difference from Fruitcake (R-DICE-08) in the rules FAQ (11.7).
7. Basis: **House**: no ruling found; the engine keeps (a) meanwhile.

### Q-13 Damage loops at 0 HP

1. Question: may a player at 0 HP loop "when you take damage" triggers?
   1. Example: Forever Alone with Gurdy Jr., while their death waits on the stack.
   2. Each activation deals 1 damage; the damage recharges Forever Alone.
2. Sources:
   1. S-OFF §559: an object at 0 HP still takes damage.
   2. S-X: Edmund, dead players still take damage ("beating a carcass").
   3. S-YUG: "take 1 damage" costs could be used over and over when dead.
   4. BGG 2019: Blue Baby may respond to lethal damage with Forever Alone.
   5. BGG 2023, The Maestro Team: damage to 0 HP still fires damage triggers.
   6. BGG 2019, designer Daniel Cochran: breaking the game with loops is fine.
   7. No ruling on this exact combo in S-RED, S-DIS, S-X, or BGG (2026-10-13).
3. fouronlinesouls.net (2026-10-13):
   1. The death goes on the stack above the recharge trigger.
   2. The death resolves first; the penalty deactivates Forever Alone.
4. Options: (a) official, the loop is legal; (b) death above the triggers;
   (c) house rule: damage at 0 HP fires no "take damage" triggers.
5. Engine now: (a).
6. Status: **Resolved** (2026-10-13): (a) by default; (c) as a match option (GS-12, 14.8).
7. Basis: **Official** for (a); (c) is a house option.

### Q-14 Magic Marker: which numbers

1. Question: "Change a number in the effect text of a card in play or loot being played by 1".
   1. Cards are Go code; the engine does not know every number in the text.
2. Options: (a) only numbers in common blocks; (b) every card lists its numbers.
3. Status: **Resolved** (2026-10-19): (a) now (R-ABIL-39); (b) is future work (CD-13).
4. Basis: **House**: an engine limit, not a rules question.
5. Owner (2026-12-22): (b) now, in step 32 (ADR 046).
6. Done in step 32 (32.7): R-ABIL-39 is (b); the card is back in games.

### Q-15 Lemegeton used more than once

1. Question: after two uses, must two different items be destroyed?
   1. "The next time your turn ends, destroy a non-eternal item you control."
2. Sources:
   1. S-DIS (2024–2026): the same item may be chosen each time; the rest do nothing.
   2. Reddit: "every activation destroys an item".
3. Our rules: the item is a target, chosen as each trigger goes on the stack (R-ABIL-05).
   1. All triggers may target one item; the first destroys it, the others fizzle.
4. Options: (a) as our rules and S-DIS; (b) each trigger destroys a different item.
5. Status: **Resolved** (2026-10-19): (a), rules as written.
6. Basis: **Community**: S-DIS and the rules as written.

### Q-16 Spindown Dice on a Bag Lunch without counters

1. Question: "Destroy an item. If it was controlled by a player, they may steal an item from the shop."
   1. Bag Lunch replaces its destruction with a counter.
   2. May its controller still steal from the shop?
2. Sources: S-DIS split; no ruling in S-OFF, S-YUG, Reddit, X (2026-10-19).
3. Options: (a) yes, the second sentence is not "if you do" (R-MECH-02); (b) no, nothing was destroyed.
4. The English print says "Destroy an item."; an earlier text said "a non-eternal item".
5. The Russian print: "a non-eternal item"; it has no "if you do" either.
6. Status: **Resolved** (2026-10-19): (b); the engine follows the Russian print.
   1. Only a non-eternal item can be chosen; Bag Lunch can.
   2. The steal needs the destruction; Bag Lunch's counter stops it.
   3. The same as Berkano (Q-19).
7. Basis: **House**: no ruling found; the Russian print decides.

### Q-17 Rib of Greed and stealing

1. Question: "Abilities and the death penalty can't make you discard loot cards or lose ¢."
   1. Does it stop another player stealing your ¢ (Magnet)?
2. Sources: Reddit asked Yuggy; no answer found (2026-10-19).
3. Our rules: stealing is giving, not losing (R-MECH-35, R-MECH-38).
4. S-OFF: "lose" moves ¢ to the game's pool; a steal is the other player giving ¢.
5. Options: (a) steals still work; (b) Rib of Greed stops them too.
6. Status: **Resolved** (2026-10-19): (a).
7. Basis: **House**: no ruling found; follows our rules on giving.

### Q-18 The Clicker: the new character's state

1. Question: The Clicker replaces your character; is the new one charged?
2. Sources:
   1. S-DIS: cards enter play charged; the player is not healed.
   2. Damage stays with the player (R-MECH-19).
3. Options: (a) charged, as any card entering play; (b) keeps the old character's state.
4. Status: **Resolved** (2026-10-19): (a).
5. Basis: **Community**: S-DIS.

### Q-19 Berkano: a steal without a destruction

1. Question: "Destroy an item. If that item was controlled by a player, they steal an item from the shop."
   1. If the item is not destroyed (eternal, Bag Lunch), do they still steal?
2. Sources:
   1. English and Russian prints: no "if you do"; an earlier English text said "non-eternal".
   2. S-DIS (2025-04-11): an eternal item may be chosen; nothing is destroyed, nobody steals.
   3. No ruling in S-OFF, S-YUG, Reddit, X, or the web (2026-10-19).
3. Options: (a) they steal anyway; (b) only if the item was destroyed.
4. Status: **Resolved** (2026-10-19): (b), as Spindown Dice (Q-16).
5. Basis: **Community**: one S-DIS answer.

### Q-20 Social Goals: whose progress counts

1. Question: "Note each goal as players complete them."
   1. Does every player add to one tally, or must one player reach a goal alone?
2. Sources:
   1. English and Russian prints say the same.
   2. No ruling in S-OFF, S-YUG, S-DIS, or the web (2026-10-19).
3. Options: (a) one shared tally; (b) one player alone; (c) one player in one turn.
4. Status: **Resolved** (2026-10-19): (a), while the room is in play.
5. Basis: **House**: no ruling found.

### Q-21 Pity for the Poor: how many free purchases

1. Question: "may purchase a shop item for 0¢ on their turn."
2. Sources:
   1. English and Russian prints say the same.
   2. No ruling found (2026-10-19).
3. Options: (a) every purchase costs 0¢; (b) the first each turn; (c) an extra purchase.
4. Status: **Resolved** (2026-10-19): (a); the number of purchases is unchanged.
5. Basis: **House**: no ruling found.
6. TS-Four-Souls (step 31, 2026-12-22): (b), only the first purchase each turn.

### Q-22 Cards put on the bottom: in what order

1. Question: who orders several cards put on a deck's bottom?
2. Sources:
   1. Most cards don't say; Black Candle says "in any order".
   2. Ouija Board says "in a random order".
   3. No card looks at or takes from the bottom.
   4. The order matters only when the deck runs out.
   5. No ruling found (2026-10-19).
3. Options: (a) the player orders them; (b) always random.
4. Status: **Resolved** (2026-10-19): (b), even for Black Candle (19.27).
5. Basis: **House**: questionable; the owner saw no use for the prompt.

### Q-23 A soul that can't be destroyed

1. Question: what does "destroy a soul you control" do to an Eternal soul?
   1. Example: The Bone became a soul; it was a starting item, so Eternal.
   2. XX Judgement offered it; picking it destroyed nothing (19.36).
2. Sources:
   1. R-ABIL-18: an Eternal object can't be destroyed.
   2. The Bone's soul "loses all abilities".
   3. No ruling found on Eternal souls (2026-10-20).
3. Options:
   1. (a) A soul with no abilities is not Eternal.
   2. (b) Souls that can't be destroyed are not offered.
4. Status: **Resolved** (2026-10-20): both (a) and (b).
   1. The Lost's own soul is a character soul; it is never offered.
5. Basis: **House**: no ruling found.

### Q-24 "An attack on a monster" after a deck attack

1. Question: does "cancel an attack on a monster" work on a deck attack?
   1. Cards: Emergency Contact, IBS.
   2. Case: the deck attack revealed The Fallen (19.62).
2. Sources:
   1. S-OFF Attacking: abilities about an attack *declared* on a monster.
   2. They ignore an attack declared on the deck, even after a reveal.
   3. Neither card says "declared".
   4. No ruling found: Yuggy, Reddit, Discord, X (2026-10-26).
3. Options:
   1. (a) No: any attack on the deck is not an attack on a monster.
   2. (b) Yes: once a monster is revealed, the attack is on it.
4. Status: **Resolved** (2026-10-26): (b).
   1. R-ATK-05 now names "declared".
5. Basis: **House**: no ruling found.

### Q-25 Deactivating a passive item

1. Question: can "deactivate an item" pick a passive item?
   1. Cards: Hourglass, Curse of Impulse.
   2. Case: Hourglass deactivated Dad's Lost Coin (19.64).
2. Sources:
   1. R-ABIL-10: a ↷ ability costs deactivating its object.
   2. R-DEATH-14 deactivates only what has a ↷ ability.
   3. No rule says a passive item can't be deactivated.
   4. No ruling found: rulebook, Yuggy, Reddit (2026-10-26).
3. Options:
   1. (a) Any charged item; a passive one loses nothing.
   2. (b) Only items with a ↷ ability.
4. Status: **Resolved** (2026-10-26): (b), the owner's reading.
   1. R-MECH-54 states it.
5. Basis: **House**: no ruling found.

### Q-26 A roll changed to the value it has

1. Question: is a roll set to its own value changed?
   1. Cards: Godhead, I. The Magician, Libra, PHD, Telepathy for Dummies.
   2. Case: a 1 set to 1 while Dad's Lost Coin was declined (19.66).
2. Sources:
   1. R-DICE-05: a change sends the roll back to R-DICE-04.
   2. No rule says what a change to the same value is.
3. Options:
   1. (a) No change: "would roll" triggers do not look again.
   2. (b) A change: they look again and ask again.
4. Status: **Resolved** (2026-10-26): (a), the owner's choice.
   1. R-DICE-13 states it.
   2. Rewards use "when you roll" and fire once either way (R-DICE-06).
5. Basis: **House**: no ruling found.

### Q-27 Golden Trinket and a gained gain-¢ replacement

1. Question: does Golden Trinket take Bum-Bo!'s "gain ¢ levels up" as one of its abilities?
   1. Cards: Golden Trinket, Bum-Bo!.
   2. Case: Bum-Bo! has a gold counter; the trinket is in play; the player gains ¢.
2. Sources:
   1. Golden Trinket: "This has the abilities of other items with gold counters on them."
   2. Bum-Bo!'s gain-¢ text is a replacement, not an ↷ ability.
3. Options:
   1. (a) Only triggers, ↷ abilities and statics are gained; the engine does this now.
   2. (b) Replacements are gained too; the levels go on the trinket.
4. Status: **Owner** (2026-10-29): the owner has not decided. Test: `TestGainCentsReplacementGained`, skipped.
   1. The engine's (a): `cards/r` file `golden_trinket/a-dime-levels-bum-bo-not-it.json`.
   2. Owner (2026-11-25): kept for later; the file waits for the answer.
5. Basis: **House**: no ruling found.

### Q-28 Two gained ↷ abilities on one item

1. Question: may an item use two ↷ abilities gained in one turn?
   1. Cards: Golden Trinket with gold on Bum Friend and on Tech X.
2. Sources:
   1. R-MECH: a ↷ cost taps the item it is on.
   2. Golden Trinket gains the abilities; the tap belongs to the trinket.
3. Options:
   1. (a) One ↷ per turn for the item; the engine does this now.
   2. (b) Each gained ability has its own tap.
4. Status: **Owner** (2026-10-29): the owner has not decided.
   1. Test: `cards/r` file `golden_trinket/bum-friend-and-tech-x-share-its-one-tap.json`.
   2. Owner (2026-11-25): kept for later; the file waits for the answer.
5. Basis: **House**: no ruling found.

### Q-29 The first attack roll and a target's trigger

1. Question: is the first attack roll thrown before "when an attack is declared on this" resolves?
   1. Cards: Pride, Rag Mega, Gus, Sisters Vis, Dogma, Angelic Intervention.
2. Sources:
   1. S-OFF: target triggers come with the declaration; the attack then starts.
   2. S-OFF names no moment for the first roll.
   3. S-RED: the trigger enters the stack; then combat starts.
   4. S-YUG (a purchase): a trigger on the target passes priority; the purchase ends after it.
3. Options:
   1. (a) The trigger resolves first; then the first roll; the engine does this now.
   2. (b) The die is thrown at once, under the trigger (before 19.151).
4. Status: **Owner** (2026-11-10): (a). Tests: the b2 file `pride/resolves-before-the-first-roll-is-thrown.json`.
   1. In `cards/r`: `rag_mega/` and `dogma/` `its-discard-resolves-before-the-first-attack-roll.json`.
   2. Also `angelic_intervention/cancels-an-attack-on-the-deck.json`.
5. Basis: **Community**: S-RED and an S-YUG purchase ruling; no official one.

### Q-30 "Souls controlled by all players" in a challenge

1. Question: does Krampus count soul cards, or soul value?
   1. Rules: R-KRAMPUS-10, R-KRAMPUS-11.
2. Sources:
   1. S-MAE: "the number of souls controlled by all players".
   2. R-CARD-21 (S-OFF): abilities that count souls count total soul value.
   3. No challenge ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-10).
3. Proposal: the sum of both players' total soul value.
   1. Character soul values count too (R-CARD-35).
   2. Checked whenever a soul total changes, like the win check (R-WIN-02).
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **Official**: R-CARD-21 applies to every count of souls.
6. Trick or Treat counts souls the same way: R-TRICK-06 (2026-11-11).

### Q-31 Normal Krampus: the forced attack on a random minion

1. Question: "players must attack a random minion once each turn if able".
   1. Who picks the minion, and when?
   2. Rule: R-KRAMPUS-13 (Normal only; the Hard and Ultra Hard cards lack it).
2. Sources:
   1. S-MAE: Normal boss card and rules page.
   2. R-ATK-22: "must attack this once each turn if able".
   3. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-10).
3. Proposal:
   1. The duty is met once an attack this turn went to a minion.
   2. While unmet, a minion is in play and an attack is possible, the turn can't end.
   3. While unmet, the next attack declared goes to a minion; the player picks no target.
   4. The game picks the minion at random, among minions that can be attacked.
   5. The pick happens when the target would be chosen (R-ATK-02), after the declaration's priority.
   6. A deck attack is not allowed while the duty is unmet.
   7. Minions that come later in the turn bring the duty if an attack is still possible.
   8. With another forced attack (Krampus, Blind Rage): the attacker picks which first (R-ATK-03).
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-32 "All I Want for Christmas" with a mixed reward

1. Question: a monster gives ¢ and loot; what can be forgone?
   1. Rule: R-KRAMPUS-07.
2. Sources:
   1. S-MAE: forgo "the reward or soul"; counters "equal to the amount of that resource foregone".
   2. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-10).
3. Proposal:
   1. Each part of the reward is offered on its own: ¢, loot, treasure.
   2. A part is forgone whole: N¢ gives N counters to the ¢ present.
   3. A rolled reward is offered after the roll, with its result.
   4. Parts of other kinds can't be forgone; they are gained as usual.
   5. The soul is a separate choice: forgo it for its soul value in counters.
   6. A forgone soul card goes to discard.
   7. The player who would gain it chooses, when the reward or soul would be gained.
   8. Only monster rewards and souls; other ¢, loot or treasure gains can't be forgone.
   9. Engine (14.22): a soul is a dead card's soul; an item or event that becomes a soul is not offered.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-33 A forgone reward for a destroyed present

1. Question: may a player forgo a reward of a kind whose present is gone?
   1. Rule: R-KRAMPUS-07.
2. Sources: S-MAE says nothing; no ruling found (2026-11-10).
3. Proposal: no; the choice is not offered for that kind, and the reward is gained.
   1. The same after Happy Holidays!: no presents, no choice.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-34 A round with an extra or a skipped turn

1. Question: when does the challenge timer tick if a turn is added or skipped?
   1. Rules: R-COOP-08, R-CHAL-13.
2. Sources:
   1. S-OFF Round: the game's round runs from the starting player's turn to their next one.
   2. S-OFF: extra and skipped turns do not move a round's start or end (R-TURN-16).
   3. S-YUG (Reddit jjkz9be): the timer ticks after both characters have had a turn.
3. Proposal:
   1. The timer ticks once at the end of the last turn before the starting player's next regular turn.
   2. Extra turns taken in between come first; they add no tick.
   3. A skipped turn counts as taken.
   4. A tick to 0 loses at once, before the next turn starts.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **Official**: S-OFF's round rules.

### Q-35 The challenge timer and deaths

1. Question: does Q-04 (timer on a death) matter in a challenge?
2. Sources:
   1. S-OFF and S-MAE Challenge Rules: the timer does not tick on a death.
   2. S-YUG (Reddit jjkz9be): only at the end of the round, unless the challenge says so.
3. Proposal: no tick on any death (R-CHAL-13); Q-04 stays parked for plain co-op.
4. Status: **Resolved** (2026-11-10): the sources agree.
5. Basis: **Official**: S-OFF, S-MAE and Yuggy.

### Q-36 The regular Krampus in the monster deck

1. Question: does Krampus (Four Souls+) stay in the monster deck in this challenge?
   1. S-MAE lets the regular card stand in for the boss, which takes it out.
2. Sources:
   1. S-YUG (Reddit jt1j1gn, jt1ifgy): no strict rule.
   2. A stand-in is removed; with printed boss cards the normal one stays.
3. Proposal: it stays; the game has the real Pilfering Krampus card.
   1. Its "must attack this" can meet Normal's forced attack: the attacker picks (Q-31).
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **Official**: Yuggy, said of every challenge.

### Q-37 A final boss leaves when "defeated in an attack" or "killed"

1. Question: may a final boss leave its slot after a death outside an attack?
   1. Rule: R-CHAL-04.
2. Sources:
   1. S-MAE Challenge Rules: only if "defeated in an attack".
   2. S-OFF Four Souls Challenges: only if "killed".
   3. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-10).
3. Proposal: "killed", as S-OFF (first in the trust order; kept up to date online).
   1. Non-combat damage can kill it, within boss armor (R-CHAL-05).
   2. Krampus' goal is that it dies; R-KRAMPUS-11 still guards it.
   3. Effects that move, cover or reroll it do nothing.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **Official**: S-OFF over S-MAE.

### Q-38 The co-op room rule: after step 3 or step 4

1. Question: at which end-phase step does an unchanged room go to discard?
   1. Rule: R-COOP-11.
2. Sources:
   1. S-MAE Solitaire and Co-op Rules: "after step 4".
   2. S-OFF: "after step 3".
   3. Both name the step in brackets: the room step (S-OFF step 3; R-TURN-12).
3. Proposal: right after the room step (R-TURN-12, R-TURN-17), before the turn passes (R-TURN-13).
4. Status: **Resolved** (2026-11-10): both texts point to the room step.
5. Basis: **Official**: S-OFF; S-MAE's number does not match its own bracket.

### Q-39 The co-op room rule: "a whole round"

1. Question: when has a room "not changed for a whole round"?
   1. Rule: R-COOP-11.
2. Sources: S-OFF and S-MAE give no count; no ruling found (2026-11-10).
3. Proposal:
   1. Checked at every end phase, for each room slot.
   2. The room goes if its top card was already there when the active player's previous turn started.
   3. The active player's round, as R-TURN-15; extra turns do not count (R-TURN-16).
   4. On the first round nothing goes: no player had a previous turn.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-40 What a present is

1. Question: can cards see presents, and how do they flip?
   1. Rules: R-KRAMPUS-06, R-KRAMPUS-10.
2. Sources:
   1. S-MAE: presents lie "to one side of the play area", face down.
   2. S-MAE FAQ: after Happy Holidays! they are items, out of Krampus' reach.
   3. No ruling found on other cards and presents (2026-11-10).
3. Proposal:
   1. Presents are not in play: no ability can choose them or change their counters.
   2. Only R-KRAMPUS-07, R-KRAMPUS-08 and R-KRAMPUS-12 touch their counters.
   3. Their faces stay hidden from both players until the flip.
   4. The flip goes in order: ¢, loot, treasure, soul present.
   5. For each, the active player picks a player; that player gains it as an item, charged.
   6. Its counters go away; it enters play like any gained item.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-41 Hard and Ultra Hard: when minions are counted for extra rolls

1. Question: "rolls again for every 2 minions" (Hard), "for each minion" (Ultra Hard).
   1. Are minions counted once, or after each roll?
   2. Rule: R-KRAMPUS-12.
2. Sources: S-MAE only; no ruling found (2026-11-10).
3. Proposal:
   1. Counted once, when the ability resolves, before the first roll.
   2. Hard: 1 + floor(minions / 2) rolls; Ultra Hard: 1 + minions.
   3. The rolls come one at a time; each resolves fully first.
   4. Minions brought by these rolls add none this turn.
   5. Each roll is a non-attack roll of the active player; dice effects may change it.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-42 Open hands in co-op

1. Question: do co-op partners see each other's hands?
   1. Rule: R-COOP-07.
2. Sources: S-OFF and S-MAE: hands stay apart, but may be played face up.
3. Proposal: yes; each player sees the partner's hand. Spectators follow their usual view.
4. Status: **Owner** (2026-11-10): keep the proposal for now; the engine may use it.
5. Basis: **House**: the rules allow it; the choice is ours.

### Q-43 Trick or Treating: who flips, and when

1. Question: "As each turn starts, you may flip this."
   1. Who decides the flip?
   2. Before or after other start-of-turn triggers?
   3. Rule: R-TRICK-11.
2. Sources:
   1. S-MAE: the rules page and both sides of the co-op card.
   2. The competitive card has a vote instead; co-op has none.
   3. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-11).
3. Proposal:
   1. A start-of-turn trigger of the card (R-TURN-03), every turn, the first one too.
   2. It goes on the stack with the other start-of-turn triggers.
   3. The active player orders it among their own triggers, as usual.
   4. The active player decides when it resolves: flip, or keep the side.
   5. Before the loot step (R-TURN-04); the side then holds all turn.
   6. "Till end of turn" results of the old side end with the turn as usual.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.
6. Changed in 19.265 (owner, 2026-12-16): items 3.2 and 3.3 no longer hold.
   1. The flip is an "as" ability: at once, off the stack (S-DCR #55, R-ABIL-41).
   2. It is asked after recharging, before the start-of-turn triggers (S-DCR #52).

### Q-44 "You" on the Trick/Treat card

1. Question: who is "you" in "you may flip", "you kill", "you gain rewards", "damage you would take"?
   1. Rules: R-TRICK-05, R-TRICK-11 to R-TRICK-14.
2. Sources:
   1. S-MAE: the card names no player; the rules say "you" to the players.
   2. R-CARD-10: "you" on a monster card is the active player.
   3. R-CARD-36: a room naming no player means the active player.
   4. The Ghostly Trickery roll is made by "the active player".
   5. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-11).
3. Proposal:
   1. "You" is the active player, as on monsters and rooms.
   2. The card is not in play and nobody controls it.
   3. No other ability can choose it, flip it or copy it.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: follows R-CARD-10 and R-CARD-36; no ruling for challenge cards.

### Q-45 Fear counters: player or character; after a death

1. Question: are fear counters on the player or their character?
   1. Do they stay when the player dies?
   2. Rules: R-TRICK-07, R-TRICK-08.
2. Sources:
   1. S-MAE: "put a fear counter on them" (a player).
   2. S-OFF Counters: counters on a player stay when the character changes (R-MECH-13).
   3. S-OFF: counters go when an object leaves play; a player never does.
   4. The competitive boss puts a counter on a player who dies; it must stay.
3. Proposal:
   1. On the player; they stay on a death and on a character change.
   2. Only R-TRICK-10 and R-TRICK-14 remove them; never below 0.
   3. The view shows each player's fear counters.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **Official**: S-OFF counter rules.

### Q-46 Several Ghostly Trickery rolls

1. Question: Hard rolls 2 times, Ultra Hard 3 times; do equal results stack?
   1. Rule: R-TRICK-13.
2. Sources: S-MAE only; no ruling found (2026-11-11).
3. Proposal:
   1. The rolls come one at a time; each resolves fully first (as Q-41).
   2. Each roll is a non-attack roll of the active player; dice effects may change it.
   3. 1–2 twice: +2 damage on each instance the active player takes.
   4. 3–4 twice: two reveals; the monster gains both monsters' abilities.
   5. 5–6 twice: the rewards are still 1¢.
   6. Each attack against a monster rolls anew, extra attacks too.
   7. Hallows' Eve Bounty (Treat) rolls once on every difficulty: its text has no extra rolls.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-47 Ghostly Trickery 3–4: gaining a revealed monster's abilities

1. Question: which abilities does the attacked monster gain, mid-attack?
   1. "When this dies" ones too?
   2. Rule: R-TRICK-13.
2. Sources:
   1. S-MAE: "gains its abilities till end of turn".
   2. R-ABIL-38 and Yuggy on Glitch: gaining keeps the object's own abilities.
   3. Yuggy on Keeper's Sack: gaining abilities is not gaining the card.
   4. No ruling found on this card: S-YUG, S-RED, S-X, S-DIS (2026-11-11).
3. Proposal:
   1. It gains every ability in the revealed card's text box, triggered ones included.
   2. Stats, reward box and soul icon are not abilities; they stay.
   3. Gained "when this dies" abilities trigger if it dies this turn.
   4. Triggers whose moment has passed ("when an attack is declared on this") do not fire for this attack.
   5. A gained "can't be attacked" does not stop the attack already going on.
   6. Events revealed on the way do nothing; they are only revealed.
   7. An empty deck refills as usual (R-ZONE-05).
   8. With no non-event monster left in deck and discard, nothing is gained.
   9. Every revealed card goes to the bottom in random order (Q-22).
   10. The gain ends at the end of the turn, or when the monster leaves play.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: built on the Glitch rulings (R-ABIL-38).

### Q-48 Rewards set to 1¢ and rewards added in one turn

1. Question: in what order do "become 1¢" and "add to the rewards" apply?
   1. Rules: R-TRICK-13, R-TRICK-15.
2. Sources:
   1. S-MAE: both last till end of turn.
   2. The card flips only as a turn starts, so both sides never act in one turn.
   3. Other cards may still add rewards in a Trick turn.
   4. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-11).
3. Proposal:
   1. Changes apply in the order they were made.
   2. "Become 1¢" replaces the whole reward, with every earlier addition.
   3. Additions made after it add to the 1¢.
   4. The soul icon is not a reward; a boss still gives its soul.
   5. A monster without rewards gets the added reward as its only one.
   6. Several Hallows' Eve Bounty results on one monster all add up.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-49 The regular The Haunt in the monster deck

1. Question: does The Haunt (Base Game V2) stay in the monster deck?
   1. S-MAE lets the regular card stand in for the boss, which takes it out.
2. Sources:
   1. S-YUG (Reddit jt1j1gn, jt1ifgy): no strict rule, said of every challenge.
   2. A stand-in is removed; with printed boss cards the normal one stays.
3. Proposal: it stays; the game has the real Mischievous The Haunt card (as Q-36).
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **Official**: Yuggy, said of every challenge.

### Q-50 Fear counters per instance of damage

1. Question: "each time a player takes damage": one counter, or one per point?
   1. Rule: R-TRICK-07.
2. Sources: S-MAE only; no ruling found (2026-11-11).
3. Proposal:
   1. One fear counter per instance of damage, whatever its amount.
   2. Prevented damage (0 taken) adds none.
   3. Combat and non-combat damage both count.
   4. Ultra Hard: each instance puts one counter on each player.
   5. A trigger of the boss; it uses the stack like other damage triggers.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: "each time" read as per instance; no ruling found.

### Q-51 Who picks "a player" to lose a fear counter

1. Question: R-TRICK-10 and R-TRICK-14 remove "a fear counter from a player"; who picks?
2. Sources:
   1. S-MAE FAQ: "a player" includes you.
   2. The competitive boss: "the active player chooses a player".
   3. No co-op ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-11).
3. Proposal:
   1. The active player picks, when the ability resolves.
   2. Only a player with a fear counter can be picked.
   3. With no fear counters anywhere, nothing happens.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: after the competitive card's wording.

### Q-52 Fear evasion: which monsters, the cap, the moment

1. Question: which monsters get +1 evasion, and when is it read?
   1. Rule: R-TRICK-09.
2. Sources:
   1. S-MAE FAQ: a change after the attack roll resolves does not change hit or miss.
   2. R-CHAL-03: a final boss is a monster.
   3. R-ATK-18: evasion is between 1 and 6.
3. Proposal:
   1. Every monster in play: monster slots, the final boss, a revealed monster.
   2. +1 for every 2 fear counters on the active player (rounded down).
   3. Only the active player's counters count.
   4. Capped at 6.
   5. Read when each attack roll resolves.
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **Official**: S-MAE FAQ and the general rules.

### Q-53 "At the start of each attack against a monster"

1. Question: when do the Trick and Treat rolls happen, and for which attacks?
   1. Rules: R-TRICK-13, R-TRICK-15.
2. Sources:
   1. S-MAE only; no ruling found (2026-11-11).
   2. R-ATK-05: "an attack on a monster" applies once a deck attack reveals one.
   3. R-ATK-25: target triggers resolve before the first attack roll.
3. Proposal:
   1. It triggers once the attack has a monster target, before the first attack roll.
   2. A deck attack: once the revealed non-event monster is in its slot.
   3. A deck attack that reveals an event: no roll.
   4. The final boss counts; attacks on players or non-monster objects do not.
   5. It goes on the stack below the target's own triggers; those resolve first.
   6. The first attack roll waits until the stack is empty (R-ATK-25).
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-54 "Each time you kill a monster" and "each time you gain rewards"

1. Question: what counts for Nobody's Fool (Trick) and You Don't Scare Me (Treat)?
   1. Rules: R-TRICK-12, R-TRICK-14.
2. Sources:
   1. S-OFF: the active player gains the rewards whoever killed the monster.
   2. "You" is the active player (Q-44).
   3. No ruling found: S-YUG, S-RED, S-X, S-DIS (2026-11-11).
3. Proposal:
   1. Nobody's Fool: every monster death counts, in an attack or not, whoever dealt the damage.
   2. A death that is prevented or cancelled does not count.
   3. You Don't Scare Me: once per death whose rewards the active player gains.
   4. A reward with several parts (¢ and loot) still counts once.
   5. A monster with no rewards gives no removal.
   6. Rewards of other objects with a reward box count too (R-CARD-31).
4. Status: **Owner** (2026-11-11): keep the proposal for now; the engine may use it.
5. Basis: **House**: no ruling found.

### Q-55 Playing a card with no valid target

1. Question: may a loot card or ability be played with no valid target?
   1. E.g. Lil Battery when no item is spent.
   2. Rules: R-ABIL-04, R-ABIL-06, R-ABIL-40.
2. Sources:
   1. S-OFF quickstart: no word on it; the extended rulebook could not be read (2026-11-18).
   2. No ruling found in a web search (2026-11-18).
3. Proposal: no; the card can't be played, it stays in hand.
4. Status: **Owner** (2026-11-18): forbid it (19.223).
   1. Otherwise anything could be played anytime, to no effect.
   2. That would confuse newcomers.
5. Basis: **House**: no ruling found.
6. An attack to cancel counts as a target (owner, 2026-11-23, 19.237).
   1. E.g. Lord of the Pit with no attack going on: refused.
   2. In progress: from the declaration till the attack ends (R-ATK-02, R-ATK-14).
   3. "On a monster": once its target is a monster, a revealed one too (Q-24).
7. A copied ability needs a valid target too (owner, 2026-11-23, 19.238).
   1. ? Card offers only the ↷ abilities with one; with none it is refused.
   2. So it matches Placebo, whose copy is checked as it is used.
8. A copy keeps the limits its card states (owner, 2026-11-25, 19.243).
   1. E.g. Red Key, "can't be activated during an attack": no copy then.
   2. Refused by R-ABIL-08 when only such limits hold every copy back.
   3. "This" in a copied limit is the ? Card (R-MECH-11).

### Q-56 ? Card copies Friendly Ball's catch

1. Question: where does the monster go when ? Card copies Friendly Ball's first ↷?
   1. "Put a monster … under this": in a copy, "this" is the ? Card (R-MECH-11).
   2. The ? Card then goes to the loot discard.
   3. The monster stays outside the game, under nothing.
2. Sources: no ruling found (2026-11-25).
3. Options:
   1. (a) Refuse the copy: a loot card can't hold a monster.
   2. (b) Allow it: the monster leaves the game.
   3. (c) The monster goes under Friendly Ball itself.
4. Status: **Open** (owner, 2026-11-25).
   1. Investigate later, or ask other players how they play it.
   2. The engine now: (b), the monster is lost (19.242).

### Q-57 The order of "each player rolls"

1. Question: in what order do the rolls resolve when each player rolls?
   1. E.g. Overflow!, The Beast!: one roll each.
   2. It matters when a roll triggers something (Cursed Horf on a 2).
2. Sources (2026-11-25)
   1. R-MECH-27: "each player" acts in turn order from the active player.
   2. R-DICE-02: a roll goes on the stack; the stack resolves top first.
   3. R-MECH-28: "each player takes damage" goes on in reverse, to resolve in turn order.
   4. That is said for damage and death only, not for rolls.
   5. No ruling found in the rulebooks or a web search.
3. Options:
   1. (a) Rolls go on in turn order, so the last player's resolves first.
   2. (b) As R-MECH-28: they resolve in turn order, active player first.
4. Status: **Open** (owner, 2026-11-25): investigate, or ask other players.
   1. The engine now: (a); Cain's roll resolves before Isaac's (24.24).
   2. Files for these cards check the outcome, not `resolved_rolls`.
5. Owner on Pills! "Roll 3 times!" (2026-11-25, 24.25)
   1. Thrown 1, 3, 5; they resolve 5, 3, 1.
   2. Owner: right; all three are on the stack, so it resolves backward.
   3. "Each player rolls" itself stays open here.

### Q-58 Holy Chest: "the next 2 damage" over two hits

1. Question: does Holy Chest's 1-2 result stop two separate 1-damage hits?
2. Sources: S-DCR row 6 (Yuggy): yes; two hits of 1, or one hit of 2.
3. The engine now: one shield, used up by the first hit of any size.
   1. Guppy's Paw and V. The Hierophant say "instance": they are right.
4. Options: (a) follow Yuggy for "the next N damage"; (b) keep one hit.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test holy_chest/prevents-two-hits-of-1; Guppy's Paw and V. The Hierophant stay one instance.

### Q-59 Extra turns stack

1. Question: two extra turns in one turn: two turns, or one?
   1. E.g. two XIX. The Sun played on one turn.
2. Sources: S-DCR row 149 (Yuggy): extra turns stack, as skipped turns do.
3. The engine now: one flag; the second Sun adds nothing.
4. Options: (a) count extra turns; (b) keep one.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test xix_the_sun/two-suns-two-extra-turns.

### Q-60 "Becomes a soul" is not gaining a soul

1. Question: may a player under Curse of the Soulless keep an item that becomes a soul?
2. Sources:
   1. S-DCR row 26 (Yuggy): Lost Soul is gained as an item, then becomes a soul; the curse doesn't stop it.
   2. S-YUG row 58: becoming The Lost is not gaining a soul.
3. The engine now: such an item stays an item.
   1. Lost Soul, The Bone, Cursed Soul, Ultra Flesh Kid.
   2. Cards that say "Gain it" (Holy Chest, Pandora's Box) are gaining.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test curse_of_the_soulless/lost-soul-still-becomes-a-soul; The Bone, Cursed Soul, Ultra Flesh Kid, The Chest too; Haunted! skips them.

### Q-61 Placebo copies Pandora's Box

1. Question: Placebo copies Pandora's ↷ and rolls a 6: what becomes a soul?
2. Sources: S-DCR row 27 (Sevenut): the copy's "this" is Placebo, a soul worth 0.
3. The engine now: it takes a Pandora's Box from the treasure discard, if one is there.
   1. That box was never used by this player: a bug.
4. Options: (a) Placebo becomes a soul worth 0; (b) nothing happens.
5. Status: **Resolved** (owner, 2026-12-15): (a); the bug is 19.256.
6. Basis: **Official** (Sevenut).
7. Fixed in 19.256: tests placebo/copies-pandoras-box-6-placebo-becomes-the-soul, pandoras_box/on-6-this-box-becomes-the-soul, experimental_treatment/copied-by-modeling-clay-6-the-clay-becomes-the-soul.

### Q-62 "Must make an additional attack" comes at once

1. Question: may the player buy before an attack they "must make"?
2. Sources: S-DCR row 78 (Yuggy).
   1. "Must make an additional attack": at once; no purchase first.
   2. "… this turn": later in the turn is fine.
3. The engine now: both only block ending the turn.
   1. At once by the text: Conquest, Envy, Portal, Gaper, I Am Error, Gutted Fatty, Lust For Blood!.
4. Options: (a) follow Yuggy; (b) keep "this turn" for all.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test conquest/no-purchase-before-the-attack; Portal, Envy, Gutted Fatty, Gaper, I Am Error!, Lust For Blood! too.

### Q-63 Reward doublings stack

1. Question: two "rewards are doubled" effects: ×2 or ×4?
2. Sources: S-DCR rows 100 and 146 (Yuggy): doubled twice, ×4.
3. The engine now: once (A Lucky Penny! test, by analogy with Q-09).
   1. Two of Clubs stays as Q-09: Ed's own ruling.
4. Options: (a) follow Yuggy; (b) keep once.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test a_lucky_penny/two-double-rewards-twice.

### Q-64 Ambush!: earlier deck attacks count

1. Question: must Ambush! bring 2 more deck attacks, or 2 in total this turn?
2. Sources:
   1. S-RU row 2: earlier attacks count (Parked 2026-10-09).
   2. S-DCR row 114 (Yuggy): 2 in total; the attack that revealed it counts.
3. The engine now: 2 more.
4. Options: (a) follow Yuggy; (b) keep 2 more.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test ambush/must-attack-the-deck-once-more.

### Q-65 Devil Deal's errata

1. Question: does the Guppy search wait for the damage?
2. Sources: S-DCR rows 135 and 164 (Yuggy), on the errata text.
   1. "Take 2 damage. When you do, search …"
   2. The search waits for the damage; if all is prevented, no search.
   3. The Dead Cat can't prevent it.
3. The engine now: printed text; it searches at once.
4. Options: (a) use the errata; (b) keep the printed text.
5. Status: **Resolved** (owner, 2026-12-15): (a), use the errata.
6. Basis: **Official** (errata, Yuggy).
7. Fixed in 3.11: tests devil_deal/no-search-when-the-damage-is-prevented, devil_deal/search-after-the-damage-is-taken.

### Q-66 Glitch acts "as" the turn starts and ends

1. Question: may Glitch copy an item's start- or end-of-turn trigger and use it that turn?
2. Sources: S-DCR rows 52, 55, 67 (Yuggy).
   1. "As" is a replacement: no stack, before start-of-turn triggers.
   2. So a copied Goat Head works at the end of the turn: two Goat Heads.
3. The engine now: two triggers; a copied start or end trigger misses that turn.
4. Options: (a) follow Yuggy; (b) keep triggers.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy; a test confirms the engine first.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test glitch/a-gained-end-trigger-works-that-turn.
8. 19.265: Glitch's abilities are "as" abilities, off the stack (R-ABIL-41).
   1. They happen before the turn's triggers trigger.
   2. So the gained card's start or end trigger triggers with them.

### Q-67 Values fixed when an ability goes on the stack

1. Question: is "equal to the number of …" read when the ability goes on the stack, or when it resolves?
2. Sources:
   1. S-DCR row 65 (Yuggy): counters are counted when it goes on the stack.
   2. S-DCR row 155 (admins): the same for hand sizes; a copied Justice gives as much again.
3. The engine now: read on resolution (VIII. Justice and others).
4. Options: (a) read on the stack; (b) read on resolution.
5. Status: **Resolved** (owner, 2026-12-15): (a), for every value an ability reads, not only counters.
6. Basis: **Official** for counters (Yuggy); **Community** for other values (S-DCR row 155).
7. Fixed in 3.11: test viii_justice/a-copy-counts-as-it-went-on-the-stack; Jera, Two of Diamonds, Two of Spades, Ace of Diamonds, Divorce Papers, Consolation Prize, Curse of the Hollow, Rock Bottom too.

### Q-68 Dople passes combat damage on as combat damage

1. Question: is the damage Dople passes to the right-hand player combat damage?
2. Sources: S-DCR row 145 (Yuggy): yes, if it was; its dealer is the same.
3. The engine now: non-combat, dealt by nobody.
   1. Callus would stop it; "no combat damage on 1s" would not.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test interactions/dople-callus-passed-combat-damage; Evil Twin and Rage Creep too.

### Q-69 Divided damage: one instance per target

1. Question: Pestilence deals 2 to one target: one hit of 2, or two of 1?
2. Sources: S-DCR row 79 (Yuggy): one instance per target.
3. The engine now: two hits of 1.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test pestilence/two-to-one-target-is-one-instance.

### Q-70 Damage beyond HP counts as taken

1. Question: a player at 2 HP takes 6 damage: is that 6 damage taken?
2. Sources: S-DCR rows 72 and 148 (Yuggy): yes (Cambion Conception gets 6 counters).
3. The engine now: the amount is cut to 2 before triggers see it.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test dople/overdamage-is-passed-whole.

### Q-71 Guppy's Hairball and prevented damage

1. Question: does Guppy's Hairball trigger if the damage is prevented anyway?
2. Sources: S-DCR row 176 (Yuggy): a "would" trigger doesn't happen if the damage is prevented.
3. The engine now: it triggers when the damage goes on the stack.
   1. Its shield then stays for a later hit that turn.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test guppys_hairball/no-roll-when-already-prevented; every "would take damage" trigger (The Duke Of Flies, The Scourge, Hornfel).

### Q-72 Monstro's Tooth errata: non-eternal

1. Question: may the chosen player destroy an eternal item for Monstro's Tooth?
2. Sources: S-DCR row 115 (Yuggy): errata, "a non-eternal item".
   1. Shadow Of War got the same errata; the engine already follows it.
3. The engine now: eternal items are offered.
4. Options: (a) use the errata; (b) keep the printed text.
5. Status: **Resolved** (owner, 2026-12-15): (a), use the errata.
6. Basis: **Official** (errata, Yuggy).
7. Fixed in 3.11: test monstros_tooth/eternal-items-are-not-offered.

### Q-73 Lust For Blood! may choose yourself

1. Question: may the active player choose themselves for Lust For Blood!?
2. Sources: S-DCR row 111 (Yuggy): yes.
3. The engine now: other players only.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test lust_for_blood/may-choose-yourself.

### Q-74 Shadow gains the penalty ¢

1. Question: does Counterfeit Penny add 1¢ to the ¢ Shadow takes?
2. Sources: S-DCR row 97 (Yuggy): yes, Shadow gains them.
3. The engine now: a steal, so no.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test shadow/counterfeit-penny-adds-to-the-penalty-cent.

### Q-75 Finger! chooses as it goes on the stack

1. Question: when are Finger!'s two items chosen?
2. Sources:
   1. S-DCR row 170 (Yuggy): as it goes on the stack; the other player may respond.
   2. R-ABIL-05: targets after a trigger are chosen then.
3. The engine now: on resolution.
   1. Other triggers may ask on resolution too; check them in 3.11.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: Go test cards/b2/finger_test.go TestFingerChoosesAsItGoesOnTheStack; Ability.ChooseOnStack lets other triggers do the same.

### Q-76 Monster Manual comes before other forced attacks

1. Question: Monster Manual and Krampus both force an attack: who decides?
2. Sources:
   1. S-DCR rows 119 and 152 (Yuggy): Monster Manual wins.
   2. S-DCR row 110 (Sevenut): Mom's Eye Shadow can't pick against it.
   3. R-ATK-03: the attacker picks.
3. The engine now: the duty set last wins; Eye Shadow ignores it.
4. Options: (a) follow Yuggy, and update R-ATK-03; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy; R-ATK-03 changes in 3.11.
6. Basis: **Official** (Yuggy; Sevenut for Eye Shadow).
7. Fixed in 3.11: tests krampus/monster-manual-comes-first, moms_eye_shadow/no-pick-against-monster-manual; R-ATK-03 updated.

### Q-77 A copy loses Eden's Eternal

1. Question: Eden's eternal Modeling Clay copies an item: is the copy eternal?
2. Sources: S-DCR row 34 (Yuggy): no, it loses Eternal.
3. The engine now: it stays eternal.
4. Options: (a) follow Yuggy; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test interactions/eden-modeling-clay-copy-loses-eternal; Diplopia and Undefined copies too, while they last.

### Q-78 An event goes to discard at once

1. Question: when does an event card leave its slot?
2. Sources:
   1. S-DCR row 154 (Yuggy, 2024): as its abilities go on the stack.
   2. So it can't be covered; Boss Rush! can't cover itself.
   3. Older rows 83 and 113 said it could be covered first.
   4. R-CARD-15: after its abilities resolve.
3. The engine now: as R-CARD-15.
4. Options: (a) follow Yuggy, and update R-CARD-15; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy; R-CARD-15 changes in 3.11.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: tests golden_troll_bomb/2-damage-then-4-cards-down-the-deck, mothers_shadow/the-players-with-the-most-items-die; R-CARD-15, R-CARD-16, R-CHAL-12 updated.

### Q-79 Emergency Contact on Ambush! and The Harbingers

1. Question: where does the monster go?
2. Sources: S-DCR row 174 (Yuggy).
   1. The Harbingers goes to the bottom of the monster deck.
   2. An Ambush! monster becomes loot again: the loot discard.
3. The engine now: The Harbingers as Yuggy; Ambush! to the bottom of the loot deck.
   1. R-CARD-40 says The Harbingers is never in the monster deck.
4. Options: (a) follow Yuggy, and update R-CARD-40; (b) keep it.
5. Status: **Resolved** (owner, 2026-12-15): (a), follow Yuggy; R-CARD-40 changes in 3.11.
6. Basis: **Official** (Yuggy).
7. Fixed in 3.11: test emergency_contact/the-harbingers-goes-to-the-monster-deck; R-CARD-40 updated; no Ambush! monster exists in our sets, so that part has no test.

### Q-80 A death ward used with the death already on the stack

1. Question: Holy Mantle or Holy Card used in response to a death on the stack: is it prevented?
   1. Card: "The next time that player would die this turn, prevent it."
2. Sources:
   1. R-DEATH-02: a death is prevented if it is "by the time it resolves".
   2. Damage shields ("the next time you would take damage") act when the damage resolves.
   3. Our "would die" triggers (1-Up) fire as the death goes on the stack.
   4. No ruling found (2026-12-22).
3. The engine now: the ward is checked only as a death goes on the stack.
   1. Used in response, it saves nothing; it waits for a second death this turn.
   2. Probe: `.cache/ts-compare/probe31.7/bossrush/mantle_test.go`.
4. TS-Four-Souls (step 31): the ward stops a death already on the stack.
5. Options: (a) as damage shields: it stops the pending death; (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-OFF Death: a death is stopped if it is prevented "by the time it resolves".
   2. S-OFF Prevent: "prevent death" removes that death from the stack.
   3. S-YUG (Reddit, 2021-07-05, "lost + kill monster + bomb + the holy mantle").
   4. There the Lost dies, then uses Holy Mantle to save themselves.
   5. That was the V1 text; V2 keeps the same "would die … prevent".
8. Status: **Resolved** (2026-12-22, from sources): (a), it stops the pending death.
9. Basis: **Official** (S-OFF; Yuggy).
10. Engine: must change; bug 19.297.
11. Fixed in 19.297: `WardDeath` stops a death already on the stack; R-DEATH-20.

### Q-81 Boss Rush! with fewer than 2 bosses left

1. Question: when does the reveal stop if deck and discard hold under 2 bosses?
2. Sources:
   1. Card: "Reveal cards … till you reveal 2 boss cards."
   2. R-ZONE-05: an empty deck refills at once (19.290).
   3. Q-47 (House): Ghostly Trickery refills as usual.
3. The engine now: option (a), main session default (19.290).
   1. The deck refills once; it stops when the deck runs out again.
4. TS-Four-Souls: it stops after deck and discard together are revealed.
5. Options: (a) stop once every card was revealed once; (b) stop at the first refill.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-OFF only says an empty deck refills from its discard (R-ZONE-05).
   2. No ruling on a "reveal till" that runs through both.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.
9. Owner (2026-12-22): kept for later; the engine keeps option (a).

### Q-82 Two "additional attack on X" duties in one turn

1. Question: Friendly Ball then Lust for Blood!: are both attacks owed?
2. Sources:
   1. Each card: "must make an additional attack on it".
   2. R-ATK-03: the attacker picks when duties clash.
3. The engine now: a new duty replaces the old (`ForceAttackOn`).
   1. The first duty's extra attack stays, as a free one.
   2. Cards: Friendly Ball, Lust for Blood! (`r`), Boss Rush! (`fsp2`).
4. TS-Four-Souls: both are owed, in any order.
5. Options: (a) both owed, attacker picks the order; (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-OFF Attacking: several forcing effects may be active at once.
   2. Then the attacker picks which forced target to attack.
   3. So a new duty does not replace an old one; each stays while it applies.
   4. S-DCR row 119 (Yuggy, 2023-11): with several forced targets, the active player picks.
8. Status: **Resolved** (2026-12-22, from sources): (a), both owed; the attacker picks the order.
9. Basis: **Official** (S-OFF; Yuggy).
10. Engine: must change; bug 19.298.
11. Fixed in 19.298: every duty kind keeps a list (Krampus, Monster Manual, "an additional attack on").
    1. Tests: interactions/friendly-ball-lust-for-blood-both-attacks-owed, interactions/krampus-the-harbingers-both-owed.
    2. Test: boss_rush/a-later-duty-stays-owed; R-ATK-03 updated.

### Q-83 Magic Marker on numbers above 6 and repeated numbers

1. Question: may a 10 become 9? Does a number printed twice change once?
2. Sources:
   1. Card: "Change a number … by 1 … can't go below 1 or above 6."
   2. R-ABIL-39 (engine limit, Q-14).
3. The engine now: a 10 is no option, 7 may go to 6 (19.285); a repeated number changes everywhere.
4. TS-Four-Souls: a number whose result leaves 1–6 is not offered; 7 may go to 6.
   1. Only the chosen place changes.
5. Options:
   1. (a) Only numbers 2–5, and 1 up, 6 down; one place.
   2. (b) Any number may move by 1 toward 1–6; one place.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. A 10 or 7: the card text answers it: the result can't be above 6.
   2. So 10 can't move; 7 may go to 6; the clamp is bug 19.285.
   3. A number printed twice: no ruling found.
8. Status: **Parked** (2026-12-22): the repeated number; kept for the future.
9. Owner (2026-12-22): kept for later; a repeated number still changes everywhere.

### Q-84 Heavy Is The Head: recharge none

1. Question: may the player recharge no item?
2. Sources: card "may only recharge one item"; no ruling.
3. The engine now: the question offers only items, no "none".
   1. The character still recharges.
4. TS-Four-Souls: "none" is offered.
5. Options: (a) offer "none"; (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. No source names Heavy Is The Head.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-85 A window before each dice throw

1. Question: does "Before a dice is rolled" need a window just before each throw?
   1. E.g. between two attack rolls, or before a loot's roll.
2. Sources:
   1. Crystal Ball (`b2`), Red Candle (`fsp2`): "Before a dice is rolled, choose a number."
   2. R-DICE-02: a roll is rolled first, then put on the stack.
3. The engine now: no such window; the cards are used at any priority (19.291).
4. TS-Four-Souls: while such a card is in play, each roll waits on the stack first.
5. Options: (a) a window only while such a card is ready; (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-OFF Dice Rolls, step 1: a roll is rolled first, then put on the stack.
   2. S-YUG (Reddit, 2024-01-30, Ultra Greed thread): attack rolls go on the stack as rolled.
   3. The next attack roll comes only after the last one resolved.
   4. So no roll waits for a window before its throw.
   5. "Before a dice is rolled" is any earlier priority.
8. Status: **Resolved** (2026-12-22, from sources): (b), no extra window.
9. Basis: **Official** (S-OFF; Yuggy).
10. Engine: no change; 19.291 still stands.

### Q-86 Ehwaz and Flush! on a covered monster slot

1. Question: the top monster covers another; it is replaced: what is left?
2. Sources:
   1. Ehwaz: "Put each monster not being attacked into discard and replace each with the top card".
   2. R-ZONE-11: a covered card enters play again when uncovered.
3. The engine now: the covered card comes up; no new card is drawn there.
4. TS-Four-Souls: a new card goes on top; the covered card stays covered.
5. Options: (a) draw on top ("replace"); (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-OFF Covered in a Slot: the card below enters play when the one above leaves.
   2. Nothing on "replace" at that moment.
   3. S-DIS (2026-01-08) asked about Ehwaz and covered cards; no judge answered.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-87 The Revenant: a helper's killing roll

1. Question: who gains its reward when a helper (Gus) kills it?
2. Sources:
   1. Card: "the player attacking this gains its reward".
   2. R-ATK-21: helpers join the active player's attack.
3. The engine now: the active player.
4. TS-Four-Souls: the player whose roll killed it.
5. Options: (a) the active player; (b) the helper.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-OFF Attacking: players told to roll by an ability "aren't the attacking player".
   2. So "the player attacking this" is the active player, never a helper.
8. Status: **Resolved** (2026-12-22, from sources): (a), the active player.
9. Basis: **Official** (S-OFF).
10. Engine: no change.

### Q-88 Ultra Greed!: who gains the soul

1. Question: another player's attack roll kills it: who gains the soul?
2. Sources:
   1. Card: "The player who kills this gains its rewards."
   2. R-DEATH-08: a soul goes to the active player.
3. The engine now: the killer gains the ¢ and the soul.
4. TS-Four-Souls: the killer gains the ¢; the active player the soul.
5. Options: (a) the soul is a reward: the killer; (b) the active player.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-OFF Monster Death: rewards (step 3) and the soul (step 5) are separate.
   2. S-OFF card anatomy lists Souls apart from Rewards.
   3. S-DCR row 177 (Yuggy, 2026-04): "rewards, but not souls".
   4. S-RED "Who gets the soul" (2026-07-29), on this card.
   5. There: the killer gets the 40¢; the active player the soul.
8. Status: **Resolved** (2026-12-22, from sources): (b), the active player.
9. Basis: **Official** (S-OFF); Community agrees.
10. Engine: must change; bug 19.299.
11. Fixed in 19.299: situation ultra_greed/the-player-who-kills-it-gains-its-rewards.

### Q-89 A monster whose death is on the stack as a target

1. Question: may a monster at 0 HP be chosen as a target?
2. Sources: R-DEATH-01, R-DEATH-02: it is in play until its death resolves.
3. The engine now: yes.
4. TS-Four-Souls: no.
5. Options: (a) keep it; (b) not offered.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-DCR row 85 (Yuggy): Gello can't pick a monster at 0 HP.
   2. Its reason is Gello's own "being attacked": the attack ended.
   3. No ruling on other targets.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-90 Golden Trinket and a gold item's set-up text

1. Question: does the trinket gain The Dead Cat's "starts with 9 counters"?
   1. And: "other items with gold counters": any player's, or only yours?
   2. And: a copied "Destroy this. If you do" destroys the trinket?
2. Sources:
   1. Card: "This has the abilities of other items with gold counters on them."
   2. R-ABIL-38: a gained "Destroy this" does nothing on an eternal object.
   3. Q-27, Q-28 (House, open).
3. The engine now: no counters; only your items; the copied destroy is untested.
4. TS-Four-Souls: 9 counters on the trinket; only yours; it is destroyed.
5. Options: decide each part; see Q-27, Q-28.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-DCR rows 58, 74, 142 cover other Golden Trinket parts.
   2. Fresh counters on a copy (R-07 #3, Yuggy on Diplopia) are about copies.
   3. Gained abilities are not a copy; no ruling for them.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-91 1-Up after another card prevented the death

1. Question: Guppy's Collar prevents the death first: is 1-Up still destroyed?
2. Sources: card "When you would die on your turn, destroy this. If you do, prevent death".
3. The engine now: 1-Up destroys itself; its prevention finds nothing (code read).
4. TS-Four-Souls: a "would die" trigger fizzles once the death is gone.
5. Options: (a) it fizzles (as R-DICE-07 for rolls); (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. No ruling on a "would die" trigger once the death is gone.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-92 A roll that ends the turn and the roll's other triggers

1. Question: Cursed Eye's 1 or Steven's 6 ends the turn: do other triggers of that roll resolve?
2. Sources:
   1. Cards: "end your turn. Cancel everything that hasn't resolved."
   2. R-MECH-52; R-ABIL-15 (order of same-time triggers).
3. The engine now: triggers ordered above it resolve first; the rest are cancelled.
4. TS-Four-Souls: every later trigger of that roll is skipped.
5. Options: (a) keep the chosen order; (b) skip them all.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-OFF Triggered Abilities: same-time triggers go on in an order the players choose.
   2. S-OFF The Stack: the stack resolves top first.
   3. So triggers above the end-turn trigger resolve; those below are cancelled.
   4. S-YUG (Reddit, 2023-04-03, Steven): a bomb above the trigger resolves first.
8. Status: **Resolved** (2026-12-22, from sources): (a), keep the chosen order.
9. Basis: **Official** (S-OFF; Yuggy).
10. Engine: no change.

### Q-93 An attack where neither side can take damage

1. Question: e.g. Hopper (no damage on 6) against a player who can't roll below 6.
2. Sources:
   1. R-ATK-14: the attack goes on until one side is at 0 HP.
   2. Q-13: loops the rules allow are fine (designer).
3. The engine now: the attack never ends; untested.
4. TS-Four-Souls: a "truce" ends the attack (their check misses cases).
5. Options: (a) house truce: the attack ends; (b) keep it.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-OFF Attacking: an attack goes on until a death or 0 HP.
   2. No ruling on an attack that can't end.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-94 Equality: "the player"

1. Question: does Equality act on any player's gain or only the active player's?
2. Sources: card "If the player would gain any amount of ¢, instead each player gains that much ¢."
3. The engine now: any player's gain.
4. TS-Four-Souls: not checked.
5. Options: (a) any player; (b) the active player (a room's "you").
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. No source names Equality's "the player".
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-95 The Dead Cat with fewer counters than the damage

1. Question: 6 counters, 7 damage: what is prevented?
2. Sources: card "remove that many counters and prevent that much damage"; no ruling.
3. The engine now: 6 prevented, 1 taken.
4. TS-Four-Souls: the same.
5. Options: (a) keep it; (b) it can't remove 7, so nothing is prevented.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. Yuggy's Dead Cat rulings cover copies and prevention, not too few counters.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-96 Rib of Greed and a discard cost

1. Question: may Smelter's "Discard a loot card:" cost be paid under Rib of Greed?
2. Sources:
   1. Rib of Greed: "Abilities and the death penalty can't make you discard loot cards".
   2. Q-17 covers steals only; our code: costs are paid by choice.
3. The engine now: the cost is paid.
4. TS-Four-Souls: the same.
5. Options: (a) keep it; (b) the cost can't be paid.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-OFF Costs: text before a colon is a cost.
   2. No ruling on Rib of Greed and a cost.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-97 Compost with an empty loot discard

1. Question: "loot from the top of the loot discard instead" with no discard?
2. Sources: card text; no ruling.
3. The engine now: not checked.
4. TS-Four-Souls: the loot comes from the deck.
5. Options: (a) from the deck; (b) no loot.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-YUG (Reddit, 2022-03-28): Compost waits for the next loot, even turns later.
   2. No ruling for an empty loot discard.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-98 Red Key after an attack is declared

1. Question: is an attack declared but with no target yet "during an attack"?
2. Sources: card "This can't be activated during an attack"; R-ATK-01, R-ATK-02.
3. The engine now: refused (`red_key/not-during-an-attack`).
4. TS-Four-Souls: allowed then.
5. Options: (a) keep it; (b) allow it before the target.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Research (2026-12-22): the sources answer it.
   1. S-YUG (Reddit, 2023-03-27, "rearranging the top of the decks after someone declares").
   2. A response to an attack declaration may rearrange the decks.
   3. It "will therefore take place before the attack begins".
   4. So the window before the target is not "during an attack".
8. Status: **Resolved** (2026-12-22, from sources): (b), allow it before the target.
9. Basis: **Official** (Yuggy).
10. Engine: must change; bug 19.300.
11. Fixed in 19.300: `Game.DuringAttack` starts at the target; R-ATK-04 updated.
    1. Tests: red_key/after-the-declaration-before-the-target, red_key/not-during-an-attack.
    2. The ? Card copies of Red Key: interactions/questionmark-card-red-key-*.

### Q-99 A draw with deck and discard both empty

1. Question: what happens when a card must be drawn and none is left?
2. Sources: R-ZONE-05 only covers a discard to shuffle; no rule.
3. The engine now: the draw stops (a loot draws fewer).
4. TS-Four-Souls: the game ends.
5. Options: (a) keep it; (b) a house end of game.
6. Status: **Owner** (2026-12-22, step 31.7).
7. Searched (2026-12-22): S-OFF, S-RU, S-YUG, S-X, S-DCR, S-RED, S-DIS caches.
   1. S-OFF Game Zones, Decks: an empty deck takes its shuffled discard.
   2. Nothing for both empty.
8. Status: **Parked** (2026-12-22): no source answers it; kept for the future.

### Q-100 Daddy Haunt's increase in the damage order

1. Question: is "damage you would take is increased" a step the player orders?
2. Sources:
   1. Daddy Haunt (`StatDamageTaken`): damage you take is increased by 1.
   2. R-ABIL-33: the affected player orders replacement effects (19.286).
3. The engine now: not in the order (19.286).
   1. It applies after a shield that went first, before Dry Baby and other cuts.
4. Options: (a) keep it; (b) make it one more step the player orders.
5. Status: **Parked** (2026-12-22, from 19.286): no source searched yet.
6. Owner (2026-12-22): kept for later.

### Q-101 Magic Marker on a challenge rule card

1. Question: is a challenge's rule card "a card in play"?
   1. E.g. How the Krampus Stole Christmas, Trick/Treat.
2. Sources: Magic Marker's text; no ruling found yet.
3. The engine now: not a target (`markable` in `cards/r/magic_marker.go`).
   1. Its numbers read through markers already (32.8).
4. Options: (a) not a target; (b) a target.
5. Status: **Parked** (2026-12-22, step 32): no source searched yet.
6. Owner (2026-12-22): (a) for now; kept for later.

### Q-102 Magic Marker on a bonus soul

1. Question: may Magic Marker change a number on an active bonus soul?
   1. E.g. Soul of Guppy's "2".
2. Sources: Magic Marker's text; no ruling found yet.
3. The engine now: not a target; a bonus soul has no object to read through.
4. Options: (a) not a target; (b) a target.
5. Status: **Parked** (2026-12-22, step 32): no source searched yet.
6. Owner (2026-12-22): (a) for now; kept for later.

### Q-103 Magic Marker on Magic Marker's own numbers

1. Question: may a Magic Marker change "by 1", "1" or "6" of one being played?
2. Sources: Magic Marker's text; no ruling found yet.
   1. TS-Four-Souls keeps them fixed.
3. The engine now: fixed in `MarkDeltas`; lasting exceptions in `r.txt`.
4. Options: (a) fixed; (b) read through markers.
5. Status: **Parked** (2026-12-22, step 32): no source searched yet.
6. Owner (2026-12-22): (a) for now; kept for later.

### Q-104 "You deal combat damage" on a helper's roll

1. Question: does a helper's combat damage fire the helper's "each time you deal combat damage"?
2. Sources: card texts (Abel, Soy Milk, Mom's Knife, The Wiz, Brimstone); R-ATK-21.
   1. No ruling found; S-OFF says a helper is not "the attacking player" (Q-87), a different phrase.
3. The engine now: the player who dealt it (19.308, step 34.16).
4. Status: **Resolved** (owner, 2026-12-23): the dealer; "to a monster" means only a monster.
5. Basis: **House**.

### Q-105 How many ¢ offers a player may make

1. Question: may a player keep offering ¢ after the others decline?
2. Sources: R-BARTER-05 to R-BARTER-11; no ruling (giving is a house feature, Q-05).
3. The engine now: after 3 declined offers in a turn, no more that turn (R-BARTER-12).
4. Status: **Resolved** (owner, 2026-12-23), against stalling the table (EV-04).
5. Basis: **House**.

## Old rulings re-checked (R-07)

| # | Ruling (Ed's Notes, 2018–2019) | Check against current rules and V2 text | Status |
|---|---|---|---|
| 1 | Monster Manual can force a second attack | V2 text: "must attack that monster this turn if able"; it grants no extra attack | Superseded |
| 2 | You cannot kill dead players | A player dies at most once per turn (R-DEATH-17) | Holds |
| 3 | Copying an item is like getting it new | Copies take abilities but not counters or state (R-MECH-08) | Holds |
| 4 | You can damage dead players | 0-HP objects take damage that is not marked (R-MECH-16); only untargeted damage, see Q-07 (R-ABIL-35) | Narrowed |
| 5 | Eden can have Glass Cannon as Eternal | Eden's V2 text gives the chosen item eternal; eternal is not destroyed | Holds |
| 6 | Steamy Sale only affects shop items | V2 text says "shop items" | Holds (now in text); **fixed** (Q-58) |
| 7 | Items recharge before the loot draw; the draw can be answered | R-TURN-02 to R-TURN-04 | Holds |
| 8 | "Prevent damage" lasts until end of turn | Prevent is a replacement effect; duration comes from the card text (R-ABIL-27) | Superseded |
| 9 | Cards can be added to the stack while it resolves | Priority passes after each item (R-STACK-04); no interrupting one item (R-STACK-05) | Holds |
| 10 | Death cancels combat | R-DEATH-12, R-ATK-15 | Holds |
| 11 | Bombs are not combat | Combat damage comes only from attack rolls (R-ATK-12) | Holds |

Tests: `cards/b2/interactions_test.go` covers rows 1–6, 10 and 11; rows 7–9 are engine tests.

## Card rulings from the Russian FAQ (S-RU)

Candidates for situation tests; check each against the English rules.

| # | Card | Ruling (summary) | Status |
|---|---|---|---|
| 1 | Two of Clubs | Activating it twice still only doubles; a replacement applies once per event (R-ABIL-32) | Holds (Q-09, R-ABIL-36); tests |
| 2 | Ambush! | Attacks on the monster deck made earlier this turn count toward its 2; the rest are additional attacks | **Fixed** in 3.11 (Q-64, S-DCR #114); test |
| 3 | Multi-dice "choose one result" | Only the chosen result affects the game | Consistent; test later (later sets) |
| 4 | Mulliboom, The Lamb | ATK is printed with "!" (4!, 6!); card_db has no meaning for it; the engine uses the number | **Resolved**: "!" is only design (owner, 2026-10-09) |
| 5 | Devil Deal | card_db lists five options; the engine reads three: discard / loot 2, take 1 / take 2, search a Guppy | **Resolved**: three choices (owner, 2026-10-09) |

Tests: FAQ row 1 is in `cards/b2/interactions_test.go`, with Yuggy's "above 6 counts as 6" ruling.

## Card rulings from Yuggy (S-YUG)

Searched 2026-10-12 (8.7): his r/FourSouls comments and tweets that name a Base Game card, 294 questions. Rulings on V1 wording that V2 changed (Placebo, Butter Bean, Evil Twin, Eve, Judas) are left out. Tests: situation files in `cards/b2/testdata/situations/` (24.18).

Requiem searched 2026-10-19 (14.2): 96 of his posts and tweets name a Requiem card; rows 36 on. Tests come with the cards in 14.3.

| # | Cards | Ruling (our words) | Status |
|---|---|---|---|
| 1 | Chaos Card, XIII. Death | Death clears only unresolved attack rolls; an item ability still resolves after its controller dies | Holds; test |
| 2 | Chaos Card, Butter Bean | Cancelling "Destroy this. If you do" leaves the item tapped, not destroyed | Holds; test |
| 3 | Chaos Card, Glass Cannon | Destroyed in response, "Destroy this. If you do" fizzles; a destroyed item's other abilities still resolve | Holds; test |
| 4 | Mom's Shovel | Usable with no soul to steal; it is destroyed anyway | Holds; test |
| 5 | Eden, Chaos Card | An eternal "Destroy this. If you do" item does nothing | Holds; test |
| 6 | Guppy's Paw, Fanny Pack | Paying HP is not damage; HP you don't have can't be paid | Holds; tests |
| 7 | The Dead Cat, Fanny Pack | Prevented damage is not taken: "when you take damage" doesn't trigger | Holds; test |
| 8 | Yum Heart | V2 prevents one whole instance of damage | Holds; test |
| 9 | Curved Horn, The D6 | A reroll is the same roll: the first attack roll keeps its +1 | Holds; test |
| 10 | Sacred Heart, Book of Belial | A roll changed down to 1 triggers "would roll a 1" | Holds; test |
| 11 | Sacred Heart, Dad's Lost Coin | Same-time triggers stack in turn order; a "would roll" trigger fizzles if the roll changed (R-DICE-07) | **Fixed** in the engine; test |
| 12 | Sacred Heart, Godhead | A roll changed to 1 triggers Sacred Heart again | Holds; test |
| 13 | Glass Cannon, The D20 | A target gone by resolution: Glass Cannon fizzles, stays tapped, no roll | Holds; test |
| 14 | Sloth, Bomb | The damage belongs to whoever played the loot: that player killed Sloth | Holds; test |
| 15 | Decoy, The Chest, Glass Cannon | A target swapped away is still the target; the soul goes to its new controller (R-ABIL-34) | **Fixed** in the engine; test |
| 16 | Modeling Clay | A copy of an active item stays tapped until recharged | Holds; test |
| 17 | Placebo, The D20 | Shop items count as in play for targeting (R-CARD-34) | **Fixed** in the engine; tests |
| 18 | Soul of Gluttony | A bonus soul is gained once per game, even if destroyed | Holds; test |
| 19 | Any "choose a player" | Dead players can't be chosen while a living one can (R-ABIL-35) | **Fixed** in the engine: Q-07; tests |
| 20 | 3+ player cards | Satan and others are out of 2-player games (R-CARD-32) | **Fixed** in the engine: Q-08; test |
| 21 | Steven, Bomb | Steven dies to a bomb before his "roll of 6" trigger: the roll is gone, no trigger | Gold Box; test |
| 22 | Holy Mantle, Bomb | Death ends combat: unresolved attack rolls are cancelled; a bomb on the stack still resolves | Gold Box; test |
| 23 | Plan C, Eden | An eternal "Destroy this. If you do" item does nothing (as row 5) | Gold Box; test |
| 24 | Euthanasia, 20/20 | "Same result twice in a row" uses final results | Four Souls+; test |
| 25 | Mom's Heart, It Lives! | It triggers "when a player gains this soul" | Four Souls+; test |
| 26 | Mom's Eye Shadow | Only attacks declared on a monster; attacks on the monster deck go through | Four Souls+; test; **fixed** (Q-60) |
| 27 | Mutant Spider | The dice are rolled at once; only the chosen one is a roll | Four Souls+ (R-DICE-11); test |
| 28 | Telepathy for Dummies | Roll at the start of the turn; the next roll may become that result | Four Souls+; test |
| 29 | Distant Admiration | The given loot is played for free: no loot play is used | Four Souls+; test |
| 30 | 1-Up, Eden | An eternal 1-Up can't be destroyed, so it does nothing | Four Souls+; test |
| 31 | Krampus, a forced deck attack | The active player picks which forced attack to make (R-ATK-03) | Four Souls+; test |
| 32 | Cursed Eye, Bomb | A bomb in response to the attack roll ends combat before Cursed Eye triggers | Four Souls+; test |
| 33 | Headless Horseman | Prevent death is not healing: it stays at 0 HP, then its heal of 2 gives 2 HP (owner, 2026-11-01); the attack goes on | Four Souls+; test |
| 34 | Hourglass and circled numbers | A circled number triggers on any roll that resolves as it | Four Souls+ (R-DICE-06); **fixed** (Q-77) |
| 35 | Abaddon | Printed +3 ATK; the site text lacks the number (fixed by an override) | Four Souls+ |
| 36 | Experimental Treatment, Pandora's Box | An item that becomes a soul keeps its abilities | Requiem (R-CARD-38) |
| 37 | Experimental Treatment, Butter Bean | "Destroy this:" is a cost: a cancelled use still destroys it | Requiem |
| 38 | Punching Bag | Killed means destroyed; the active player gets its rewards | Requiem (R-MECH-05) |
| 39 | Rag Mega | "Up to 3" may be none | Requiem (R-ABIL-37) |
| 40 | Rag Mega, Bomb | A loot already on the stack is not discarded by it | Requiem |
| 41 | The Harbingers | One attack each turn must go there; an attack already used means no attack on it | Requiem (R-ATK-22) |
| 42 | Blind Rage, Krampus | The attacker picks which forced attack to make | Requiem (R-ATK-22) |
| 43 | Soul of Wrath | A dying active player gains it before the turn ends | Requiem |
| 44 | Cursed Mulligan | It triggers on its own death; slots have no maximum | Requiem (R-ATK-23) |
| 45 | Jar of Flies | Shop items' triggers don't work in the shop | Requiem (R-CARD-05) |
| 46 | Holy Brain, Lodestone | The -1 DC comes after the roll resolved; it does not save that roll | Requiem |
| 47 | Dice Room | The room step is once per turn, after end-of-turn triggers | Requiem (R-TURN-17, R-TURN-18) |
| 48 | Dice Room | Additional attacks gained in the end phase are lost | Requiem (R-TURN-19) |
| 49 | Devil Beggar | Only the active player uses a room's activated abilities | Requiem (R-CARD-36) |
| 50 | Battle Royale!!!!!, Curse of the Suspicious | The newest attack-a-player ability sets the evasion | Requiem (R-MECH-06) |
| 51 | Eternal D6, Nightmare Tick | A replacement on a roll applies after "would roll" triggers | Requiem (R-DICE-12) |
| 52 | Glitch, Magic Skin | Gained abilities keep Glitch eternal; it can still be given away | Requiem (R-ABIL-38); **fixed** (Q-66) |
| 53 | Glitch, Mama Mega | A gained "Destroy this. If you do" does nothing | Requiem (R-ABIL-38) |
| 54 | Glitch, Keeper's Sack | Gaining abilities is not gaining the item: no 14¢ | Requiem |
| 55 | Keeper's Sack, Keeper's Penny | Giving is not gaining: no ¢ when passed on | Requiem (R-MECH-35) |
| 56 | Glitch, Sumptorium | Counters stay on the object when the copied ability ends | Requiem (R-MECH-12) |
| 57 | Damocles | A bought shop item is not a treasure; the deck top is | Requiem (R-CARD-37) |
| 58 | The Clicker, Curse of the Soulless | Becoming The Lost is not gaining a soul | Requiem |
| 59 | Soul of Envy, Curse of the Soulless | The cursed player can't gain it; it is then never gained | Requiem |
| 60 | Ultra Greed, Sisters Vis | Extra attack rolls come one at a time; a helper's death doesn't end the attack | Requiem (R-ATK-21) |
| 61 | Sibling Rivalry | It may answer the attack declaration; the target is chosen after | Requiem |
| 62 | Magic Skin | A destroyed item's ability on the stack still resolves | Requiem (R-ABIL-03) |
| 63 | Magic Skin | Its start-of-turn trigger is on the stack before priority; giving it away then doesn't change the target | Requiem (R-ABIL-34) |
| 64 | Anima Sola | It must be recharged before it flips again | Requiem |
| 65 | The Mirror | A player at 1 HP pays 0 HP and still gets the bonus | Requiem; **fixed** (Q-67) |
| 66 | MOTHER! | Evasion never goes above 6 | Requiem (R-ATK-18) |
| 67 | The Fettered (Dead Weight), Resurrected Rag Man | Replacement effects are not triggers; Dead Weight can't cancel them | Requiem; **fixed** (Q-66) |
| 68 | Friendly Ball | It may hold an Indomitable monster | Requiem |
| 69 | Halo of Flies | Its 6 also stops damage from a player attacking you | Requiem (R-ATK-24) |

## Card rulings from Discord (S-DIS)

Searched 2026-10-12 (8.7) with each card's Russian name from foursouls.ru (the owner's database migrations, not in the repo): 188 Base Game cards are named in the channel. Read: every question to "@Судья" (the judges) that names one, 87 threads. Medium trust; kept where it agrees with S-OFF or fills a gap.

Requiem searched 2026-10-19 (14.2) with the Russian names of the owner's Requiem migrations: 77 judge threads; rows 12 on. Reddit (digest, 63 threads) agreed with these rows or with S-OFF.

| # | Cards | Ruling (our words) | Status |
|---|---|---|---|
| 1 | Fanny Pack | A dead player still takes damage: nothing is marked, but "when you take damage" triggers (R-MECH-51, as S-OFF says) | **Fixed** in the engine; test |
| 2 | Two of Clubs | Stacking is disputed | **Resolved**: no stacking (Q-09); tests |
| 3 | Placebo | It uses one ↷ ability; it doesn't become a copy | Holds (V2 text) |
| 4 | Modeling Clay, ? Card | They can't copy cards in a discard or a deck | Holds |
| 5 | Diplopia | It may copy other players' items and shop items | Holds (R-CARD-34) |
| 6 | Any item | Items enter play charged unless they say otherwise | Holds |
| 7 | Butter Bean | It cancels a loot card entirely | Holds |
| 8 | Fruitcake | Each pair of equal rolls in a row recharges it: three in a row is two | Gold Box (Q-10); test |
| 9 | Fruitcake, Mutant Spider | Only Mutant Spider's chosen result counts as a roll | Gold Box (R-DICE-08) |
| 10 | Euthanasia | It works on bosses; a rerolled second roll counts by its final value | Four Souls+; test |
| 11 | Euthanasia | It triggers before combat damage; you must control it as the roll resolves | Four Souls+; test |
| 12 | Lemegeton | Used twice, the same item may be chosen twice | Requiem (Q-15) |
| 13 | Blind Rage, The Revenant | The monster deck must be attacked first; The Revenant gives an extra attack after | Requiem |
| 14 | Betrayal | Only a non-eternal item can be stolen (English text wins) | Requiem |
| 15 | All Hallows' Eve, The Lamb | Stealing a soul is not gaining it | Requiem (R-MECH-35) |
| 16 | Gello | It can't choose a monster at 0 HP; a bomb in response makes it fizzle | Requiem |
| 17 | Damocles, Dice Room | Rerolling 6 items gains 12 treasures: each reroll is its own gain | Requiem |
| 18 | Spindown Dice, Bag Lunch | Split answers; the owner follows the Russian print: no steal | Requiem (Q-16) |
| 20 | Berkano | An eternal item may be chosen; not destroyed, so nobody steals | Requiem (Q-19) |
| 19 | The Clicker | Damage stays with the player; the new character is not healed | Requiem (Q-18) |

## Card rulings from Discord corrections (S-DCR)

Read 2026-12-15 (3.10): every message of "#правки-дополнения", 2021-05 to 2026-12, with the text of its screenshots.
Rows follow the digest, oldest first; later rows may replace earlier ones.
Chat, card texts and links without a ruling are left out; their numbers say "Not a ruling".
Trust: Yuggy and Sevenut answer most; the admins' own notes are Community.
The owner decided Q-58 to Q-79 on 2026-12-15: follow Yuggy; fixes and tests in 3.11.

| # | Date | Cards | Ruling (our words) | Status |
|---|---|---|---|---|
| 1 | 2021-10 | Dogma, The Harbingers | A dying monster leaves its slot, so The Harbingers may go into Dogma's own slot | Holds (R-DEATH-04; FreeSlots offers it); test dogma/clears-the-slots-then-brings-the-harbingers |
| 2 | 2021-11 | Book of Belial | After an action the active player gets priority first | Holds (R-PRIO-02); test `TestNoValueBeforeTheThrow` (`stack_test.go`) |
| 3 | 2021-11 | Tainted Lazarus | Flipping a character doesn't heal; everyone heals at the end of each turn | Not in the game; R-TURN-13 holds |
| 4 | 2021-11 | Meat!, Synthoil | Static roll changes don't use the stack; they apply as the roll resolves | Holds (R-DICE-06); test interactions/meat-book-of-belial |
| 5 | 2021-11 | — | Giving ¢ is not gaining it | Holds (R-MECH-35, R-BARTER-11); test barter/accepted-offer-moves-the-cents |
| 6 | 2021-12 | Holy Chest | "Prevent the next 2 damage" stops two hits of 1 or one hit of 2 | **Fixed** (Q-58); test holy_chest/prevents-two-hits-of-1 |
| 7 | 2022-01 | Headless Horseman, Chaos Card | Its first death each turn is prevented; it has 2 HP, +1 DC, -1 ATK till end of turn | Holds; test headless_horseman/first-death-each-turn-is-prevented |
| 8 | 2022-01 | Sacred Heart, Dry Baby | "When", "at", "each time" are triggers; activated and paid abilities are not | Holds (R-ABIL-13, R-ABIL-30); test sacred_heart/a-trigger-that-uses-the-stack; "if" alone is no replacement (row 176) |
| 9 | 2022-01 | Hornfel, Callus | Only damage from an attack roll is combat damage; Callus stops Hornfel's 1 damage | Holds; tests hornfel/combat-damage-to-isaac-is-prevented, interactions/hornfel-callus |
| 10 | 2022-01 | Bomb, Isaac | Dead players may be targeted (Sevenut, 2022) | Superseded by S-YUG row 19 (R-ABIL-35, Q-07) |
| 11 | 2022-01 | Damocles, Steamy Sale! | A bought shop item is not a treasure; the deck top is; Steamy Sale! lowers shop items only | Holds (R-CARD-37); tests damocles/a-purchase-gains-2-treasures, damocles/a-shop-item-is-no-treasure, steamy_sale/full-price-for-the-treasure-deck, steamy_sale/shop-item-for-5-cents |
| 12 | 2022-01 | Bosses worth 2 | A soul worth 2 is one soul; stolen or destroyed whole | Holds (R-CARD-20); tests moms_shovel/steals-a-soul-worth-2-whole, xx_judgement/destroys-a-soul-worth-2-whole |
| 13 | 2022-01 | "Water bottle" | A cancel-all card doesn't cancel attack or purchase declarations; it cancels attack rolls | Not in the game |
| 14 | 2022-01 | ? Card, Magic Skin, Decoy | Copying Magic Skin gains the treasure; "give this away" does nothing for a loot | Holds; test interactions/questionmark-card-magic-skin; ? Card copying Decoy **Fixed** in 19.259; test interactions/questionmark-card-decoy-cannot-be-copied |
| 15 | 2022-01 | Eternal | Keywords like Eternal are abilities | Holds (R-ABIL-38); test the_bone/soul-can-be-destroyed |
| 16 | 2022-01 | "Gun that kills the past" | The extra turn goes to its user, then turn order goes on | Not in the game |
| 17 | 2022-01 | Keeper's Box, Keeper's Sack | Shop items may trigger on entering play | Holds (R-CARD-05); cards not in the game |
| 18 | 2022-01 | — | — | Not a ruling: its question is lost |
| 19 | 2022-03 | The Harbingers, Dogma | A discarded Harbingers leaves the game; with none outside, Dogma's trigger does nothing | **Fixed** in 19.258 (R-ZONE-06, R-ZONE-15); tests interactions/dogma-the-harbingers-discarded-leaves-the-game, interactions/dogma-the-harbingers-in-play-nothing-comes; see row 174 |
| 20 | 2022-03 | Pay To Play | Its target is chosen on use; a rerolled target makes it fizzle, the 10¢ are spent | Holds (R-ABIL-04, R-ABIL-06); test interactions/pay-to-play-the-d20 |
| 21 | 2022-05 | Pink Knight | Only the active player gains rewards | Holds (R-CARD-13); card not in the game |
| 22 | 2022-05 | Lodestone | It doesn't change the roll that triggered it | Holds; test lodestone/the-3-that-triggers-it-still-misses (S-YUG row 46) |
| 23 | 2022-06 | Two of Clubs | It doesn't stack (Ed) | Holds (Q-09, R-ABIL-36); test `TestRulingTwoOfClubsTwice` (`cards/b2/interactions_test.go`) |
| 24 | 2022-06 | Keeper's Box | Passive abilities don't work in the shop; entering play is the exception | Holds (R-CARD-05); tests keepers_box/entering-a-shop-slot-adds-2-shop-slots, keepers_box/in-the-shop-gives-nothing |
| 25 | 2022-06 | My Little Unicorn | No window between an attack roll and its damage (unsure) | Superseded by row 89 |
| 26 | 2022-07 | Lost Soul, Curse of the Soulless | Lost Soul is gained as an item, then becomes a soul: the curse doesn't stop it | **Fixed** (Q-60); test curse_of_the_soulless/lost-soul-still-becomes-a-soul |
| 27 | 2022-08 | Placebo, Pandora's Box, The Bone | An item that becomes a soul is worth its printed value, else 0 | **Fixed** in 19.256 (Q-61); test placebo/copies-pandoras-box-6-placebo-becomes-the-soul |
| 28 | 2022-09 | The Mark, Satanic Bible, The Nail | — | Not a ruling: card texts |
| 29 | 2022-09 | Soul of Pride | One counter per treasure gained, also several at once | Holds; test soul_of_pride/a-reward-of-2-treasures-puts-2-counters |
| 30 | 2022-09 | XIV. Temperance | "Take damage" is not "when you take damage": triggers need damage taken | Holds (R-MECH-51); test interactions/xiv-temperance-callus-fanny-pack |
| 31 | 2022-09 | Daddy Long Legs, Holy Brain | DC changes add up before the cap: +3 then -1 is still 6 | Holds (Evasion sums, then caps); test interactions/daddy-long-legs-holy-brain-dc-sums-before-the-cap |
| 32 | 2022-09 | Holy Brain, Lodestone | A DC change from a roll counts from the next roll | Holds; tests holy_brain/the-3-that-triggers-it-still-misses, lodestone/the-3-that-triggers-it-still-misses |
| 33 | 2022-09 | Boss Rush! | An event enters a slot, resolves, then goes to discard; both bosses may share a slot, in an order the player picks | **Fixed** in 19.260: the player orders the bosses, top first; tests boss_rush/two-bosses-in-one-slot, boss_rush/one-slot-only-the-top-boss-may-be-attacked, boss_rush/monstro-on-top-in-one-slot, `TestBossRushOrderPromptIsNoDeckLook`; see row 154 |
| 34 | 2022-09 | Modeling Clay, Eden | Eden's eternal Modeling Clay loses Eternal when it copies | **Fixed** (Q-77); test interactions/eden-modeling-clay-copy-loses-eternal |
| 35 | 2022-10 | — | Everything with HP heals to full at the end of every turn | Holds (R-TURN-13); test turn/everything-heals-at-the-end-of-the-turn |
| 36 | 2022-10 | — | — | Not a ruling: card texts |
| 37 | 2022-10 | Curses | A curse put into discard stays there; only entering play gives it to a player | Holds (R-ABIL-20); test the_curse/a-milled-curse-stays-in-discard |
| 38 | 2022-10 | Pop Pop | A copied effect gets new targets | **Fixed** in 19.261 (R-MECH-09, R-MECH-11): Blank Card's copy asks new targets; test blank_card/the-copy-gets-new-targets |
| 39 | 2022-10 | Greed!, Golden Razor Blade | An event's abilities go on the stack; players may respond | Holds (R-CARD-15); test `TestRulingEventTriggerTakesResponses` (`cards/b2/interactions_test.go`) |
| 40 | 2022-11 | Magic Marker, Seraphim | "Nth" works for any N | Not in the game (Seraphim); Magic Marker limits: Q-14 |
| 41 | 2022-11 | Damocles, Cursed Chest | Damocles adds only to "gain N treasures", not to a searched item | Holds (it replaces only gaining treasure); test interactions/damocles-cursed-chest |
| 42 | 2022-11 | Death, purchase | A declared purchase still goes through after death | Superseded by row 138 |
| 43 | 2022-11 | Death, attack | A declared attack ends at once outside the action phase | Holds (R-DEATH-12); test bomb/kills-the-attacker-before-the-target-is-chosen |
| 44 | 2022-11 | Purchase | A purchase starts only on an empty stack | Holds (R-SHOP-01); test shop/no-purchase-with-a-stack |
| 45 | 2022-11 | Death penalty | Penalties don't use the stack; cancelling after the death doesn't stop them | **Fixed** in 19.262 (R-DEATH-14); test `TestRulingPenaltyIsNotCancelled` (`cards/b2/interactions_test.go`) |
| 46 | 2022-11 | Deck attack | A revealed monster's abilities work once it is in the slot | Holds (R-ATK-06); test pride/a-deck-attack-triggers-before-the-roll |
| 47 | 2022-12 | Votes | One vote at a time, in turn order from who starts it | Holds (R-MECH-49); test remote_detonator/votes-start-with-its-user |
| 48 | 2022-12 | Curse of Blood Lust | "Must attack this turn" still allows a purchase first | Holds; see Q-62; test curse_of_blood_lust/may-buy-before-the-attack |
| 49 | 2022-12 | "Each player" | Deaths and damage to all players resolve in turn order | Holds (R-MECH-28); test interactions/mega-troll-bomb-bloody-penny |
| 50 | 2022-12 | Joker | Targets are chosen as the ability goes on the stack; the chosen player may respond | Joker **Fixed** in 19.263 (R-ABIL-04); test joker/the-chosen-player-may-respond; triggers wait for 3.12 (ADR 042) |
| 51 | 2022-12 | — | — | Not a ruling: unclear chat |
| 52 | 2022-12 | Glitch, Purple Heart | "As each turn starts" comes after recharging, before start-of-turn triggers | **Fixed** in 19.265 (R-ABIL-41, Q-66); tests `TestGlitchAsTurnStartsOffTheStack`, `TestGlitchAsTurnEndsOffTheStack` (`cards/r/glitch_test.go`), `TestTrickFlipOffTheStack` (`cards/challenge`), glitch/a-gained-end-trigger-works-that-turn |
| 53 | 2022-12 | Curses | Curses are events | Holds (R-CARD-17); test curse_of_greed/a-revealed-curse-ends-the-attack |
| 54 | 2022-12 | "Each player loots" | Each-player effects resolve in turn order | Holds (R-MECH-27); supports Q-57 (b); test dice_room_2/each-player-discards-and-loots-3 |
| 55 | 2022-12 | "As" | "As" is a replacement: no stack, no response | **Fixed** in 19.265 (R-ABIL-30, R-ABIL-41): Glitch and Trick/Treat; tests `TestGlitchAsTurnStartsOffTheStack`, `TestGlitchAsTurnEndsOffTheStack`, `TestGlitchAsQuestionSurvivesALoad`, `TestTrickFlipOffTheStack`; Krampus's present roll waits for the owner (19.265) |
| 56 | 2022-12 | Rooms | The room changes after end-of-turn triggers; only a room's trigger gives a response | Holds (R-TURN-12, R-TURN-17); tests red_key/a-room-covers-the-room-slot, interactions/blessing-of-greed-dice-room-5 |
| 57 | 2022-12 | Death | An active player dead before the loot step skips it; triggers already on the stack resolve | **Fixed** in 19.264 (R-DEATH-16); test interactions/bomb-the-curse-death-skips-the-loot-step |
| 58 | 2022-12 | Golden Trinket, Guppy | The Guppy keyword is copied too | **Fixed** in 19.266 (R-ABIL-22, R-ABIL-38); test interactions/golden-trinket-guppys-paw-soul-of-guppy |
| 59 | 2022-12 | Challenges | — | Not a ruling: news |
| 60 | 2023-01 | "Takes 1 damage" | Untargeted "take damage" has no player as source | Holds (R-MECH-18); test interactions/cursed-psy-horf-head-of-the-keeper |
| 61 | 2023-01 | Modeling Clay, Birthright, The Dead Cat | Copies and counters are gone once a card is in discard | Holds (R-ZONE-01, R-MECH-12); tests modeling_clay/a-destroyed-copy-is-clay-again, `TestMoveCreatesNewObject` (`state_test.go`: a new object, no counters) |
| 62 | 2023-01 | Levels | Level counters have their own rules | Holds (R-MECH-41); tests bum_bo/levels-up-instead-of-gaining-cents, golden_trinket/a-gold-counter-is-no-bum-bo-level |
| 63 | 2023-01 | Pink Proglottid | Counters on a player stay when the character changes | Holds (R-MECH-13); card not in the game |
| 64 | 2023-01 | VIII. Justice | Looting 3 at once is one loot | Holds; test interactions/viii-justice-laser-eye |
| 65 | 2023-01 | Counters | A count of counters is read when the ability goes on the stack | **Fixed** (Q-67); test viii_justice/a-copy-counts-as-it-went-on-the-stack |
| 66 | 2023-01 | Fire Mind, Game Breaking Bug! | Damage is doubled as it goes on the stack; rerolling Fire Mind after doesn't stop it | Holds; tests fire_mind/a-1-doubles-damage-taken, interactions/fire-mind-game-breaking-bug |
| 67 | 2023-01 | Glitch, Goat Head | Glitch can copy Goat Head at both ends of a turn: two uses | **Fixed** (Q-66); test glitch/a-gained-end-trigger-works-that-turn |
| 68 | 2023-01 | Magic Skin | A comma means "then", except in an "and" list | Holds (R-MECH-02); test magic_skin/gains-a-treasure-and-goes-to-cain |
| 69 | 2023-01 | Marked | A roll set to 5 once can't be set again after a reroll | Not in the game |
| 70 | 2023-01 | Punching Bag | Destroyed any way, its reward goes to the active player | **Fixed** in 19.267 (R-MECH-05, S-YUG row 38); tests punching_bag/killed-gives-the-attacker-5-cents, punching_bag/destroyed-outside-an-attack-pays-the-active-player |
| 71 | 2023-01 | Turdlings | It cancels after the 2nd attack roll of the turn; a new attack on it is allowed | Holds; tests turdlings/only-a-2-hurts-and-the-second-roll-cancels, turdlings/a-new-attack-after-the-cancel |
| 72 | 2023-01 | Cambion Conception | A player may take more damage than their HP | **Fixed** (Q-70); test dople/overdamage-is-passed-whole |
| 73 | 2023-01 | Forever Alone, Cursed Psy Horf | Damage at 0 HP still triggers: an endless loop is legal | Holds (Q-13); test `TestRulingDamageLoopAtZeroHP` (`cards/b2/interactions_test.go`) |
| 74 | 2023-02 | Counters | "Counter" means any kind of counter | **Fixed** in 19.270 (R-MECH-12; owner, 2026-12-16: follow Sevenut; a named kind counts only itself); tests golden_trinket/a-gold-counter-pays-tech-x-cost, tech_x/a-mixed-cost-asks-which-counters, tech_x/may-keep-its-gold-counter, cambion_conception/asks-which-6-to-remove, and one `a-gold-counter-…` file per card (19.270) |
| 75 | 2023-02 | Cursed Tumor | Unresolved combat damage is cancelled when either side dies | Holds (R-ATK-15); test interactions/cursed-tumor-a-4-kills-the-attacker-first |
| 76 | 2023-02 | Eggy, Evis, Teratoma | — | Not a ruling: card texts |
| 77 | 2023-02 | Player attacks | With several "players can be attacked" effects the newest sets the DC | Holds (R-MECH-06); test interactions/battle-royale-the-siren-newest-sets-the-dc |
| 78 | 2023-02 | Conquest | "Must make an additional attack" is at once; "this turn" allows a purchase first | **Fixed** (Q-62); test conquest/no-purchase-before-the-attack; Portal, Envy, Gutted Fatty, Gaper, I Am Error!, Lust For Blood! too |
| 79 | 2023-02 | Pestilence | 2 to one target is one hit; 1 and 1 to two targets are two | **Fixed** (Q-69); test pestilence/two-to-one-target-is-one-instance |
| 80 | 2023-02 | Bloody Penny, Dark Arts | "When a player dies" is before penalties by default | Holds (R-DEATH-13); tests bloody_penny/loots-before-the-death-penalty, dark_arts/loots-before-the-death-penalty |
| 81 | 2023-03 | XIX. The Sun, Blank Card | A copy can't go to the bottom of a deck; it does nothing | Holds; test interactions/blank-card-xix-the-sun |
| 82 | 2023-03 | No monster slots | A deck attack reveals the card, puts it back, and ends | Not in the game: slots never drop to 0 |
| 83 | 2023-03 | Events, a chest | An event can be covered before it resolves, then triggers again | Superseded by row 154 |
| 84 | 2023-04 | The Lamb, VI. The Lovers | Healing doesn't stop a death on the stack | Holds (R-MECH-40); test `TestRulingHealingDoesNotStopADeath` (`cards/b2/interactions_test.go`) |
| 85 | 2023-04 | Gello | A monster at 0 HP ends the attack and can't be chosen; healing doesn't save it | Holds (S-DIS row 16); test `TestRulingGelloNotOnAMonsterAtZeroHP` (`cards/r/interactions_test.go`) |
| 86 | 2023-05 | "Discard" | Only loot cards are discarded; others are put into discard | Holds (R-MECH-25); no test: a word's meaning |
| 87 | 2023-05 | Bum-Bo! | Doubling your ¢ is gaining them | Holds (R-MECH-26); test interactions/crooked-penny-bum-bo |
| 88 | 2023-05 | Mystery Sack, Dead Weight, Pandora's Box | A roll ability's results are triggers: they can be cancelled | Holds (R-ABIL-24); see row 150; test `TestRulingDeadWeightCancelsARollResult` (`cards/r/interactions_test.go`) |
| 89 | 2023-05 | Attack | After a miss, players may still kill the monster before its damage | Holds (R-ATK-13); test `TestRulingKillTheMonsterAfterAMiss` (`cards/b2/interactions_test.go`) |
| 90 | 2023-05 | Dice Room | Priority passes in the room step only for a room's trigger | Holds (R-TURN-17); test `TestRulingDiceRoomTriggerPassesPriority` (`cards/r/interactions_test.go`) |
| 91 | 2023-05 | Two-sided cards | The other side of a card in a public zone is public | Holds (R-ZONE-02); no test: public information, nothing to play out |
| 92 | 2023-05 | Birthright, Lazarus' Rags | "After paying penalties" triggers after them: a copy destroyed as the penalty gives nothing | Holds; tests lazarus_rags/gains-a-treasure-after-the-penalty, interactions/birthright-lazarus-rags-destroyed-as-the-penalty |
| 93 | 2023-06 | Lemegeton, Spindown Dice, Epic Fetus | Each use targets on the stack; the same item may be picked; both have non-eternal errata | Holds (Q-15, Q-16); tests lemegeton/two-uses-destroy-one-item, lemegeton/eternal-items-are-not-offered, spindown_dice/eternal-items-are-not-offered; Lemegeton's target on the stack: triggers wait for 3.12 (ADR 042); Epic Fetus not in the game |
| 94 | 2023-06 | Epic Fetus | — | Not in the game |
| 95 | 2023-07 | Laser Eye!, Soul of Pride | Looting 3 at once triggers Laser Eye! once | Holds; tests laser_eye/looting-3-at-once-deals-1-damage, interactions/viii-justice-laser-eye; Soul of Pride: soul_of_pride/a-reward-of-2-treasures-puts-2-counters |
| 96 | 2023-07 | Deaths | Players dying at once pay penalties in turn order from the active player | Holds (R-MECH-27); test wrath/players-dying-at-once-pay-in-turn-order |
| 97 | 2023-07 | Shadow, Counterfeit Penny | Shadow gains the ¢, so Counterfeit Penny adds 1 | **Fixed** (Q-74); test shadow/counterfeit-penny-adds-to-the-penalty-cent |
| 98 | 2023-08 | Blastocyst | Slots refill after the monster has finished dying | Holds (R-SHOP-07); tests holy_greedling/the-refill-waits-for-its-reward-roll, blastocyst/dies-expands-slots-and-gives-a-deck-attack |
| 99 | 2023-08 | Attack | It ends at a death, or at 0 HP before the next roll | Holds (R-ATK-14); test `TestRulingAttackGoesOnAtZeroHPWithAStack` (`cards/b2/interactions_test.go`) |
| 100 | 2023-08 | A Lucky Penny!, Blank Card | Doubling rewards twice gives four times | **Fixed** (Q-63); test a_lucky_penny/two-double-rewards-twice |
| 101 | 2023-08 | Two of Clubs | Stacking is up to the table; Ed says no | Holds (Q-09); test `TestRulingTwoOfClubsTwice` (`cards/b2/interactions_test.go`) |
| 102 | 2023-08 | Cursed Chest, Soul of Pride | A searched Guppy item counts as gaining a treasure | Holds; test interactions/cursed-chest-soul-of-pride |
| 103 | 2023-08 | Loot play | The turn's loot play lasts till the turn ends | Holds (R-TURN-05); test turn/the-loot-play-lasts-into-the-end-phase |
| 104 | 2023-08 | Rooms | No priority after the room step | **Fixed** in 19.268 (R-TURN-11, R-TURN-17); test `TestRulingNoPriorityAfterTheRoomStep` (`cards/r/interactions_test.go`) |
| 105 | 2023-08 | Cursed Mom's Hand | A 6 after a kill: the monster dies but gives no reward | Superseded by row 139 |
| 106 | 2023-08 | Eden's Blessing (room) | Its start-of-turn choice comes before anything you could do | Not in the game |
| 107 | 2023-09 | Gello | It must answer before the damage resolves | Holds (S-DIS row 16); tests gello/cancels-isaacs-attack-heals-the-pooter-kills-the-fly, `TestRulingGelloNotOnAMonsterAtZeroHP` (`cards/r/interactions_test.go`) |
| 108 | 2023-09 | Pandora's Box, Modeling Clay | A box that became a soul keeps its abilities | Holds (R-CARD-38); tests pandoras_box/a-soul-box-keeps-its-ability, modeling_clay/a-destroyed-copy-is-clay-again |
| 109 | 2023-09 | Stony | A covered monster doesn't see the death of the one above | Holds (R-ZONE-11); card not in the game |
| 110 | 2023-09 | Mom's Eye Shadow, Monster Manual | Eye Shadow can't pick a monster the attacker can't attack | **Fixed** (Q-76); tests krampus/monster-manual-comes-first, moms_eye_shadow/no-pick-against-monster-manual, moms_eye_shadow/no-pick-against-an-owed-attack (19.287); R-ATK-03 updated |
| 111 | 2023-09 | Lust For Blood! | The active player may choose themselves | **Fixed** (Q-73); test lust_for_blood/may-choose-yourself |
| 112 | 2023-09 | Boss Rush!, Delirium, Dogma | Only monsters with a soul are bosses | Holds (Boss Rush! checks the soul); test interactions/boss-rush-delirium-dogma |
| 113 | 2023-09 | Events | Covering removes an event's abilities; uncovered, they trigger again | Superseded by row 154 |
| 114 | 2023-10 | Ambush! | Two deck attacks in total this turn; earlier ones count | **Fixed** (Q-64); test ambush/must-attack-the-deck-once-more |
| 115 | 2023-10 | Monstro's Tooth | Errata: a non-eternal item | **Fixed** (Q-72); test monstros_tooth/eternal-items-are-not-offered |
| 116 | 2023-10 | Magic Marker, Gurdy (alt art) | A change ends as soon as the card leaves play | Not in the game |
| 117 | 2023-10 | Shadow Of War | Errata: a non-eternal item | Holds (the engine offers non-eternal only); test shadow_of_war/eternal-items-are-not-offered |
| 118 | 2023-11 | Krampus, Champion Belt | A forced attack takes the first attack of the turn | Holds (R-ATK-22); test krampus/champion-belt-first-attack-goes-to-krampus |
| 119 | 2023-11 | Krampus, Monster Manual | With several forced targets the attacker picks, but Monster Manual wins | **Fixed** (Q-76); tests krampus/monster-manual-comes-first, moms_eye_shadow/no-pick-against-monster-manual, interactions/krampus-the-harbingers-both-owed (19.298); R-ATK-03 updated |
| 120 | 2023-12 | Friendly Ball, Gurdy (alt art) | A monster under Friendly Ball is not "covered in a slot" | Holds (R-ZONE-13); test friendly_ball/a-caught-monster-is-not-covered-in-a-slot; Gurdy (alt art) not in the game |
| 121 | 2024-01 | Black Champions | Static HP changes count for "monsters with 2 or less HP" | Not in the game |
| 122 | 2024-01 | Glitch, Belly Button | Each copy adds a loot play while it exists | **Fixed** (Q-66); test glitch/a-gained-end-trigger-works-that-turn |
| 123 | 2024-01 | Black Champions, Polycephalus | Setting ATK to 1 doesn't remove other bonuses | Not in the game: no card sets ATK |
| 124 | 2024-02 | Sibling Rivalry | A shared "steal a shop item" reward refills the slot after both steals | Not in the game: no monster's reward steals a shop item; shared rewards: test sibling_rivalry/cain-rolls-too-and-both-gain-the-reward |
| 125 | 2024-02 | Marbles | "Card" may mean out of play; "item" means in play | Holds (R-ZONE-03); test marbles/a-bonus-soul-is-not-offered |
| 126 | 2024-02 | Blank Card | A Blank Card copy is not "played" | Holds (R-MECH-09); test interactions/blank-card-gnawed-leaf |
| 127 | 2024-02 | Focus, Pill | A fully prevented hit doesn't count as the first hit taken | Holds (R-MECH-46); cards not in the game |
| 128 | 2024-02 | Battle Royale!!!, Bag Lunch | The item is given, not destroyed: Bag Lunch can't save it | Holds; test battle_royale/bag-lunch-is-given-not-saved |
| 129 | 2024-02 | Fire Mind | Two Fire Minds double twice | Holds (each one applies); test interactions/golden-trinket-fire-mind |
| 130 | 2024-02 | {HP} counters, Dingle | Special counters work only while on the object | Holds (R-MECH-14); no test: no card in the game puts {HP}, {ATK} or poo counters |
| 131 | 2024-02 | Copies, Black Heart | A copy takes abilities, name, stats, reward and soul icon | Holds (R-MECH-08, R-MECH-28); tests black_heart/deaths-come-in-turn-order, modeling_clay/copies-an-item-for-good |
| 132 | 2024-02 | Ambush!, trinkets | Uncovered, they become monsters and items again | Holds (R-ZONE-11); test boss_rush/a-boss-in-its-own-slot; no ambush loot in the game, and no trinket is covered in a slot |
| 133 | 2024-02 | Wrath | Monster death steps don't use the stack | Holds (R-DEATH-10); test wrath/its-trigger-kills-the-attacker-who-still-gains-it; the screenshot's question is cut off |
| 134 | 2024-02 | Ouija Board, Sleight Of Hand | Players may show their hidden cards to others | Not in the game: no showing |
| 135 | 2024-03 | Devil Deal, The Dead Cat | Its errata: the damage must be taken for the search | **Fixed** (Q-65); tests devil_deal/no-search-when-the-damage-is-prevented, devil_deal/search-after-the-damage-is-taken |
| 136 | 2024-04 | The Real Left Hand | It may change -1 to -2 | Not in the game |
| 137 | 2024-04 | Blank Canvas | — | Not in the game |
| 138 | 2024-04 | Death, purchase | A declared purchase stops if the player dies | **Fixed** in 19.271 (R-DEATH-12); test bomb/kills-the-buyer-before-the-item-is-chosen |
| 139 | 2024-05 | Pitfall!, O. The Fool | Slots refill off the stack; death steps and rewards can't be cancelled | **Fixed** in 19.272 (R-SHOP-06, R-DEATH-10): a cancel no longer stops a death step; tests `TestRulingTheFoolCannotStopTheRewards` (`cards/b2/interactions_test.go`), pitfall/a-killed-boss-still-gives-its-soul, pitfall/ends-the-turn |
| 140 | 2024-06 | Delirium | A monster without a soul is no boss in play | Holds; test interactions/boss-rush-delirium-dogma (as row 112) |
| 141 | 2024-06 | Cube of Meat, The Dead Cat | No combat damage on 1s keeps the cat's counters | Not in the game |
| 142 | 2024-06 | The Real Left Hand, Golden Trinket | A copied ability can only be changed on its own card | Not in the game |
| 143 | 2024-06 | Half rewards | A "roll: gain X¢" reward: roll, then halve | Not in the game |
| 144 | 2024-06 | Gish | — | Not in the game |
| 145 | 2024-06 | Dople | Damage passed on stays combat damage, from the same dealer | **Fixed** (Q-68); test interactions/dople-callus-passed-combat-damage; Evil Twin and Rage Creep too |
| 146 | 2024-07 | Reward doubling | Doublings add up | **Fixed** (Q-63); test a_lucky_penny/two-double-rewards-twice |
| 147 | 2024-07 | The Monster | — | Not in the game |
| 148 | 2024-07 | Cambion Conception | As row 72 | **Fixed** (Q-70); test dople/overdamage-is-passed-whole |
| 149 | 2024-07 | Haunted!, Steven | Skipped turns stack; extra turns stack too | Skips hold; extra turns **Fixed** (Q-59); test xix_the_sun/two-suns-two-extra-turns |
| 150 | 2024-07 | Dead Weight | It may cancel the trigger of a destroyed one-use item | Holds (checks the card, not the zone); test `TestRulingDeadWeightCancelsARollResult` (`cards/r/interactions_test.go`): Pandora's Box destroys itself |
| 151 | 2024-08 | Team Up | After each roll of the active player, each chosen player rolls | Holds (R-ABIL-25, R-ATK-21); test sisters_vis/the-chosen-player-rolls-after-each-roll; no Team Up card in the game |
| 152 | 2024-08 | Monster Manual, Krampus | Monster Manual wins over Krampus | **Fixed** (Q-76); tests krampus/monster-manual-comes-first, moms_eye_shadow/no-pick-against-monster-manual; R-ATK-03 updated |
| 153 | 2024-08 | Keeper's Box | Setup cards don't enter play | Holds (setup triggers nothing, 19.25); test `TestRulingKeepersBoxDealtAtSetup` (`cards/r/interactions_test.go`) |
| 154 | 2024-09 | Events, Boss Rush! | An event goes to discard as its abilities go on the stack | **Fixed** (Q-78); tests golden_troll_bomb/2-damage-then-4-cards-down-the-deck, mothers_shadow/the-players-with-the-most-items-die; R-CARD-15, R-CARD-16, R-CHAL-12 updated |
| 155 | 2024-10 | VIII. Justice, Blank Card | Values are fixed as the ability goes on the stack | **Fixed** (Q-67); test viii_justice/a-copy-counts-as-it-went-on-the-stack; Jera, Two of Diamonds, Two of Spades, Ace of Diamonds, Divorce Papers, Consolation Prize, Curse of the Hollow, Rock Bottom too |
| 156 | 2024-10 | Incubus, Lilith | The chosen player may respond | Holds (R-ABIL-04); test incubus/the-chosen-player-may-respond |
| 157 | 2024-11 | Death, purchase | As row 138 | **Fixed** in 19.271 (R-DEATH-12); test bomb/kills-the-buyer-before-the-item-is-chosen (as row 138) |
| 158 | 2024-11 | D8 | Flipping a D8 roll gives 9 minus it | Not in the game |
| 159 | 2025-01 | Isaac's Last Will | — | Not in the game |
| 160 | 2025-01 | Soul of Pride, Devil Deal | As row 102 | Holds; test interactions/cursed-chest-soul-of-pride (as row 102) |
| 161 | 2025-01 | Blank Card | It copies a loot, not a loot card: no loot play | Holds (R-MECH-09, R-MECH-10); test blank_card/the-copy-needs-no-loot-play |
| 162 | 2025-02 | Dice Shard, XV. The Devil | A loot can't be played without a valid target | Holds (R-ABIL-40); tests dice_shard/refused-with-no-roll, xv_the_devil/refused-with-no-item |
| 163 | 2025-02 | Soul of Pride, The Cage | As row 29 | Holds; test soul_of_pride/a-reward-of-2-treasures-puts-2-counters (as row 29) |
| 164 | 2025-02 | XIV. Temperance, Devil Deal | Temperance pays once the damage is on the stack; "when you do" waits for it | Temperance holds; Devil Deal **Fixed** (Q-65); tests devil_deal/no-search-when-the-damage-is-prevented, devil_deal/search-after-the-damage-is-taken |
| 165 | 2025-02 | Cursed Mulliboom | With two deaths, if it dies first it doesn't see the second | Holds; tests interactions/black-rune-cursed-mulliboom-dies-first, interactions/black-rune-cursed-mulliboom-dies-last |
| 166 | 2025-03 | Mega Bean | Cancelling your attack targets you | **Fixed** in 19.273 (R-ABIL-40): Gnawed Leaf sees it; test interactions/emergency-contact-gnawed-leaf; Mega Bean not in the game |
| 167 | 2025-03 | Contract From Below, Bag Lunch | A destroy cost counts as paid even if the item survives | Holds (R-ABIL-07); test interactions/contract-from-below-bag-lunch |
| 168 | 2025-04 | Red Candle, Dead Weight | Its created trigger belongs to Red Candle | Holds; test `TestRulingDeadWeightCancelsRedCandle` (`cards/r/interactions_test.go`) |
| 169 | 2025-04 | Punching Bag, Red Key | Put in a room slot, it is no item: it can't be attacked | **Fixed** in 19.274 (R-MECH-04); test punching_bag/in-a-room-slot-it-cannot-be-attacked; no card in the game puts an item in a room slot; familiars not in the game |
| 170 | 2025-04 | Finger!, XV. The Devil | Finger! chooses on the stack; The Devil chooses on resolution | **Fixed** (Q-75); Go test cards/b2/finger_test.go TestFingerChoosesAsItGoesOnTheStack; Ability.ChooseOnStack lets other triggers do the same |
| 171 | 2025-05 | Conjoined D6 | Rolls over 6 are 6 | Holds (R-DICE-01); card not in the game |
| 172 | 2025-06 | Abyss, Bag Lunch | A replaced destruction fails "if you do" | Holds; test abyss/a-saved-bag-lunch-gives-no-counter |
| 173 | 2025-06 | — | Gaining 0 is not gaining | Holds for Counterfeit Penny; test interactions/crooked-penny-counterfeit-penny |
| 174 | 2025-07 | Emergency Contact, The Harbingers, Ambush! | The Harbingers goes to the monster deck; Ambush! to the loot discard | **Fixed** (Q-79); test emergency_contact/the-harbingers-goes-to-the-monster-deck; R-CARD-40 updated; no Ambush! monster exists in our sets, so that part has no test |
| 175 | 2025-10 | Stacy | — | Not in the game |
| 176 | 2026-02 | Guppy's Hairball, Soul Heart | A "would" trigger doesn't happen if the damage is prevented | **Fixed** (Q-71); test guppys_hairball/no-roll-when-already-prevented; every "would take damage" trigger (The Duke Of Flies, The Scourge, Hornfel) |
| 177 | 2026-04 | Monster Card | The death holding zone is out of play: no soul from a copy | Not in the game |
| 178 | 2026-08 | Esau Jr. | A face-down card under an item is hidden | Holds (R-ZONE-16); card not in the game |

## Rulings to revisit

House and community answers, made for this game.
They may change when an official ruling appears.
Check here first when a card plays oddly.
Every row of "Card rulings from Discord (S-DIS)" is Community too.

| Q | Cards | The engine now | Basis |
|---|---|---|---|
| Q-09 | Two of Clubs | A second copy does not double again | House |
| Q-10 | Fruitcake | Each player's own rolls in a row | House (open) |
| Q-11 | PHD | Changes a roll once | House |
| Q-12 | Euthanasia | Two attack rolls in a row | House (open) |
| Q-14 | Magic Marker | Every printed number (ADR 046); no rule card, bonus soul or own number (Q-101 to Q-103) | House |
| Q-15 | Lemegeton | Every trigger may pick the same item | Community |
| Q-16 | Spindown Dice | Non-eternal items only; steal only if destroyed | House |
| Q-17 | Rib of Greed | Steals still work | House |
| Q-18 | The Clicker | The new character enters charged | Community |
| Q-19 | Berkano | Steal only if the item was destroyed | Community |
| Q-20 | Social Goals | One shared tally for all players | House |
| Q-21 | Pity for the Poor | Every purchase costs 0¢ | House |
| Q-22 | Black Candle, The Moon, Flush!, Eden, … | Cards go to the bottom in random order | House (questionable) |
| Q-23 | The Bone, XX Judgement, Wizoob, … | No Eternal on a soul without abilities; Eternal souls not offered | House |
| Q-24 | Emergency Contact, IBS | Cancel a deck attack once a monster is revealed | House |
| Q-25 | Hourglass, Curse of Impulse | Only items with a ↷ ability are deactivated | House |
| Q-26 | Godhead, I. The Magician, Libra, PHD, … | A roll set to its own value is not changed | House |
| Q-27 | Golden Trinket, Bum-Bo! | Gained gain-¢ replacement | House (owner open) |
| Q-28 | Golden Trinket, Bum Friend, Tech X | Two gained ↷ on one item in a turn | House (owner open) |
| Q-29 | Pride, Rag Mega, Gus, Sisters Vis, Dogma, … | A target's trigger resolves before the first attack roll | Community |
| Q-31 | Pilfering Krampus (Normal) | Random minion picked by the game; the turn can't end before | House |
| Q-32 | Pilfering Krampus | Each reward part forgone whole; soul for its value | House |
| Q-33 | Pilfering Krampus | No forgo for a destroyed present | House |
| Q-39 | Rooms in co-op | Unchanged since the active player's previous turn | House |
| Q-40 | Pilfering Krampus | Presents not in play; flip ¢, loot, treasure, soul | House |
| Q-41 | Pilfering Krampus (Hard, Ultra Hard) | Minions counted once, before the first roll | House |
| Q-42 | Co-op | Partners see each other's hands | House |
| Q-43 | Trick/Treat | The active player may flip it as the turn starts, off the stack (19.265) | House |
| Q-44 | Trick/Treat | "You" is the active player; the card is not in play | House |
| Q-46 | Trick/Treat (Hard, Ultra Hard) | Rolls one at a time; equal results stack, 1¢ does not | House |
| Q-47 | Trick/Treat | Gains every text ability; passed triggers do not fire | House |
| Q-48 | Trick/Treat | Reward changes apply in the order made | House |
| Q-50 | Mischievous The Haunt | One fear counter per instance of damage | House |
| Q-51 | Mischievous The Haunt, Trick/Treat | The active player picks who loses a fear counter | House |
| Q-55 | Lil Battery, The D6, Lord of the Pit, any targeted card | No valid target, or no attack to cancel: it can't be played or used | House |
| Q-53 | Trick/Treat | Attack-start rolls after the target's triggers | House |
| Q-54 | Trick/Treat | Every monster death counts; one removal per rewards gained | House |
| Q-56 | ? Card, Friendly Ball | The copied catch puts the monster under ? Card; it is lost | House (open) |
| Q-57 | Overflow!, The Beast!, any "each player rolls" | Rolls go on in turn order; the last player's resolves first | House (open) |
| Q-03 | 2 vs 2 games | The teammate wins too; card text unchanged; nothing shared | House |
| Q-05 | Social Goals, any giving | Offer only with priority; the receiver must accept | House |
| Q-67 | VIII. Justice, any "equal to the number of …" | Values are read as the ability goes on the stack (from 3.11) | Community (Yuggy said it for counters only) |
| Q-104 | Abel, Soy Milk, Mom's Knife, The Wiz, Brimstone | A helper's combat damage is the helper's (19.308) | House |
| Q-105 | Any giving | 3 declined ¢ offers end a player's offers for the turn (R-BARTER-12) | House |
