package rulesengine

import "testing"

// TestCopiesEndInLayers: a timed copy ends back to the copy it covered,
// the newest copy shows, and a copy for good covers every older one for
// good (19.284, R-MECH-08: "This change is indefinite" on Modeling Clay;
// "till end of turn" on Diplopia; "till the start of your next turn" on
// Undefined).
func TestCopiesEndInLayers(t *testing.T) {
	g := newAbilityGame(t)
	id := giveItem(g, g.Turn.Active, "coin_bag")
	o := g.Object(id)
	check := func(step string, want CardRef) {
		t.Helper()
		if got := g.CardOf(id); got != want {
			t.Errorf("%s: acts as %q, want %q", step, got, want)
		}
	}
	g.BecomeCopy(id, "a", CopyForGood)
	g.BecomeCopy(id, "b", CopyTillYourTurn)
	g.BecomeCopy(id, "c", CopyEndOfTurn)
	check("three copies", "c")
	o.endCopies(CopyEndOfTurn)
	check("end of turn", "b")
	o.endCopies(CopyTillYourTurn)
	check("start of your turn", "a")
	o.endCopies(CopyEndOfTurn)
	check("a copy for good stays", "a")

	g.BecomeCopy(id, "b", CopyEndOfTurn)
	g.BecomeCopy(id, "d", CopyForGood)
	if len(o.CopiesUnder()) != 0 {
		t.Errorf("a copy for good keeps %v under it", o.CopiesUnder())
	}
	o.endCopies(CopyEndOfTurn)
	check("the copy for good over a timed one", "d")

	n := giveItem(g, g.Turn.Active, "coin_bag")
	g.BecomeCopy(n, "b", CopyEndOfTurn)
	g.Object(n).endCopies(CopyEndOfTurn)
	if g.CardOf(n) != "coin_bag" || g.Object(n).CopyThisTurn() {
		t.Errorf("a timed copy with none under ends as %q, want the printed coin_bag", g.CardOf(n))
	}
}
