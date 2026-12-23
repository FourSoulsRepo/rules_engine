package b2

import "testing"

// TestMaggy: "↷: Play an additional loot card this turn." (card maggy) works
// on another player's turn too, as R-CARD-08 asks only for priority and
// a loot play: used in response there, it gives 1 extra loot play. The
// character comes with its starting item (R-SETUP-07, R-CARD-26).
func TestMaggy(t *testing.T) {
	testExtraLootOnAnotherTurn(t, "maggy")
	g := newGame(t, "maggy", "isaac")
	if !hasItem(g, 0, maggy.StartingItem) {
		t.Errorf("no starting item %s", maggy.StartingItem)
	}
}
