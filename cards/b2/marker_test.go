package b2

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// Magic Marker is a Requiem card, so this set's tests change a number
// as it does, with Game.MarkNumber: "Change a number in the effect text
// … by 1 till end of turn" (card magic_marker, R-ABIL-39, ADR 046).

// slotMonster is the monster on top of slot i.
func slotMonster(t *testing.T, tb *enginetest.Table, i int) engine.ObjectID {
	t.Helper()
	id, ok := tb.G.Monsters[i].TopOf()
	if !ok {
		t.Fatalf("slot %d is empty", i+1)
	}
	return id
}

// holds reports whether one of ids is a card ref.
func holds(tb *enginetest.Table, ids []engine.ObjectID, ref engine.CardRef) bool {
	return slices.ContainsFunc(ids, func(id engine.ObjectID) bool { return tb.G.Object(id).Card == ref })
}

// mark changes number n of id by delta and fails if nothing changed.
func mark(t *testing.T, tb *enginetest.Table, id engine.ObjectID, n engine.Number, delta int) {
	t.Helper()
	tb.G.MarkNumber(id, n, delta)
	if got := tb.G.NumberNow(id, n); got != n.Value+delta {
		t.Fatalf("%+v reads %d after the mark, want %d", n, got, n.Value+delta)
	}
}

// TestMarkerCurseOfAmnesiaDiscards3: "discard 2 loot cards" (card
// curse_of_amnesia) with its 2 made a 3 discards 3 of Isaac's 4 cards
// at the end of his turn (discardLoot).
func TestMarkerCurseOfAmnesiaDiscards3(t *testing.T) {
	tb := itemTable(t, items("curse_of_amnesia"), "bomb", "a_dime", "a_penny", "a_nickel")
	mark(t, tb, tb.Find(0, "curse_of_amnesia"), engine.Number{Kind: engine.NumText, Value: 2}, 1)
	tb.EndTurn("bomb", "a_dime", "a_penny")
	if hand := tb.G.Players[0].Hand; len(hand) != 1 || tb.G.Object(hand[0]).Card != "a_nickel" {
		t.Fatalf("Isaac's hand = %v, want only a_nickel (4 cards − 3)", tb.G.Labels(hand))
	}
}

// TestMarkerPrideDiscards1: "That player discards 2 loot cards" (card
// pride) with its 2 made a 1: Cain discards only 1 of his 2 cards
// (cardkit.ForcedDiscardOf).
func TestMarkerPrideDiscards1(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac"}, {Character: "cain", Hand: []engine.CardRef{"a_dime", "bomb"}}},
		Monsters: []engine.CardRef{"pride"},
		Decks:    map[string][]engine.CardRef{"monster": {"pooter"}},
	}, Set)
	mark(t, tb, slotMonster(t, tb, 0), engine.Number{Kind: engine.NumText, Value: 2}, -1)
	tb.G.ForceRolls(6, 6) // Pride: HP 2, DC 4 (card)
	tb.Do(engine.Intent{Player: 0, Kind: engine.IntentAttack}, "pride", "player 2 (cain)", "a_dime")
	if hand := tb.G.Players[1].Hand; len(hand) != 1 || !holds(tb, hand, "bomb") {
		t.Fatalf("Cain's hand = %v, want only bomb (2 cards − 1)", tb.G.Labels(hand))
	}
}

// TestMarkerCarrionQueen: "no combat damage on attack rolls of 4 or 5"
// (card carrion_queen, HP 3, DC 4) with its 5 made a 6: a 6 hits for
// nothing, a 5 now deals 1, so three 5s after the 6 kill it.
func TestMarkerCarrionQueen(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac"}, {Character: "cain"}},
		Monsters: []engine.CardRef{"carrion_queen"},
		Decks:    map[string][]engine.CardRef{"monster": {"pooter"}, "treasure": {"breakfast"}},
	}, Set)
	mark(t, tb, slotMonster(t, tb, 0), engine.Number{Kind: engine.NumRoll, Value: 5}, 1)
	tb.Attack("carrion_queen", 6, 5, 5, 5)
	if pl := tb.G.Players[0]; !holds(tb, pl.InPlay, "carrion_queen") || pl.Damage != 0 {
		t.Fatalf("Isaac's souls %v, damage %d; want Carrion Queen's soul and 0 damage", tb.G.Labels(pl.InPlay), pl.Damage)
	}
}

