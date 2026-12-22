package fsp2

import (
	"reflect"
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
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
