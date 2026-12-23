package cards

import (
	"fmt"
	"runtime"
	"sync"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// Benchmarks of the engine work the server does (34.10). They run only
// with -bench: `mise run bench` (docs/wiki/Benchmarks.md).
//
// The games are seeded random games with the real sets. The moves come
// from pick with the engine's own RNG (engineRand, as in TestGolden), so
// every run plays the same games on every machine.

const (
	// benchGames: one game for each player count, rooms on and off.
	benchGames = 6
	// benchSteps caps one benchmark game; a game that ends sooner stops there.
	benchSteps = 2000
	// benchEvery: every benchEvery-th state of a game is a sample state.
	benchEvery = 25
)

// benchSetup is benchmark game i: 2, 3 and 4 players, rooms in every
// other game, bonus souls on.
func benchSetup(i int) engine.Setup {
	seed := uint64(i + 1) //nolint:gosec // i is small and not negative
	return engine.Setup{Seed: seed, Players: 2 + i%3, Sets: Sets(), BonusSouls: true, Rooms: seed%2 == 1}
}

// benchGame is one recorded game: its setup and the intents played.
type benchGame struct {
	setup   engine.Setup
	intents []engine.Intent
}

// benchData is recorded once per test binary and shared by every
// benchmark. A benchmark never changes a game or state in it.
var benchData struct {
	once   sync.Once
	games  []benchGame
	states []*engine.Game // every benchEvery-th state of every game
	err    error
}

// benchSet records the games and their sample states.
func benchSet(b *testing.B) (games []benchGame, states []*engine.Game) {
	b.Helper()
	d := &benchData
	d.once.Do(func() {
		for i := range benchGames {
			rg, st, err := recordBenchGame(benchSetup(i), benchSteps)
			if err != nil {
				d.err = err
				return
			}
			d.games = append(d.games, rg)
			d.states = append(d.states, st...)
		}
	})
	if d.err != nil {
		b.Fatal(d.err)
	}
	return d.games, d.states
}

// recordBenchGame plays s for up to steps steps and returns the intents
// and a clone of every benchEvery-th state.
func recordBenchGame(s engine.Setup, steps int) (benchGame, []*engine.Game, error) {
	rg := benchGame{setup: s}
	var states []*engine.Game
	_, err := playBench(s, steps, func(g *engine.Game, in engine.Intent) error {
		if len(rg.intents)%benchEvery == 0 {
			c, err := g.Clone()
			if err != nil {
				return err
			}
			states = append(states, c)
		}
		rg.intents = append(rg.intents, in)
		return nil
	})
	return rg, states, err
}

// playBench plays s with pick and the engine RNG for up to steps steps.
// before, when set, sees each state and the intent about to be played.
func playBench(s engine.Setup, steps int, before func(*engine.Game, engine.Intent) error) (*engine.Game, error) {
	g, _, err := engine.NewGame(s)
	if err != nil {
		return nil, err
	}
	rng := engine.NewRNG(s.Seed ^ 0xbe7c4)
	moves := engineRand{&rng}
	for step := 0; step < steps && !g.Over; step++ {
		p := g.Prompt()
		allowed := g.Allowed(p.Player)
		if len(allowed) == 0 {
			return nil, fmt.Errorf("seed %d step %d: nothing allowed", s.Seed, step)
		}
		in := pick(moves, allowed)
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if before != nil {
			if err := before(g, in); err != nil {
				return nil, err
			}
		}
		if _, err := g.Step(in); err != nil {
			return nil, fmt.Errorf("seed %d step %d: %w", s.Seed, step, err)
		}
	}
	return g, nil
}

// benchLoop runs one pass per op: prep untimed, then run timed. run
// returns how many units (steps, states, calls) the pass did; benchLoop
// reports the time, allocations and bytes per unit.
func benchLoop(b *testing.B, unit string, prep func(), run func() int) {
	b.Helper()
	var units int
	var mallocs, bytes uint64
	var before, after runtime.MemStats
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		if prep != nil {
			prep()
		}
		runtime.ReadMemStats(&before)
		b.StartTimer()
		n := run()
		b.StopTimer()
		runtime.ReadMemStats(&after)
		units += n
		mallocs += after.Mallocs - before.Mallocs
		bytes += after.TotalAlloc - before.TotalAlloc
		b.StartTimer()
	}
	b.StopTimer()
	if units == 0 {
		return
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(units), "ns/"+unit)
	b.ReportMetric(float64(mallocs)/float64(units), "allocs/"+unit)
	b.ReportMetric(float64(bytes)/float64(units), "B/"+unit)
}

