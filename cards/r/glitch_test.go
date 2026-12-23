package r

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// TestGlitchStaysEternalAndGainsAtTurnEnd reads engine state no situation
// check says: Glitch stays eternal with a gained ability (S-YUG), and the
// ability gained as the turn ends. The steal is in
// testdata/situations/glitch/.
func TestGlitchStaysEternalAndGainsAtTurnEnd(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "cain", Cents: 5}, seat("the_capricious", "glitch")},
		Shop:    []engine.CardRef{"jawbone", "spoon_bender"},
	})
	tb.EndTurn("jawbone") // his turn starts: Glitch gains the Jawbone's ↷
	if !tb.G.Eternal(tb.Find(1, "glitch")) {
		t.Error("it stays eternal (S-YUG)")
	}
	tb.EndTurn("spoon_bender")
	if tb.G.Object(tb.Find(1, "glitch")).Gained() != "spoon_bender" {
		t.Error("as his turn ends it gains the Spoon Bender's abilities till his next turn")
	}
}

// glitchKey is the question of both Glitch abilities.
const glitchKey = "card.glitch.gain_the_abilities_of_which"

// passWhile passes priority while the prompt is priority and keep holds.
func passWhile(t *testing.T, g *engine.Game, keep func() bool) {
	t.Helper()
	for range 100 {
		if w := g.Prompt(); w.Kind != engine.PromptPriority || !keep() {
			return
		}
		if _, err := g.Apply(engine.Intent{Player: g.Prompt().Player, Kind: engine.IntentPass}); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("priority never moved on")
}

// askedOffTheStack fails unless Glitch's question is open for player p
// in step s with no stack item, no waiting trigger and no priority:
// "as" is a replacement, nobody can respond (S-DCR #55, R-ABIL-41).
func askedOffTheStack(t *testing.T, g *engine.Game, p engine.PlayerID, s engine.Step) {
	t.Helper()
	w := g.Prompt()
	if w.Kind != engine.PromptChoose || w.Player != p || w.Text.Key.String() != glitchKey {
		t.Fatalf("want Glitch's question for player %d, prompt %+v", p, w)
	}
	if g.Turn.Step != s || len(g.Stack) != 0 || len(g.PendingTriggers) != 0 || g.Priority.Open {
		t.Fatalf("Glitch's question: step %d (want %d), stack %d, pending %d, priority %v; want no stack and no priority (S-DCR #55)",
			g.Turn.Step, s, len(g.Stack), len(g.PendingTriggers), g.Priority.Open)
	}
}

// TestGlitchAsTurnStartsOffTheStack: "as each turn starts" comes after
// recharging, before start-of-turn triggers like Purple Heart's (S-DCR
// #52), and nobody gets priority before it (S-DCR #55).
func TestGlitchAsTurnStartsOffTheStack(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "cain"}, {Character: "the_capricious", Items: []engine.CardRef{"glitch", "purple_heart", "book_of_sin"}, Deactivated: []engine.CardRef{"book_of_sin"}}},
		Shop:    []engine.CardRef{"jawbone", "spoon_bender"},
	})
	g := tb.G
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentEndTurn}); err != nil {
		t.Fatal(err)
	}
	passWhile(t, g, func() bool { return g.Turn.Active == 0 })
	askedOffTheStack(t, g, 1, engine.StepStartTriggers)
	if !g.Object(tb.Find(1, "book_of_sin")).Charged {
		t.Error("the recharge comes before \"as your turn starts\" (S-DCR #52)")
	}
	tb.Choose("jawbone")
	if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 1 || len(g.Stack) != 1 || g.Stack[0].Card != "purple_heart" {
		t.Fatalf("after the choice Purple Heart's trigger goes on the stack and the active player gets priority (S-DCR #52); prompt %+v, stack %d", w, len(g.Stack))
	}
}

// TestGlitchAsTurnEndsOffTheStack: "as your turn ends" comes before the
// end-of-turn triggers, with no priority before it (S-DCR #52, #55).
func TestGlitchAsTurnEndsOffTheStack(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "cain"}, {Character: "the_capricious", Items: []engine.CardRef{"glitch", "edens_blessing"}}},
		Active:  1,
		Shop:    []engine.CardRef{"jawbone", "spoon_bender"},
	})
	g := tb.G
	if _, err := g.Apply(engine.Intent{Player: 1, Kind: engine.IntentEndTurn}); err != nil {
		t.Fatal(err)
	}
	passWhile(t, g, func() bool { return g.Turn.Step == engine.StepAction })
	askedOffTheStack(t, g, 1, engine.StepEndTriggers)
	tb.Choose("jawbone")
	if w := g.Prompt(); w.Kind != engine.PromptPriority || len(g.Stack) != 1 || g.Stack[0].Card != "edens_blessing" {
		t.Fatalf("after the choice Eden's Blessing's trigger goes on the stack (S-DCR #52); prompt %+v, stack %d", w, len(g.Stack))
	}
}

// TestGlitchAsQuestionSurvivesALoad: a game saved while the "as" question
// waits loads and goes on the same: the answer gains the item, then the
// start-of-turn triggers trigger (R-ABIL-41).
func TestGlitchAsQuestionSurvivesALoad(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "cain"}, {Character: "the_capricious", Items: []engine.CardRef{"glitch", "purple_heart"}}},
		Shop:    []engine.CardRef{"jawbone", "spoon_bender"},
	})
	g := tb.G
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentEndTurn}); err != nil {
		t.Fatal(err)
	}
	passWhile(t, g, func() bool { return g.Turn.Active == 0 })
	askedOffTheStack(t, g, 1, engine.StepStartTriggers)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := engine.Load(data, sets...)
	if err != nil {
		t.Fatal(err)
	}
	askedOffTheStack(t, loaded, 1, engine.StepStartTriggers)
	if _, err := loaded.Apply(engine.Intent{Player: 1, Kind: engine.IntentChoose, Choice: loaded.OptionIndex("jawbone")}); err != nil {
		t.Fatal(err)
	}
	glitch := tb.Find(1, "glitch")
	if loaded.Object(glitch).Gained() != "jawbone" || len(loaded.Stack) != 1 || loaded.Stack[0].Card != "purple_heart" {
		t.Fatalf("loaded: gained %q, stack %d; want the Jawbone and Purple Heart's trigger", loaded.Object(glitch).Gained(), len(loaded.Stack))
	}
}
