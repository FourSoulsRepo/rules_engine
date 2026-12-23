package rulesengine

import (
	"slices"
	"testing"
)

// TestCanonicalApplyLog: Apply alone, not only Step, logs the clean
// intent (ADR 048, Decision 1.4). A pass, an end of turn, an attack, a
// purchase and a throw use no field but Player and Kind (1.2).
func TestCanonicalApplyLog(t *testing.T) {
	g, _, err := NewGame(Setup{Seed: 3, Players: 2, Sets: fuzzSets})
	if err != nil {
		t.Fatal(err)
	}
	bare := []IntentKind{IntentPass, IntentEndTurn, IntentAttack, IntentPurchase, IntentThrow}
	for step := 0; step < 200; step++ {
		in := g.Allowed(g.Prompt().Who()[0])[0]
		if !slices.Contains(bare, in.Kind) {
			if _, err := g.Apply(in); err != nil {
				t.Fatal(err)
			}
			continue
		}
		junk := in
		junk.Objects, junk.Choice, junk.Amount = make([]ObjectID, 3000), 1<<40, 1<<62
		if _, err := g.Apply(junk); err != nil {
			t.Fatalf("%+v with junk refused: %v", in, err)
		}
		last := g.saved.since[len(g.saved.since)-1].Intent
		if last.Objects != nil || last.Choice != 0 || last.Amount != 0 || last.Player != in.Player || last.Kind != in.Kind {
			t.Errorf("logged %+v, want the bare %+v", last, in)
		}
		return
	}
	t.Fatal("no intent without fields came up")
}