// freshGames starts every recorded game again; the games are untimed.
func freshGames(b *testing.B, games []benchGame) []*engine.Game {
	b.Helper()
	out := make([]*engine.Game, len(games))
	for i, rg := range games {
		g, _, err := engine.NewGame(rg.setup)
		if err != nil {
			b.Fatal(err)
		}
		out[i] = g
	}
	return out
}

// replayAll replays every recorded game from a fresh start (untimed);
// per step it calls step, then after with the step's events.
func replayAll(b *testing.B, step func(*engine.Game, engine.Intent) ([]engine.Event, error), after func(*engine.Game, []engine.Event)) {
	b.Helper()
	games, _ := benchSet(b)
	var gs []*engine.Game
	run := func() int {
		n := 0
		for i, rg := range games {
			g := gs[i]
			for _, in := range rg.intents {
				events, err := step(g, in)
				if err != nil {
					b.Fatal(err)
				}
				if after != nil {
					after(g, events)
				}
				n++
			}
		}
		return n
	}
	prep := func() { gs = freshGames(b, games) }
	benchLoop(b, "step", prep, run)
}

// stepIntent plays in with Step.
func stepIntent(g *engine.Game, in engine.Intent) ([]engine.Event, error) {
	st, err := g.Step(in)
	return st.Events, err
}

// BenchmarkServerEngine is the engine part of one server action
// (internal/server room.go apply and broadcast): Step, one ViewBase,
// the judge view for the record, then per seat Allowed, BlockedTurn,
// ViewFor, Aims and FilterEvents. No JSON. One ViewBase is the plan of
// 34.11; the server builds two today (EV-41).
func BenchmarkServerEngine(b *testing.B) {
	judge := engine.Viewer{Kind: engine.ViewJudge}
	replayAll(b, stepIntent, func(g *engine.Game, events []engine.Event) {
		base := g.ViewBase()
		_ = g.ViewFor(base, judge)
		eachSeat(g, func(p engine.PlayerID) {
			v := engine.Viewer{Kind: engine.ViewPlayer, Player: p}
			allowed := g.Allowed(p)
			_ = g.BlockedTurn(p)
			_ = g.ViewFor(base, v)
			_ = g.Aims(allowed)
			_ = engine.FilterEvents(events, v)
		})
	})
}

// BenchmarkStep is Step alone: Apply plus the step hash.
func BenchmarkStep(b *testing.B) {
	replayAll(b, stepIntent, nil)
}

// BenchmarkApply is Apply alone, as a bot's playout uses it.
func BenchmarkApply(b *testing.B) {
	replayAll(b, func(g *engine.Game, in engine.Intent) ([]engine.Event, error) {
		return g.Apply(in)
	}, nil)
}

// BenchmarkNewGame sets up every benchmark game once per op.
func BenchmarkNewGame(b *testing.B) {
	benchLoop(b, "game", nil, func() int {
		for i := range benchGames {
			if _, _, err := engine.NewGame(benchSetup(i)); err != nil {
				b.Fatal(err)
			}
		}
		return benchGames
	})
}

// perState calls f on every sample state once per op and reports the
// cost per state.
func perState(b *testing.B, prep func([]*engine.Game), f func(*engine.Game)) {
	b.Helper()
	_, states := benchSet(b)
	var p func()
	if prep != nil {
		p = func() { prep(states) }
	}
	benchLoop(b, "state", p, func() int {
		for _, g := range states {
			f(g)
		}
		return len(states)
	})
	b.ReportMetric(float64(len(states)), "states")
}

// eachSeat calls f for every player.
func eachSeat(g *engine.Game, f func(engine.PlayerID)) {
	for p := range g.Players {
		f(engine.PlayerID(p))
	}
}

func BenchmarkViewBase(b *testing.B) {
	perState(b, nil, func(g *engine.Game) { _ = g.ViewBase() })
}

// BenchmarkViewAllSeats is one ViewBase and every seat's ViewFor.
func BenchmarkViewAllSeats(b *testing.B) {
	perState(b, nil, func(g *engine.Game) {
		base := g.ViewBase()
		eachSeat(g, func(p engine.PlayerID) {
			_ = g.ViewFor(base, engine.Viewer{Kind: engine.ViewPlayer, Player: p})
		})
	})
}

// BenchmarkAllowed is every seat's Allowed.
func BenchmarkAllowed(b *testing.B) {
	perState(b, nil, func(g *engine.Game) {
		eachSeat(g, func(p engine.PlayerID) { _ = g.Allowed(p) })
	})
}

// BenchmarkBlockedTurn is every seat's BlockedTurn.
func BenchmarkBlockedTurn(b *testing.B) {
	perState(b, nil, func(g *engine.Game) {
		eachSeat(g, func(p engine.PlayerID) { _ = g.BlockedTurn(p) })
	})
}

