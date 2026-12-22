package g2

import (
	"reflect"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// A card question names a printed number as it reads now (32.11):
// as printed, or as Magic Marker changed it (card magic_marker, ADR
// 046), here with Game.MarkNumber, as its effect does.

// TestMarkedMissingPageAsksReroll4: "Each time a player would roll a 5"
// (card the_missing_page) with its 5 made a 4: a roll of 4 asks
// "Force a reroll of the 4?".
func TestMarkedMissingPageAsksReroll4(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{seat("isaac", "the_missing_page"), seat("cain")},
		Stack:   []engine.SituationStack{{DiceRoll: 4, Owner: 0}},
	})
	mark(t, tb.G, tb.Find(0, "the_missing_page"), engine.Number{Kind: engine.NumRoll, Value: 5}, -1)
	for range 200 {
		tb.ThrowPending()
		if w := tb.G.Prompt(); w.Kind != engine.PromptPriority {
			break
		}
		tb.Pass(int(tb.G.Prompt().Player))
	}
	want := theMissingPageForceAReroll.Msg(engine.N("n", 4))
	if w := tb.G.Prompt(); w.Kind != engine.PromptChoose || !reflect.DeepEqual(w.Text, want) {
		t.Fatalf("prompt %+v, want the question %s %+v", w, want.Key, want.Args)
	}
}
