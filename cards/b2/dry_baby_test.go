package b2

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// shieldIsaac gives Isaac a "prevent the next 1 damage" shield from
// card, as The Poop's ↷ makes.
func shieldIsaac(tb *enginetest.Table, card engine.CardRef) {
	tb.G.Shields = append(tb.G.Shields, engine.Shield{
		Target: engine.Target{Player: 0, IsPlayer: true}, Amount: 1, Source: tb.Find(0, card),
	})
}

// playOnIsaac plays loot card on Isaac and stops at the damage order
// question; it fails if none is asked.
func playOnIsaac(t *testing.T, tb *enginetest.Table, card engine.CardRef) {
	t.Helper()
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, card)}}); err != nil {
		t.Fatal(err)
	}
	if _, err := tb.G.Settle("player 1 (isaac)"); err == nil {
		t.Fatal("no order was asked")
	}
	if w := tb.G.Prompt(); w.Purpose != engine.ChooseDamageOrder || w.Player != 0 {
		t.Fatalf("prompt %+v; want Isaac's damage order (R-ABIL-33)", w)
	}
}

// outcome is what option card of the open damage order gives.
func outcome(t *testing.T, tb *enginetest.Table, card engine.CardRef) *engine.OutcomeView {
	t.Helper()
	i := slices.Index(tb.Options(), string(card))
	if i < 0 {
		t.Fatalf("%s is not an option of %v", card, tb.Options())
	}
	return tb.G.View(engine.Viewer{Kind: engine.ViewPlayer, Player: 0}).Options[i].Outcome
}

// Dry Baby and a shield both replace damage Isaac would take (R-ABIL-29,
// R-ABIL-30): he picks their order (R-ABIL-33, 19.286). Gold Bomb!!
// deals 3 (card text). Dry Baby first: 3 is reduced to 1, the shield
// prevents 1, 0 taken. Shield first: 3 − 1 = 2, Dry Baby reduces it to
// 1. Each option says the damage it leads to.
func TestDryBabyShieldOrder(t *testing.T) {
	for _, tc := range []struct {
		first engine.CardRef
		taken int
	}{
		{"dry_baby", 0},
		{"the_poop", 1},
	} {
		tb := itemTable(t, items("dry_baby", "the_poop", "breakfast"), "gold_bomb")
		shieldIsaac(tb, "the_poop")
		playOnIsaac(t, tb, "gold_bomb")
		for _, o := range []struct {
			card  engine.CardRef
			taken int
		}{{"dry_baby", 0}, {"the_poop", 1}} {
			if v := outcome(t, tb, o.card); v == nil || v.Damage == nil || *v.Damage != o.taken {
				t.Errorf("%s first: outcome %+v, want %d damage", o.card, v, o.taken)
			}
		}
		tb.Choose(string(tc.first))
		tb.Settle()
		if got := tb.G.Players[0].Damage; got != tc.taken {
			t.Errorf("%s first: Isaac took %d, want %d", tc.first, got, tc.taken)
		}
		if len(tb.G.Shields) != 0 {
			t.Errorf("%s first: shields left %+v; the shield is used either way", tc.first, tb.G.Shields)
		}
	}
}

// Dry Baby and The Dead Cat (9 counters) on 3 damage (Gold Bomb!!).
// Cat first: "remove that many counters and prevent that much damage"
// removes 3 and prevents all; Dry Baby then has nothing to reduce. Dry
// Baby first: 3 becomes 1; the Cat removes 1 and prevents it.
func TestDryBabyDeadCatOrder(t *testing.T) {
	for _, tc := range []struct {
		first    engine.CardRef
		counters int
		unused   []engine.CardRef
	}{
		{"the_dead_cat", 6, []engine.CardRef{"dry_baby"}},
		{"dry_baby", 8, nil},
	} {
		tb := enginetest.NewSetup(t, engine.SituationSetup{
			Players: []engine.SituationPlayer{
				{
					Character: "isaac", Items: items("dry_baby", "the_dead_cat", "breakfast"), Hand: items("gold_bomb"),
					Counters: []engine.SituationCounter{{Card: "the_dead_cat", Count: 9}}, // "starts with 9 counters"
				},
				seat("cain"),
			},
		}, Set)
		playOnIsaac(t, tb, "gold_bomb")
		v := outcome(t, tb, tc.first)
		if v == nil || v.Damage == nil || *v.Damage != 0 || !slices.Equal(v.Unused, tc.unused) {
			t.Errorf("%s first: outcome %+v, want 0 damage, unused %v", tc.first, v, tc.unused)
		}
		if got := tb.G.Object(tb.Find(0, "the_dead_cat")).AnyCounters(); got != 9 {
			t.Errorf("the preview removed counters: %d left", got)
		}
		tb.Choose(string(tc.first))
		tb.Settle()
		if got := tb.G.Players[0].Damage; got != 0 {
			t.Errorf("%s first: Isaac took %d, want 0", tc.first, got)
		}
		if got := tb.G.Object(tb.Find(0, "the_dead_cat")).AnyCounters(); got != tc.counters {
			t.Errorf("%s first: %d counters left, want %d", tc.first, got, tc.counters)
		}
	}
}

// Bomb! deals 1 (card text): Dry Baby leaves 1 as 1, so only the shield
// changes it and no order is asked (R-ABIL-33 needs several effects).
func TestDryBabyShieldOneDamage(t *testing.T) {
	tb := itemTable(t, items("dry_baby", "the_poop", "breakfast"), "bomb")
	shieldIsaac(tb, "the_poop")
	tb.Play(0, "bomb", "player 1 (isaac)")
	if got := tb.G.Players[0].Damage; got != 0 {
		t.Errorf("Isaac took %d, want 0: the shield prevents the 1", got)
	}
}
