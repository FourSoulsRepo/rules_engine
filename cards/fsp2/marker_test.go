package fsp2

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// Magic Marker (an r card) can't be played in this set's tables, so
// these tests put its change on the card with MarkNumber, as its effect
// does: "Change a number in the effect text of a card in play or loot
// being played by 1 till end of turn" (card magic_marker, ADR 046).

// mark changes the printed number n of id by delta and fails if the
// change is not made.
func mark(tb interface {
	Helper()
	Fatalf(string, ...any)
}, g *engine.Game, id engine.ObjectID, n engine.Number, delta int,
) {
	tb.Helper()
	g.MarkNumber(id, n, delta)
	if got := g.NumberNow(id, n); got != n.Value+delta {
		tb.Fatalf("%s %+v marked by %d reads %d", g.Object(id).Card, n, delta, got)
	}
}

// monsterIn is the top monster of slot i.
func monsterIn(t *testing.T, g *engine.Game, i int) engine.ObjectID {
	t.Helper()
	id, ok := g.Monsters[i].TopOf()
	if !ok {
		t.Fatalf("slot %d is empty", i+1)
	}
	return id
}

// TestMarkedBonyGains3ATK: Bony's "+2 ATK" marked to 3 (thisGains). Isaac
// (4 HP with Lard) misses twice with 1s: 1 damage, then Bony's 1 ATK
// +3 = 4. Source: card bony ("Each time … rolls an attack roll of 1,
// this gains +2 ATK"), card lard (+2 HP), card magic_marker.
func TestMarkedBonyGains3ATK(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Items: items("lard", "lard")}, seat("cain")},
		Monsters: []engine.CardRef{"bony", "fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
	})
	bony := monsterIn(t, tb.G, 0)
	mark(t, tb.G, bony, engine.Number{Kind: engine.NumStat, Value: 2, Stat: engine.StatMonsterATK}, 1)
	tb.G.ForceRolls(1, 1, 3, 3)
	lard := "lard: Each time you take damage, discard a loot card."
	tb.Do(attackIntent(tb), "bony", lard, lard)
	// Two Lards: 6 HP; 1 + 4 damage leave 1 (card lard, card bony).
	if got := tb.G.PlayerHP(0); got != 1 {
		t.Errorf("Isaac has %d HP left, want 1 (1 + 4 damage of 6)", got)
	}
}

// TestMarkedSuckerDeals2: Sucker's "deals 1 damage to each player"
// marked to 2 (eachPlayerTakes). Source: card sucker, card magic_marker.
func TestMarkedSuckerDeals2(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Items: items("lard")}, {Character: "cain", Items: items("lard")}},
		Monsters: []engine.CardRef{"sucker", "fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
	})
	mark(t, tb.G, monsterIn(t, tb.G, 0), engine.Number{Kind: engine.NumDamage, Value: 1}, 1)
	tb.Attack("sucker", 6)
	for p := range 2 {
		if got := tb.G.Players[p].Damage; got != 2 {
			t.Errorf("player %d took %d damage, want 2", p+1, got)
		}
	}
}

// TestMarkedAnsuzLooksAt5: Ansuz's "top 4" marked to 5 (reorderADeck):
// the order question has 5 cards. The marker goes on the loot being
// played, on the stack. Source: card ansuz, card magic_marker ("a card
// in play or loot being played").
func TestMarkedAnsuzLooksAt5(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Hand: []engine.CardRef{"ansuz"}}, seat("cain")},
		Monsters: []engine.CardRef{"fly", "leech"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip", "fatty", "trite", "leech", "fly"}},
	})
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "ansuz")}}); err != nil {
		t.Fatal(err)
	}
	mark(t, tb.G, tb.G.Stack[len(tb.G.Stack)-1].Source, engine.Number{Kind: engine.NumText, Value: 4}, 1)
	tb.Settle("ask.deck.monster", "dip", "fly", "leech", "trite", "fatty")
	top := tb.G.DeckTop(engine.MonsterDeck, 5)
	want := []engine.CardRef{"dip", "fly", "leech", "trite", "fatty"}
	for i, id := range top {
		if got := tb.G.Object(id).Card; got != want[i] {
			t.Fatalf("deck top %d is %s, want %s (all 5 in Isaac's order)", i+1, got, want[i])
		}
	}
}

