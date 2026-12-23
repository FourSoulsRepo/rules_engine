package rulesengine

import "testing"

// TestCtxAs: As acts as another player (EV-62) on a copy that shares no
// slice with its parent, so an effect that changes the copy's targets,
// notes or order leaves the parent's as they were.
func TestCtxAs(t *testing.T) {
	parent := &Ctx{
		Controller: 0, Source: 7,
		Targets: []Chosen{{Kind: TargetPlayer, Player: 1}},
		Noted:   []int{3},
		Order:   []ObjectID{5, 6},
	}
	them := parent.As(2)
	if them.Controller != 2 || them.Source != 7 {
		t.Fatalf("As(2) = controller %d, source %d; want 2, 7", them.Controller, them.Source)
	}
	them.Targets[0].Player = 3
	them.Noted[0] = 4
	them.Order[0] = 9
	if parent.Controller != 0 || parent.Targets[0].Player != 1 || parent.Noted[0] != 3 || parent.Order[0] != 5 {
		t.Errorf("parent changed: %+v", parent)
	}
}

// TestAddBoost: AddBoost adds the boost as given (EV-63).
func TestAddBoost(t *testing.T) {
	g := &Game{}
	b := Boost{Stat: StatPlayerATK, Player: 1, Amount: 2}
	g.AddBoost(b)
	if len(g.Boosts) != 1 || g.Boosts[0] != b {
		t.Errorf("Boosts = %+v, want [%+v]", g.Boosts, b)
	}
}
