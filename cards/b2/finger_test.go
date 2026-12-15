package b2

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// TestFingerChoosesAsItGoesOnTheStack: Finger!'s two items are chosen
// as the trigger goes on the stack, so the roller gets priority knowing
// them, before it resolves (card finger, S-DCR #170, Q-75, R-ABIL-05).
func TestFingerChoosesAsItGoesOnTheStack(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Items: items("finger", "breakfast")},
			{Character: "cain", Items: items("mystery_sack", "dinner")},
		},
		Active: 1,
	}, Set)
	tb.G.ForceRolls(2)
	tb.Start(1, "mystery_sack", 0)
	for range 20 {
		tb.ThrowPending()
		w := tb.G.Prompt()
		if w.Kind == engine.PromptChoose && w.Player == 0 {
			break
		}
		if w.Kind != engine.PromptPriority {
			t.Fatalf("prompt %+v: want priority until Finger! asks", w)
		}
		tb.Pass(int(w.Player))
	}
	tb.Choose("breakfast")
	tb.Choose("dinner")
	if w := tb.G.Prompt(); w.Kind != engine.PromptPriority {
		t.Fatalf("prompt %+v after the choice: want priority, Finger! on the stack", w)
	}
	var found bool
	for _, it := range tb.G.Stack {
		if it.Card == "finger" {
			found = true
			if len(it.Targets) != 2 || it.Targets[0].Object != tb.Find(0, "breakfast") || it.Targets[1].Object != tb.Find(1, "dinner") {
				t.Errorf("Finger! targets %+v, want Breakfast and Dinner", it.Targets)
			}
		}
	}
	if !found {
		t.Fatal("Finger! is not on the stack after its choice")
	}
}