func BenchmarkChecksum(b *testing.B) {
	perState(b, nil, func(g *engine.Game) {
		if _, err := g.Checksum(); err != nil {
			b.Fatal(err)
		}
	})
}

// Clone and Imagine of one mid-game state: BenchmarkClone
// (clone_test.go) and BenchmarkImagine (imagine_test.go).

// BenchmarkSave saves a fresh clone of each state: Save resets the save
// tracking, so a second Save of the same game is cheaper than the first.
func BenchmarkSave(b *testing.B) {
	var clones []*engine.Game
	i := 0
	perState(b, func(states []*engine.Game) {
		clones = cloneAll(b, states)
		i = 0
	}, func(*engine.Game) {
		if _, err := clones[i].Save(); err != nil {
			b.Fatal(err)
		}
		i++
	})
}

func cloneAll(b *testing.B, states []*engine.Game) []*engine.Game {
	b.Helper()
	out := make([]*engine.Game, len(states))
	for i, g := range states {
		c, err := g.Clone()
		if err != nil {
			b.Fatal(err)
		}
		out[i] = c
	}
	return out
}

// BenchmarkLoad loads every state's save.
func BenchmarkLoad(b *testing.B) {
	_, states := benchSet(b)
	saves := make([][]byte, len(states))
	for i, c := range cloneAll(b, states) {
		data, err := c.Save()
		if err != nil {
			b.Fatal(err)
		}
		saves[i] = data
	}
	sets := Sets()
	benchLoop(b, "state", nil, func() int {
		for _, data := range saves {
			if _, err := engine.Load(data, sets...); err != nil {
				b.Fatal(err)
			}
		}
		return len(saves)
	})
}

// BenchmarkReplayFrom is a rollback: the longest benchmark game
// replayed from the state after its setup (server rollback.go, EV-47).
func BenchmarkReplayFrom(b *testing.B) {
	games, _ := benchSet(b)
	rg := games[0]
	for _, g := range games {
		if len(g.intents) > len(rg.intents) {
			rg = g
		}
	}
	g := freshGames(b, []benchGame{rg})[0]
	base, err := g.Save()
	if err != nil {
		b.Fatal(err)
	}
	steps := make([]engine.StepRecord, 0, len(rg.intents))
	for _, in := range rg.intents {
		st, err := g.Step(in)
		if err != nil {
			b.Fatal(err)
		}
		steps = append(steps, st)
	}
	sets := Sets()
	benchLoop(b, "step", nil, func() int {
		if _, err := engine.ReplayFrom(base, steps, sets...); err != nil {
			b.Fatal(err)
		}
		return len(steps)
	})
	b.ReportMetric(float64(len(steps)), "steps")
}

// growthSteps: the game lengths BenchmarkGrowth compares.
var growthSteps = []int{0, 1000, 4000}

// BenchmarkGrowth shows how the cost grows with the game's length:
// Clone, Save, ViewBase and Checksum of one game at step 0, 1,000 and
// 4,000 (EV-53). Benchmark game 2 (4 players, rooms) lasts past 4,000.
// Save also reports its size, "save-B".
func BenchmarkGrowth(b *testing.B) {
	for _, n := range growthSteps {
		g, err := playBench(benchSetup(2), n, nil)
		if err != nil {
			b.Fatal(err)
		}
		if g.Applied < n {
			b.Fatalf("growth game ended at step %d, before %d", g.Applied, n)
		}
		name := func(call string) string { return fmt.Sprintf("step=%d/%s", n, call) }
		b.Run(name("Clone"), func(b *testing.B) {
			benchLoop(b, "call", nil, func() int {
				if _, err := g.Clone(); err != nil {
					b.Fatal(err)
				}
				return 1
			})
		})
		b.Run(name("Save"), func(b *testing.B) {
			var c *engine.Game
			size := 0
			benchLoop(b, "call", func() { c = cloneAll(b, []*engine.Game{g})[0] }, func() int {
				data, err := c.Save()
				if err != nil {
					b.Fatal(err)
				}
				size = len(data)
				return 1
			})
			b.ReportMetric(float64(size), "save-B")
		})
		b.Run(name("ViewBase"), func(b *testing.B) {
			benchLoop(b, "call", nil, func() int { _ = g.ViewBase(); return 1 })
		})
		b.Run(name("Checksum"), func(b *testing.B) {
			benchLoop(b, "call", nil, func() int {
				if _, err := g.Checksum(); err != nil {
					b.Fatal(err)
				}
				return 1
			})
		})
	}
}
