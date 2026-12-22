package b2

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// TestMarkerContractFromBelowCount: "Destroy 2 items you control: steal
// a non-eternal item from a player" (card contract_from_below) with its
// 2 made a 1 or a 3: Isaac destroys that many and steals Cain's Steamy
// Sale! (R-ABIL-39, R-ABIL-07).
func TestMarkerContractFromBelowCount(t *testing.T) {
	for _, tc := range []struct {
		name    string
		delta   int
		destroy []string
		keeps   []engine.CardRef
	}{
		{"2 made a 1", -1, []string{"breakfast"}, []engine.CardRef{"dinner", "boomerang"}},
		{"2 made a 3", 1, []string{"breakfast", "dinner", "boomerang"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := enginetest.NewSetup(t, engine.SituationSetup{Players: []engine.SituationPlayer{
				{Character: "isaac", Items: []engine.CardRef{"contract_from_below", "breakfast", "dinner", "boomerang"}},
				{Character: "cain", Items: []engine.CardRef{"steamy_sale"}},
			}}, Set)
			mark(t, tb, tb.Find(0, "contract_from_below"), engine.Number{Kind: engine.NumText, Value: 2}, tc.delta)
			tb.Activate(0, "contract_from_below", 0, append(tc.destroy, "steamy_sale")...)
			want := append([]engine.CardRef{"contract_from_below", "steamy_sale"}, tc.keeps...)
			got := tb.G.Players[0].InPlay
			if len(got) != len(want) {
				t.Fatalf("Isaac's items = %v, want %v", tb.G.Labels(got), want)
			}
			for _, ref := range want {
				if !holds(tb, got, ref) {
					t.Errorf("Isaac's items = %v, want %s among them", tb.G.Labels(got), ref)
				}
			}
		})
	}
}

// TestMarkerThePoopCostStays: The Poop's "Remove a counter from this:"
// prints no 1, so Magic Marker's 1 is that of "Prevent the next 1
// damage": made a 2, the Poop with one counter still pays its cost and
// prevents the next 2 damage (card the_poop, ADR 046).
func TestMarkerThePoopCostStays(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{Players: []engine.SituationPlayer{
		{Character: "isaac", Items: []engine.CardRef{"the_poop"}, Counters: []engine.SituationCounter{{Card: "the_poop", Count: 1}}},
		seat("cain"),
	}}, Set)
	poop := tb.Find(0, "the_poop")
	if got := engine.CardNumbers(thePoop); len(got) != 1 || got[0] != (engine.Number{Kind: engine.NumText, Value: 1}) {
		t.Fatalf("the Poop's numbers = %+v, want only the 1 of \"the next 1 damage\"", got)
	}
	mark(t, tb, poop, engine.Number{Kind: engine.NumText, Value: 1}, 1)
	tb.Activate(0, "the_poop", 1)
	if n := tb.G.Object(poop).AnyCounters(); n != 0 {
		t.Errorf("the Poop has %d counters, want 0: it removes one", n)
	}
	if s := tb.G.Shields; len(s) != 1 || s[0].Amount != 2 {
		t.Errorf("shields = %+v, want one of 2", s)
	}
}
