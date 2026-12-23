package b2

import "testing"

// TestBlueBaby: "↷: Play an additional loot card this turn." (card blue_baby) works
// on another player's turn too, as R-CARD-08 asks only for priority and
// a loot play: used in response there, it gives 1 extra loot play. The
// character comes with its starting item (R-SETUP-07, R-CARD-26).
func TestBlueBaby(t *testing.T) {
	testExtraLootOnAnotherTurn(t, "blue_baby")
	g := newGame(t, "blue_baby", "isaac")
	if !hasItem(g, 0, blueBaby.StartingItem) {
		t.Errorf("no starting item %s", blueBaby.StartingItem)
	}
}
