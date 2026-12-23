package b2

import "testing"

// TestSamson: "↷: Play an additional loot card this turn." (card samson) works
// on another player's turn too, as R-CARD-08 asks only for priority and
// a loot play: used in response there, it gives 1 extra loot play. The
// character comes with its starting item (R-SETUP-07, R-CARD-26).
func TestSamson(t *testing.T) {
	testExtraLootOnAnotherTurn(t, "samson")
	g := newGame(t, "samson", "isaac")
	if !hasItem(g, 0, samson.StartingItem) {
		t.Errorf("no starting item %s", samson.StartingItem)
	}
}
