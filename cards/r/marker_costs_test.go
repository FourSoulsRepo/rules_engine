package r

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// TestMarkedIBSDiscardCount: IBS "Discard 2 loot cards: Cancel the ↷
// or $ ability of an item or loot being played." Magic Marker makes
// the 2 a 1 or a 3. Isaac discards that many to cancel his own Jawbone
// steal, so Cain keeps his 3¢ (card text, R-ABIL-39).
func TestMarkedIBSDiscardCount(t *testing.T) {
	steal := "jawbone: ↷: Steal 3¢ from a player."
	for _, tc := range []struct {
		name    string
		change  string
		discard []string
		keep    int
	}{
		{"2 made a 1", "ask.minus_one", []string{"bomb"}, 2},
		{"2 made a 3", "ask.plus_one", []string{"bomb", "a_penny", "a_nickel"}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := setup(t, engine.SituationSetup{Players: []engine.SituationPlayer{
				{Character: "isaac", Items: []engine.CardRef{"ibs", "jawbone"}, Hand: []engine.CardRef{"magic_marker", "bomb", "a_penny", "a_nickel"}},
				{Character: "cain", Cents: 3},
			}})
			tb.Play(0, "magic_marker", "ibs", "ask.number.text 2", tc.change)
			tb.Start(0, "jawbone", 0)
			tb.Choose(foe)
			tb.Activate(0, "ibs", 1, append(tc.discard, steal)...)
			if n := len(tb.G.Players[0].Hand); n != tc.keep {
				t.Errorf("Isaac holds %d cards, want %d: 3 cards, %d discarded", n, tc.keep, len(tc.discard))
			}
			if c := tb.G.Players[1].Cents; c != 3 {
				t.Errorf("Cain has %d¢, want 3: the steal is cancelled", c)
			}
		})
	}
}