// TestMarkedInfestationDiscards2: Infestation's "discard 1 loot card"
// marked to 2 (discard). Guppy loots 2 with Bomb! in hand, then
// discards 2 of the 3. Source: card infestation, card magic_marker.
func TestMarkedInfestationDiscards2(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "guppy", Items: items("infestation"), Hand: []engine.CardRef{"bomb"}}, seat("cain")},
		Decks:   map[string][]engine.CardRef{"loot": {"a_penny", "two_cents"}},
	})
	mark(t, tb.G, tb.Find(0, "infestation"), engine.Number{Kind: engine.NumText, Value: 1}, 1)
	tb.Activate(0, "infestation", 0, "bomb", "a_penny")
	hand := tb.G.Players[0].Hand
	if len(hand) != 1 || tb.G.Object(hand[0]).Card != "two_cents" {
		t.Errorf("hand = %v, want only Two Cents (loot 2, then discard 2)", tb.G.Labels(hand))
	}
}

// TestMarkedSwarmerExpandsBy3: Swarmer's "expand monster slots by 2"
// marked to 3 (expandSlots): 2 slots become 5. Source: card swarmer,
// card magic_marker.
func TestMarkedSwarmerExpandsBy3(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac"), seat("cain")},
		Monsters: []engine.CardRef{"swarmer", "fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"leech", "trite", "spider", "dip", "fatty"}, "treasure": {"breakfast"}},
	})
	mark(t, tb.G, monsterIn(t, tb.G, 0), engine.Number{Kind: engine.NumText, Value: 2}, 1)
	tb.Attack("swarmer", 6, 6, 6, 6)
	if got := len(tb.G.Monsters); got != 5 {
		t.Errorf("%d monster slots, want 5 (2, expanded by 3)", got)
	}
}

// TestMarkedCursedEyeOn5: Cursed Eye's "attack rolls of 6" marked to 5:
// Isaac (1 ATK) hits Monstro (4 HP) with a 5 for 1 + 3 and kills it.
// Source: card cursed_eye, card monstro, card magic_marker.
func TestMarkedCursedEyeOn5(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Items: items("cursed_eye")}, seat("cain")},
		Monsters: []engine.CardRef{"monstro", "fatty"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
	})
	mark(t, tb.G, tb.Find(0, "cursed_eye"), engine.Number{Kind: engine.NumRoll, Value: 6}, -1)
	tb.Attack("monstro", 5)
	if got := tb.G.Object(monsterIn(t, tb.G, 0)).Card; got != "dip" {
		t.Errorf("slot 1 holds %s, want dip after Monstro died", got)
	}
}

// TestMarkedGimpyGains3ATK: Gimpy's "Gain +2 ATK" marked to 3: Isaac's
// 1 ATK becomes 4. Source: card gimpy, card isaac, card magic_marker.
func TestMarkedGimpyGains3ATK(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "isaac", Items: items("gimpy")}, seat("cain")},
	})
	mark(t, tb.G, tb.Find(0, "gimpy"), gimpyATKNumber, 1)
	tb.G.DealDamageTo(engine.Target{Player: 0, IsPlayer: true}, 1, 1, 0)
	tb.UntilChoose()
	tb.Settle("card.gimpy.atk_n 3") // the option reads the marked 3 (32.11)
	if got := tb.G.PlayerATK(0); got != 4 {
		t.Errorf("Isaac's ATK is %d, want 4 (1 + 3)", got)
	}
}

// TestTelepathyPrintsNoRoll: "roll- You may change the result … to this
// result" prints no number, so Magic Marker has none to change.
// Source: card telepathy_for_dummies.
func TestTelepathyPrintsNoRoll(t *testing.T) {
	if ns := engine.CardNumbers(telepathyForDummies); len(ns) != 0 {
		t.Errorf("CardNumbers = %+v, want none", ns)
	}
}

// TestBagOTrashAdditionalIsNoNumber: "Pay 3¢: Play an additional loot
// card this turn" (card bag_o_trash) prints no 1 there: the numbers
// Magic Marker may change are the costs 3, 4 and 6, "Loot 1" and "Deal
// 1 damage".
func TestBagOTrashAdditionalIsNoNumber(t *testing.T) {
	want := []engine.Number{
		{Kind: engine.NumText, Value: 3},
		{Kind: engine.NumText, Value: 4},
		{Kind: engine.NumLoot, Value: 1},
		{Kind: engine.NumText, Value: 6},
		{Kind: engine.NumDamage, Value: 1},
	}
	if got := engine.CardNumbers(bagOTrash); !slices.Equal(got, want) {
		t.Errorf("CardNumbers = %+v, want %+v", got, want)
	}
}
