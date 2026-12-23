package cards

import (
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/challenge"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// maxSimSteps caps one simulated game.
const maxSimSteps = 6000

// TestSimulations plays whole seeded games with random legal moves for
// 2, 3 and 4 players and checks the invariants after every step (5.9),
// and that every change has its event (CheckEvents, 22.10).
// Replays are checked by FuzzSets. CI plays a few; locally:
//
//	FOUR_SOULS_SIMS=3000 go test -run TestSimulations ./cards/
func TestSimulations(t *testing.T) {
	games := 100
	if n, err := strconv.Atoi(os.Getenv("FOUR_SOULS_SIMS")); err == nil && n > 0 {
		games = n
	}
	// Krampus and Trick or Treat at every difficulty (14.22, 14.32):
	// a quarter as many games each.
	challenges := max(games/4, 3)
	setups := make([]engine.Setup, 0, games+2*challenges)
	for i := range games {
		seed := uint64(i + 1)
		players := 2 + i%3
		setups = append(setups, engine.Setup{Seed: seed, Players: players, Sets: Sets(), BonusSouls: true, Rooms: seed%2 == 1, DeckRatios: seed%3 == 0})
	}
	for i := range challenges {
		setups = append(setups, krampusSetup(uint64(i+1), krampusLevels[i%3]))
	}
	for i := range challenges {
		setups = append(setups, trickSetup(uint64(i+1), krampusLevels[i%3]))
	}
	// The games are independent: lanes play every lanes-th one at once,
	// each with its own load check; a game's moves come from its seed
	// alone, so the results match a run one game after another.
	lanes := min(runtime.GOMAXPROCS(0), len(setups))
	results := make([]simResult, len(setups))
	loads := make([]*loadCheck, lanes)
	t.Run("lanes", func(t *testing.T) {
		for lane := range lanes {
			loads[lane] = newLoadCheck(nil)
			t.Run(strconv.Itoa(lane), func(t *testing.T) {
				t.Parallel()
				for i := lane; i < len(setups); i += lanes {
					g, n := simulate(t, setups[i], loads[lane])
					results[i] = simResult{over: g.Over, lost: g.Over && g.Challenge != nil && g.Challenge.Lost, steps: n}
				}
			})
		}
	})
	finished, steps := 0, 0
	for _, r := range results[:games] {
		steps += r.steps
		if r.over {
			finished++
		}
	}
	t.Logf("%d games, %d finished with a winner, %d steps", games, finished, steps)
	won, lost := challengeScore(results[games : games+challenges])
	t.Logf("Krampus: %d won, %d lost", won, lost)
	won, lost = challengeScore(results[games+challenges:])
	t.Logf("Trick or Treat: %d won, %d lost", won, lost)
	saves, cards := 0, map[engine.CardRef]bool{}
	for _, l := range loads {
		saves += l.saves
		for c := range l.cards {
			cards[c] = true
		}
	}
	t.Logf("saved and loaded at %d nested asks of %d cards (19.177)", saves, len(cards))
}

// simResult is how one simulated game ended.
type simResult struct {
	over, lost bool
	steps      int
}

// challengeScore counts the challenge games won and lost.
func challengeScore(results []simResult) (won, lost int) {
	for _, r := range results {
		switch {
		case r.lost:
			lost++
		case r.over:
			won++
		}
	}
	return won, lost
}

// krampusLevels are the Krampus difficulties (R-KRAMPUS-02).
var krampusLevels = []string{engine.DifficultyNormal, engine.DifficultyHard, engine.DifficultyUltra}

// krampusSetup is a Krampus challenge game (ADR 028, 14.22).
func krampusSetup(seed uint64, difficulty string) engine.Setup {
	return engine.Setup{
		Seed: seed, Players: 2, Sets: append(Sets(), challenge.Set), Rooms: seed%2 == 1,
		Challenge: &challenge.Krampus, Difficulty: difficulty,
	}
}

// trickSetup is a Trick or Treat challenge game (14.32); its
// difficulties are Krampus's (R-TRICK-02).
func trickSetup(seed uint64, difficulty string) engine.Setup {
	s := krampusSetup(seed, difficulty)
	s.Challenge = &challenge.TrickOrTreat
	return s
}

// simulate plays one game; it returns the game and its length. At each
// nested ask it saves and loads the game (loadCheck, 19.177).
func simulate(t *testing.T, s engine.Setup, loads *loadCheck) (*engine.Game, int) {
	t.Helper()
	seed := s.Seed
	loads.sets, loads.twin = s.Sets, nil
	g, _, err := engine.NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(seed, 99)) //nolint:gosec // test moves, not security
	leaks := enginetest.NewLeakWatch(g)
	step := 0
	for ; step < maxSimSteps; step++ {
		if g.Over {
			break
		}
		p := g.Prompt()
		allowed := g.Allowed(p.Player)
		if len(allowed) == 0 {
			t.Fatalf("seed %d step %d: nothing allowed, prompt %+v", seed, step, p)
		}
		in := pick(rng, allowed)
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		snap := g.TakeSnapshot()
		events, err := g.Apply(in)
		if err != nil {
			t.Fatalf("seed %d step %d: allowed %+v refused: %v", seed, step, in, err)
		}
		if err := g.CheckInvariants(); err != nil {
			t.Fatalf("seed %d step %d after %+v: %v", seed, step, in, err)
		}
		if err := g.CheckEvents(snap, events); err != nil {
			t.Fatalf("seed %d step %d after %+v: %v", seed, step, in, err)
		}
		if err := leaks.Check(g, events); err != nil {
			t.Fatalf("seed %d step %d after %+v: %v (A-07)", seed, step, in, err)
		}
		loads.after(t, g, in, false)
	}
	return g, step
}

// pick prefers doing something over passing, so games move on.
func pick(rng intner, allowed []engine.Intent) engine.Intent {
	var acts []engine.Intent
	for _, in := range allowed {
		if in.Kind != engine.IntentPass && in.Kind != engine.IntentEndTurn {
			acts = append(acts, in)
		}
	}
	if len(acts) > 0 && rng.IntN(3) > 0 {
		return acts[rng.IntN(len(acts))]
	}
	return allowed[rng.IntN(len(allowed))]
}
