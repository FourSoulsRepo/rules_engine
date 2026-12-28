package cards

import (
	"errors"
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// owed is what the view says the turn owes, as a spectator sees it: the
// duty is public (37.26).
func owed(g *engine.Game) *engine.OwedView {
	return g.View(engine.Viewer{Kind: engine.ViewSpectator}).Owed
}

// endRefused is the rule that refuses the end of the turn, or "".
func endRefused(g *engine.Game) string {
	c := g.Snapshot()
	_, err := c.Apply(engine.Intent{Player: c.Turn.Active, Kind: engine.IntentEndTurn})
	if r, ok := errors.AsType[*engine.RuleError](err); ok {
		return r.Rule
	}
	return ""
}

// TestOwedViewIsWhatTheEngineEnforces plays seeded games with every set
// and compares, at each state the turn could end: the view owes an
// attack exactly when a forced attack refuses the end of the turn
// (R-ATK-03; "if able", R-ABIL-12), and a turn with no duty sends none.
func TestOwedViewIsWhatTheEngineEnforces(t *testing.T) {
	due, idle := 0, 0
	for i := range 4 * benchGames {
		_, err := playBench(benchSetup(i), benchSteps, func(g *engine.Game, _ engine.Intent) error {
			o := owed(g)
			w := g.Prompt()
			if w.Kind != engine.PromptPriority || w.Player != g.Turn.Active || g.Turn.Step != engine.StepAction ||
				g.Turn.EndDeclared || g.Attack.On || g.Purchase.On || len(g.Stack) > 0 {
				return nil
			}
			rule := endRefused(g)
			forced := rule == "R-ATK-03" || rule == "R-KRAMPUS-13"
			says := o != nil && (len(o.Targets) > 0 || o.Left > 0 || o.Random)
			if says != forced {
				t.Errorf("game %d turn %d: the view owes %+v, the end of the turn is refused by %q", i, g.Turn.Number, o, rule)
			}
			if forced {
				due++
			} else if o != nil {
				idle++
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if due == 0 {
		t.Error("no game owed an attack; the test compared nothing")
	}
	t.Logf("%d states owed an attack, %d had a duty that could not be met", due, idle)
}

// Monster Manual: "The active player must attack that monster this turn
// if able." Stoney "can't be attacked", so nothing is owed on it; the
// view says so with an empty duty, not with none (37.26).
func TestOwedViewSkipsAMonsterThatCantBeAttacked(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{enginetest.Seat("isaac", "monster_manual"), enginetest.Seat("cain"), enginetest.Seat("samson")},
		Monsters: []engine.CardRef{"stoney", "fly"},
	}, Sets()...)
	if o := owed(tb.G); o != nil {
		t.Fatalf("no duty yet, the view owes %+v", o)
	}
	tb.Activate(0, "monster_manual", 0, "stoney")
	if o := owed(tb.G); o == nil || len(o.Targets) > 0 || o.Left > 0 || o.Deck || o.Random {
		t.Errorf("the view owes %+v, want an empty duty", o)
	}
}

// The same card on the Fly: it is owed until the attack goes there, and
// while its target is picked; with no attack left it is not ("if able",
// R-ABIL-12).
func TestOwedViewWhileTheAttackIsMade(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{enginetest.Seat("isaac", "monster_manual"), enginetest.Seat("cain"), enginetest.Seat("samson")},
		Monsters: []engine.CardRef{"fatty", "fly"},
	}, Sets()...)
	fly, _ := tb.G.Monsters[1].TopOf()
	tb.Activate(0, "monster_manual", 0, "fly")
	want := func(when string) {
		t.Helper()
		if o := owed(tb.G); o == nil || !slices.Equal(o.Targets, []engine.ObjectID{fly}) {
			t.Errorf("%s: the view owes %+v, want the Fly (%d)", when, o, fly)
		}
	}
	want("before the attack")
	none := tb.G.Snapshot()
	none.Turn.Attacks = 0
	if o := owed(none); o == nil || len(o.Targets) > 0 {
		t.Errorf("with no attack left the view owes %+v, want an empty duty", o)
	}
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	want("declared, no target yet")
	if _, err := tb.G.Settle(); err == nil {
		t.Fatal("no target was asked")
	}
	want("picking the target")
	tb.Choose("fly")
	if o := owed(tb.G); o != nil {
		t.Errorf("the attack is on the Fly; the view still owes %+v", o)
	}
}
