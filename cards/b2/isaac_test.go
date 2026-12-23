package b2

import "testing"

// TestIsaac: "↷: Play an additional loot card this turn." (card isaac) works
// on another player's turn too, as R-CARD-08 asks only for priority and
// a loot play: used in response there, it gives 1 extra loot play. The
// character comes with its starting item (R-SETUP-07, R-CARD-26).
func TestIsaac(t *testing.T) {
	testExtraLootOnAnotherTurn(t, "isaac")
	g := newGame(t, "isaac", "cain") // one copy of each character (EV-07)
	if !hasItem(g, 0, isaac.StartingItem) {
		t.Errorf("no starting item %s", isaac.StartingItem)
	}
}
