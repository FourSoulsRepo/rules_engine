package fsp2

import (
	"reflect"
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// A card question and its options name a printed number as it reads now
// (32.11): as printed, or as Magic Marker changed it (card magic_marker,
// ADR 046), here with Game.MarkNumber, as its effect does. Gimpy's
// marked option: TestMarkedGimpyGains3ATK.

// untilQuestion throws and passes until a question opens.
func untilQuestion(tb *enginetest.Table) {
	tb.T.Helper()
	for range 200 {
		tb.ThrowPending()
		w := tb.G.Prompt()
		switch w.Kind {
		case engine.PromptChoose:
			return
		case engine.PromptPriority:
			tb.Pass(int(w.Player))
		default:
			tb.T.Fatalf("no question, the game waits for %+v", w)
		}
	}
	tb.T.Fatal("no question opened")
}

// TestMarkedIsaacAsks2Damage: "This deals 1 damage to that player"
// (card isaac_fsp2) made a 2: the question says 2.
func TestMarkedIsaacAsks2Damage(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac"), seat("cain")},
		Monsters: []engine.CardRef{"isaac_fsp2"},
	})
	boss := monsterIn(t, tb.G, 0)
	mark(t, tb.G, boss, engine.Number{Kind: engine.NumDamage, Value: 1}, 1)
	tb.G.DealDamageTo(engine.Target{Object: boss}, 1, 0, 0)
	untilQuestion(tb)
	want := isaacFsp2ThisDealsN.Msg(engine.N("n", 2))
	if got := tb.G.Prompt().Text; !reflect.DeepEqual(got, want) {
		t.Fatalf("question %s %+v, want %s %+v", got.Key, got.Args, want.Key, want.Args)
	}
}

// TestMarkedPHDOffers2: "add or subtract 1" (card phd) made a 2: the
// options are +2, -2 and no.
func TestMarkedPHDOffers2(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{seat("isaac", "phd"), seat("cain")},
		Stack:   []engine.SituationStack{{DiceRoll: 3, Owner: 0}},
	})
	mark(t, tb.G, tb.Find(0, "phd"), engine.Number{Kind: engine.NumText, Value: 1}, 1)
	untilQuestion(tb)
	if got, want := tb.Options(), []string{"card.phd.plus_n 2", "card.phd.minus_n 2", "ask.no"}; !slices.Equal(got, want) {
		t.Fatalf("options %v, want %v", got, want)
	}
}

// wizAsks: Isaac with The Wiz kills the Fly with a 3 (DC 2 +1 on his
// turn, HP 1: cards fly, the_wiz), with The Wiz's "deal 1 damage"
// marked by delta; it asks the question, then Gurdy takes the damage.
func wizAsks(t *testing.T, delta int) (*enginetest.Table, engine.Msg) {
	t.Helper()
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac", "the_wiz"), seat("cain")},
		Monsters: []engine.CardRef{"fly", "gurdy"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
		Rolls:    []int{3},
	})
	if delta != 0 {
		mark(t, tb.G, tb.Find(0, "the_wiz"), engine.Number{Kind: engine.NumDamage, Value: 1}, delta)
	}
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	untilQuestion(tb)
	tb.Choose("fly")
	untilQuestion(tb)
	q := tb.G.Prompt().Text
	tb.Settle("gurdy")
	return tb, q
}

// TestMarkedTheWizAsks2Damage: "deal 1 damage to another monster or
// player" (card the_wiz) made a 2: the question says 2, and Gurdy
// takes 2 (cardkit.DamageAnotherThanEvent, 32.13).
func TestMarkedTheWizAsks2Damage(t *testing.T) {
	tb, q := wizAsks(t, 1)
	if want := cardkit.AskDealNDamageTo.Msg(engine.N("n", 2)); !reflect.DeepEqual(q, want) {
		t.Fatalf("question %s %+v, want %s %+v", q.Key, q.Args, want.Key, want.Args)
	}
	if got := tb.G.Object(monsterIn(t, tb.G, 1)).Damage(); got != 2 {
		t.Errorf("Gurdy has %d damage, want 2", got)
	}
}

// TestTheWizAsks1Damage: unmarked, the question says 1 (card the_wiz),
// and Gurdy takes 1.
func TestTheWizAsks1Damage(t *testing.T) {
	tb, q := wizAsks(t, 0)
	if want := cardkit.AskDealNDamageTo.Msg(engine.N("n", 1)); !reflect.DeepEqual(q, want) {
		t.Fatalf("question %s %+v, want %s %+v", q.Key, q.Args, want.Key, want.Args)
	}
	if got := tb.G.Object(monsterIn(t, tb.G, 1)).Damage(); got != 1 {
		t.Errorf("Gurdy has %d damage, want 1", got)
	}
}