// TestMarkerGodheadOffers2Or6: "Change the result of a dice roll to a 1
// or 6" (card godhead) with its 1 made a 2 offers 2 and 6, and a 2
// resolves as 2.
func TestMarkerGodheadOffers2Or6(t *testing.T) {
	tb := ownRoll(t, 3, seat("isaac", "godhead"), seat("cain"))
	mark(t, tb, tb.Find(0, "godhead"), engine.Number{Kind: engine.NumText, Value: 1}, 1)
	tb.Start(0, "godhead", 0)
	tb.Choose("ask.roll_of 3")
	tb.UntilChoose()
	if got := tb.Options(); !slices.Equal(got, []string{"2", "6"}) {
		t.Fatalf("options %v, want [2 6]", got)
	}
	ev := tb.Settle("2")
	var resolved []int
	for _, e := range ev {
		if e.Kind == engine.EvRollResolved {
			resolved = append(resolved, e.Amount)
		}
	}
	if !slices.Equal(resolved, []int{2}) {
		t.Fatalf("resolved rolls %v, want [2]", resolved)
	}
}

// TestMarkerSacredHeart: "When you would roll a 1, you may change the
// result to a 6" (card sacred_heart) with its 1 made a 2 and its 6 a
// 5: Isaac's attack roll of 2 on the Leech (HP 1, DC 4) may become a
// 5, which kills it.
func TestMarkerSacredHeart(t *testing.T) {
	tb := itemTable(t, items("sacred_heart"))
	heart := tb.Find(0, "sacred_heart")
	mark(t, tb, heart, engine.Number{Kind: engine.NumRoll, Value: 1}, 1)
	mark(t, tb, heart, engine.Number{Kind: engine.NumText, Value: 6}, -1)
	tb.G.ForceRolls(2)
	ev := tb.Do(engine.Intent{Player: 0, Kind: engine.IntentAttack}, "leech", "ask.yes")
	i := slices.IndexFunc(ev, func(e engine.Event) bool { return e.Kind == engine.EvRollResolved })
	if i < 0 || ev[i].Amount != 5 {
		t.Fatalf("the attack roll did not resolve as 5: %v", ev)
	}
	if !holds(tb, tb.G.Discards[engine.MonsterDeck], "leech") {
		t.Fatal("the Leech is not in the monster discard; a 5 kills it")
	}
}

// TestMarkerGreedlingLoses6: "They lose 7¢" (card greedling) with its 7
// made a 6 (6 is the most a number may become: card magic_marker):
// Cain (8¢) keeps 2¢.
func TestMarkerGreedlingLoses6(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac"}, {Character: "cain", Cents: 8}},
		Monsters: []engine.CardRef{"greedling"},
		Decks:    map[string][]engine.CardRef{"monster": {"pooter"}},
	}, Set)
	mark(t, tb, slotMonster(t, tb, 0), engine.Number{Kind: engine.NumText, Value: 7}, -1)
	tb.G.ForceRolls(6, 6) // Greedling: HP 2, DC 5 (card)
	tb.Do(engine.Intent{Player: 0, Kind: engine.IntentAttack}, "greedling", "player 2 (cain)")
	if got := tb.G.Players[1].Cents; got != 2 {
		t.Fatalf("Cain has %d¢, want 2 (8 − 6)", got)
	}
}

