package b2

import "testing"

func TestIsaac(t *testing.T) {
	testExtraLootOnAnotherTurn(t, "isaac")
	g := newGame(t, "isaac", "cain") // one copy of each character (EV-07)
	if !hasItem(g, 0, isaac.StartingItem) {
		t.Errorf("no starting item %s", isaac.StartingItem)
	}
}
