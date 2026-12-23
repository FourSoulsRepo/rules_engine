package cards

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// A dice-value question names whose roll its dice are for (19.301):
// everyone sees the roller's own dice look (roadmap V-19), so the
// prompt's roller is the player who rolled, not the chooser.

// rollerSeen is the prompt's roller as every viewer sees it; it fails
// when two viewers differ, or when the state holds it (view only).
func rollerSeen(tb *enginetest.Table) *engine.PlayerID {
	tb.T.Helper()
	if tb.G.Prompt().Kind != engine.PromptChoose {
		tb.T.Fatalf("no choose prompt: %+v", tb.G.Prompt())
	}
	if tb.G.Waiting.Roller != nil {
		tb.T.Errorf("the state holds roller %d; only the view sets it", *tb.G.Waiting.Roller)
	}
	var first *engine.PlayerID
	for i, v := range []engine.Viewer{{Kind: engine.ViewSpectator}, {Kind: engine.ViewPlayer, Player: 0}, {Kind: engine.ViewPlayer, Player: 1}} {
		got := tb.G.View(v).Waiting.Roller
		if i == 0 {
			first = got
		} else if (got == nil) != (first == nil) || (got != nil && *got != *first) {
			tb.T.Errorf("viewer %+v sees roller %v, the spectator %v", v, got, first)
		}
	}
	return first
}

func wantRoller(t *testing.T, got *engine.PlayerID, want engine.PlayerID) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("roller = %v, want seat %d", got, want)
	}
}

// otherRoll is Isaac (seat 0) with priority on Cain's (seat 1) roll of
// 2, with the given hand and items.
func otherRoll(t *testing.T, hand, items []engine.CardRef) *enginetest.Table {
	t.Helper()
	isaac := 0
	return viewTable(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Hand: hand, Items: items}, {Character: "cain"}},
		Active:   0,
		Stack:    []engine.SituationStack{{DiceRoll: 2, Owner: 1}},
		Priority: &isaac,
	})
}

// I. The Magician: "Change the result of a dice roll to a number of
// your choosing." Isaac plays it on Cain's roll: the 1–6 are Cain's
// dice (V-19), though Isaac chooses.
func TestMagicianDiceAreTheRollers(t *testing.T) {
	tb := otherRoll(t, []engine.CardRef{"i_the_magician"}, nil)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "i_the_magician")}}); err != nil {
		t.Fatal(err)
	}
	tb.Choose("ask.roll_of 2")
	tb.UntilChoose()
	if w := tb.G.Prompt(); w.Player != 0 {
		t.Fatalf("chooser = %d, want Isaac", w.Player)
	}
	wantRoller(t, rollerSeen(tb), 1)
}

// Godhead: "Change the result of a dice roll to a 1 or 6." On Cain's
// roll its 1 and 6 are Cain's dice (V-19).
func TestGodheadDiceAreTheRollers(t *testing.T) {
	tb := otherRoll(t, nil, []engine.CardRef{"godhead"})
	tb.Start(0, "godhead", 0)
	tb.Choose("ask.roll_of 2")
	tb.UntilChoose()
	wantRoller(t, rollerSeen(tb), 1)
}

// Crystal Ball names a number before a roll: no roll yet, so no
// roller; the client shows the chooser's own dice.
func TestCrystalBallHasNoRoller(t *testing.T) {
	tb := viewTable(t, engine.SituationSetup{Players: []engine.SituationPlayer{
		{Character: "isaac", Items: []engine.CardRef{"crystal_ball"}}, {Character: "cain"},
	}})
	tb.Start(0, "crystal_ball", 0)
	tb.UntilChoose()
	if got := rollerSeen(tb); got != nil {
		t.Errorf("roller = %d, want none", *got)
	}
}

// Cursed Lil Haunt: "If a player would roll a dice, they instead roll 2
// dice. The player to their left chooses one of the rolls" (R-DICE-11).
// Isaac rolls; Cain on his left chooses Isaac's dice.
func TestSeveralDiceAreTheRollers(t *testing.T) {
	tb := viewTable(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac"}, {Character: "cain"}},
		Active:   0,
		Monsters: []engine.CardRef{"cursed_lil_haunt", "fly"},
	})
	tb.G.ForceRolls(1, 6)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	tb.Pass(0) // the declaration window (19.300)
	tb.Pass(1)
	tb.Choose("fly")
	tb.UntilChoose()
	if w := tb.G.Prompt(); w.Player != 1 || w.Purpose != engine.ChooseDie {
		t.Fatalf("prompt %+v; want Cain's choice of a die", w)
	}
	wantRoller(t, rollerSeen(tb), 0)
}