// TestMarkerTheHauntGains2DC: "Every other time this takes damage each
// turn, it gains +1 DC till end of turn" (card the_haunt: HP 3, DC 4,
// ATK 1) with its 1 made a 2. Isaac (ATK 1) rolls 4 and 5: two hits,
// so DC 6. His 5 then misses, and The Haunt deals him 1; his 6 kills it.
func TestMarkerTheHauntGains2DC(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac"}, {Character: "cain"}},
		Monsters: []engine.CardRef{"the_haunt"},
		Decks:    map[string][]engine.CardRef{"monster": {"pooter"}, "treasure": {"breakfast"}},
	}, Set)
	mark(t, tb, slotMonster(t, tb, 0), theHauntDC, 1)
	tb.Attack("the_haunt", 4, 5, 5, 6)
	if pl := tb.G.Players[0]; pl.Damage != 1 || !holds(tb, pl.InPlay, "the_haunt") {
		t.Fatalf("Isaac's damage %d, souls %v; want 1 damage (the 2nd 5 misses DC 6) and The Haunt's soul", pl.Damage, tb.G.Labels(pl.InPlay))
	}
}

// TestMarkerNumbersInWords: a number the card writes in words is no
// number Magic Marker may change (ADR 046): "an additional" (additional,
// engine.Unprinted), "a counter", "any number of times" (anyNumber).
// Each card lists only the numbers its text prints.
func TestMarkerNumbersInWords(t *testing.T) {
	for _, tc := range []struct {
		card engine.CardDef
		want []engine.Number
	}{
		{bellyButton, nil},
		{theresOptions, nil},
		{championBelt, []engine.Number{{Kind: engine.NumStat, Value: 1, Stat: engine.StatPlayerATK}}},
		{polydactyly, []engine.Number{{Kind: engine.NumStat, Value: 1, Stat: engine.StatPlayerATK}}},
		{shopUpgrade, []engine.Number{{Kind: engine.NumText, Value: 2}}},
		{xlFloor, []engine.Number{{Kind: engine.NumText, Value: 1}}},
		{weNeedToGoDeeper, nil},
		{techX, []engine.Number{{Kind: engine.NumText, Value: 3}}},
		{bumBo, []engine.Number{{Kind: engine.NumStat, Value: 2, Stat: engine.StatAttackRoll}, {Kind: engine.NumStat, Value: 1, Stat: engine.StatPlayerATK}}},
	} {
		if got := engine.CardNumbers(tc.card); !slices.Equal(got, tc.want) {
			t.Errorf("%s: CardNumbers = %+v, want %+v", tc.card.Ref, got, tc.want)
		}
	}
}

// TestMarkerNumbersInClosures: a number of a block that cardkit.ForRoller
// or cardkit.OneOnTop runs in its closure is listed, as the text prints
// it (ADR 046, 32.10). Sources: each card's text: "rolls a ❶, they gain
// 1¢" (holy_dip), "rolls a ➁, they take 2 damage" (cursed_horf), "Look
// at the top 5 … Put 1 on top" (xviii_the_moon), "5-6: Discard 1 loot
// card" (pills).
func TestMarkerNumbersInClosures(t *testing.T) {
	roll := func(n int) engine.Number { return engine.Number{Kind: engine.NumRoll, Value: n} }
	for _, tc := range []struct {
		card engine.CardDef
		want []engine.Number
	}{
		{holySquirt, []engine.Number{roll(5), {Kind: engine.NumLoot, Value: 1}}},
		{holyKeeperHead, []engine.Number{roll(4), {Kind: engine.NumCents, Value: 2}}},
		{cursedKeeperHead, []engine.Number{roll(1), {Kind: engine.NumText, Value: 2}}},
		{cursedPsyHorf, []engine.Number{{Kind: engine.NumDamage, Value: 1}}},
		{holyDip, []engine.Number{roll(1), {Kind: engine.NumCents, Value: 1}}},
		{cursedHorf, []engine.Number{roll(2), {Kind: engine.NumDamage, Value: 2}}},
		{xviiiTheMoon, []engine.Number{{Kind: engine.NumText, Value: 5}, {Kind: engine.NumText, Value: 1}}},
	} {
		if got := engine.CardNumbers(tc.card); !slices.Equal(got, tc.want) {
			t.Errorf("%s: CardNumbers = %+v, want %+v", tc.card.Ref, got, tc.want)
		}
	}
	if got := engine.CardNumbers(pills); !slices.Contains(got, engine.Number{Kind: engine.NumText, Value: 1}) {
		t.Errorf("pills: CardNumbers = %+v, want the 1 of \"Discard 1 loot card\"", got)
	}
}

