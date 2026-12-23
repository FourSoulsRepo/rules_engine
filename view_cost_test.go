package rulesengine_test

import (
	"math/rand/v2"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards"
)

// TestViewStatsSame plays seeded games of the real sets and checks at
// every step that the view's stats, read from the statics listed once
// (34.11, EV-40), match a scan of play per stat, as before.
func TestViewStatsSame(t *testing.T) {
	steps := 0
	for i := range 6 {
		seed := uint64(i + 1)
		s := engine.Setup{Seed: seed, Players: 2 + i%3, Sets: cards.Sets(), BonusSouls: true, Rooms: seed%2 == 1}
		g, _, err := engine.NewGame(s)
		if err != nil {
			t.Fatal(err)
		}
		rng := rand.New(rand.NewPCG(seed, 34)) //nolint:gosec // test moves, not security
		for step := 0; step < 1500 && !g.Over; step++ {
			steps++
			if err := engine.ViewStatsMatch(g); err != nil {
				t.Fatalf("seed %d step %d: %v", seed, step, err)
			}
			p := g.Prompt()
			allowed := g.Allowed(p.Player)
			in := allowed[rng.IntN(len(allowed))]
			if acts := moves(allowed); len(acts) > 0 && rng.IntN(3) > 0 {
				in = acts[rng.IntN(len(acts))] // games move on
			}
			if in.Kind == engine.IntentDiscard {
				in.Objects = in.Objects[:p.Count]
			}
			if _, err := g.Apply(in); err != nil {
				t.Fatalf("seed %d step %d: %v", seed, step, err)
			}
		}
	}
	t.Logf("%d steps", steps)
}

// moves are the allowed intents that are no pass or end of turn.
func moves(allowed []engine.Intent) []engine.Intent {
	var out []engine.Intent
	for _, in := range allowed {
		if in.Kind != engine.IntentPass && in.Kind != engine.IntentEndTurn {
			out = append(out, in)
		}
	}
	return out
}
