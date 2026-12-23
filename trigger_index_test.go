package rulesengine_test

import (
	"math/rand/v2"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards"
)

// TestTriggerIndexSame plays seeded games of the real sets and checks,
// at every step, that triggers found through the index by event kind
// (34.13, EV-44) are the ones a full scan of play finds, in the same
// order: for each event of the step, and for an event of every kind any
// card waits for, from each player. It also checks that a max HP check
// right after Apply changes nothing, which lets run skip one (EV-49).
func TestTriggerIndexSame(t *testing.T) {
	if testing.Short() {
		t.Skip("plays whole games")
	}
	checks := 0
	for i := range 6 {
		seed := uint64(i + 1)
		s := engine.Setup{Seed: seed, Players: 2 + i%3, Sets: cards.Sets(), BonusSouls: true, Rooms: seed%2 == 1}
		g, _, err := engine.NewGame(s)
		if err != nil {
			t.Fatal(err)
		}
		kinds := engine.TriggerKinds(g)
		rng := rand.New(rand.NewPCG(seed, 3413)) //nolint:gosec // test moves, not security
		for step := 0; step < 600 && !g.Over; step++ {
			p := g.Prompt()
			allowed := g.Allowed(p.Player)
			in := allowed[rng.IntN(len(allowed))]
			if acts := moves(allowed); len(acts) > 0 && rng.IntN(3) > 0 {
				in = acts[rng.IntN(len(acts))] // games move on
			}
			if in.Kind == engine.IntentDiscard {
				in.Objects = in.Objects[:p.Count]
			}
			events, err := g.Apply(in)
			if err != nil {
				t.Fatalf("seed %d step %d: %v", seed, step, err)
			}
			for _, e := range events {
				checks++
				if err := engine.TriggersMatch(g, e); err != nil {
					t.Fatalf("seed %d step %d: %v", seed, step, err)
				}
			}
			for _, k := range kinds {
				for _, pl := range g.Players {
					checks++
					e := engine.Event{Kind: k, Player: pl.ID, Amount: 1 + step%6, Object: pl.Character}
					if err := engine.TriggersMatch(g, e); err != nil {
						t.Fatalf("seed %d step %d: %v", seed, step, err)
					}
				}
			}
			// Between Apply calls the last max HP is current (EV-16).
			if !g.Over && engine.MaxHPCheckChanges(g) {
				t.Fatalf("seed %d step %d: a max HP check after Apply changed the game", seed, step)
			}
		}
	}
	t.Logf("%d checks", checks)
}