// TestMarkerTheMoonPuts2OnTop: "Look at the top 5 cards of the loot
// deck. Put 1 on top and the rest on the bottom" (card xviii_the_moon)
// with its 1 made a 2: Isaac keeps A Dime, then Pills!, on top; the
// other 3 go to the bottom (cardkit.OneOnTop; the first pick ends on
// top).
func TestMarkerTheMoonPuts2OnTop(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Hand: []engine.CardRef{"xviii_the_moon"}}, seat("cain")},
		Monsters: []engine.CardRef{"fly", "leech"},
		Decks:    map[string][]engine.CardRef{"loot": {"a_penny", "bomb", "a_dime", "pills", "dagaz"}},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "xviii_the_moon")}}); err != nil {
		t.Fatal(err)
	}
	mark(t, tb, tb.G.Stack[len(tb.G.Stack)-1].Source, engine.Number{Kind: engine.NumText, Value: 1}, 1)
	tb.Settle("a_dime", "pills")
	top := tb.G.DeckTop(engine.LootDeck, 2)
	if len(top) != 2 || tb.G.Object(top[0]).Card != "a_dime" || tb.G.Object(top[1]).Card != "pills" {
		t.Fatalf("loot deck top %v, want [a_dime pills]", tb.G.Labels(top))
	}
	bottom := tb.G.Decks[engine.LootDeck][:3] // the deck's bottom comes first
	for _, ref := range []engine.CardRef{"a_penny", "bomb", "dagaz"} {
		if !holds(tb, bottom, ref) {
			t.Errorf("loot deck bottom %v, want a_penny, bomb and dagaz", tb.G.Labels(bottom))
		}
	}
}

// TestMarkerXLFloorExpandsBy2AttacksOnce: "Expand monster slots by 1.
// The active player may attack an additional time this turn" (card
// xl_floor) with its 1 made a 2 while its ability waits on the stack:
// the slots grow by 2, and Isaac may attack once more, not twice: "an
// additional time" prints no number (engine.Unprinted, ADR 046 item 15).
func TestMarkerXLFloorExpandsBy2AttacksOnce(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac"}, seat("cain")},
		Monsters: []engine.CardRef{"fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"xl_floor", "pooter", "leech"}},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	choices := []string{"ask.deck.monster", tb.G.Plain(engine.SlotOption(1, "fly"))}
	onStack := func() bool {
		return len(tb.G.Stack) > 0 && tb.G.Object(tb.G.Stack[len(tb.G.Stack)-1].Source).Card == "xl_floor"
	}
	for range 50 {
		if onStack() {
			break
		}
		tb.ThrowPending()
		switch w := tb.G.Prompt(); {
		case w.Kind == engine.PromptChoose && len(choices) > 0:
			tb.Choose(choices[0])
			choices = choices[1:]
		case w.Kind == engine.PromptPriority:
			tb.Pass(int(w.Player))
		default:
			t.Fatalf("the game waits for %+v", w)
		}
	}
	if !onStack() {
		t.Fatalf("XL Floor's ability is not on the stack: %+v", tb.G.Stack)
	}
	mark(t, tb, tb.G.Stack[len(tb.G.Stack)-1].Source, engine.Number{Kind: engine.NumText, Value: 1}, 1)
	tb.Settle()
	if n := len(tb.G.Monsters); n != 3 {
		t.Fatalf("%d monster slots, want 3 (1 + 2)", n)
	}
	// The reveal spent the turn's attack; "an additional time" is one.
	if got := tb.G.View(engine.Viewer{Kind: engine.ViewSpectator}).Players[0].Attacks; got != 1 {
		t.Fatalf("Isaac may attack %d more times, want 1", got)
	}
}
