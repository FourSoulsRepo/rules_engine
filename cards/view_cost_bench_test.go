package cards

import (
	"encoding/json"
	"math/rand/v2"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// The view cost benchmarks (34.11, EV-40): seeded real-set games with
// random legal moves, recorded once and replayed. Run them back to back
// against the code before a change, on one core:
//
//	GOMAXPROCS=1 go test -run '^$' -bench ViewCost -cpu 1 -count 5 ./cards/

// viewCostGame is a recorded game: its setup and the intents chosen.
type viewCostGame struct {
	s       engine.Setup
	intents []engine.Intent
}

// viewCostGames is how many games the benchmarks replay.
const viewCostGames = 12

var viewCostCache = map[int][]viewCostGame{}

// viewCostRecord plays viewCostGames games of players players (0: 2 to
// 4 by turns) and records their intents.
func viewCostRecord(tb testing.TB, players int) []viewCostGame {
	tb.Helper()
	if gs, ok := viewCostCache[players]; ok {
		return gs
	}
	var gs []viewCostGame
	for i := range viewCostGames {
		seed := uint64(i + 1)
		n := players
		if n == 0 {
			n = 2 + i%3
		}
		s := engine.Setup{Seed: seed, Players: n, Sets: Sets(), BonusSouls: true, Rooms: seed%2 == 1}
		g, _, err := engine.NewGame(s)
		if err != nil {
			tb.Fatal(err)
		}
		rng := rand.New(rand.NewPCG(seed, 99)) //nolint:gosec // test moves, not security
		var ins []engine.Intent
		for step := 0; step < maxSimSteps && !g.Over; step++ {
			p := g.Prompt()
			in := pick(rng, g.Allowed(p.Player))
			if in.Kind == engine.IntentDiscard {
				in.Objects = in.Objects[:p.Count]
			}
			if _, err := g.Step(in); err != nil {
				tb.Fatal(err)
			}
			ins = append(ins, in)
		}
		gs = append(gs, viewCostGame{s, ins})
	}
	viewCostCache[players] = gs
	return gs
}

// viewCostStates is every 25th state of the recorded games.
func viewCostStates(b *testing.B, players int) []*engine.Game {
	b.Helper()
	var out []*engine.Game
	for _, rg := range viewCostRecord(b, players) {
		g, _, err := engine.NewGame(rg.s)
		if err != nil {
			b.Fatal(err)
		}
		for i, in := range rg.intents {
			if _, err := g.Step(in); err != nil {
				b.Fatal(err)
			}
			if i%25 == 0 {
				c, err := g.Clone()
				if err != nil {
					b.Fatal(err)
				}
				out = append(out, c)
			}
		}
	}
	return out
}

// BenchmarkViewCostBase4 is one ViewBase of a 4-player game.
func BenchmarkViewCostBase4(b *testing.B) {
	st := viewCostStates(b, 4)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for _, g := range st {
			_ = g.ViewBase()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(st)), "ns/view")
}

// viewCostServerGames is how many games a server benchmark replays.
const viewCostServerGames = 3

// viewCostServer replays the games as the server plays an action:
// Step; the judge's view for the record; and per seat Allowed, Aims,
// BlockedTurn, FilterEvents and ViewFor, as JSON. oneBase builds the
// judge's view from the seats' ViewBase too (EV-41); else it calls View,
// as the server does now.
func viewCostServer(b *testing.B, oneBase bool) {
	gs := viewCostRecord(b, 0)[:viewCostServerGames]
	steps := 0
	for _, rg := range gs {
		steps += len(rg.intents)
	}
	judge := engine.Viewer{Kind: engine.ViewJudge}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		for _, rg := range gs {
			g, _, err := engine.NewGame(rg.s)
			if err != nil {
				b.Fatal(err)
			}
			for _, in := range rg.intents {
				st, err := g.Step(in)
				if err != nil {
					b.Fatal(err)
				}
				base := g.ViewBase()
				var jv engine.GameView
				if oneBase {
					jv = g.ViewFor(base, judge)
				} else {
					jv = g.View(judge)
				}
				if _, err := json.Marshal(jv); err != nil {
					b.Fatal(err)
				}
				for p := range g.Players {
					id := engine.PlayerID(p)
					v := engine.Viewer{Kind: engine.ViewPlayer, Player: id}
					a := g.Allowed(id)
					u := struct {
						E  []engine.Event
						V  engine.GameView
						A  []engine.Intent
						Am []engine.Aim
						B  []engine.Block
					}{engine.FilterEvents(st.Events, v), g.ViewFor(base, v), a, g.Aims(a), g.BlockedTurn(id)}
					if _, err := json.Marshal(u); err != nil {
						b.Fatal(err)
					}
				}
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*steps), "ns/action")
}

// BenchmarkViewCostServer is a server action as the server does it now.
func BenchmarkViewCostServer(b *testing.B) { viewCostServer(b, false) }

// BenchmarkViewCostServerOneBase is a server action with one ViewBase.
func BenchmarkViewCostServerOneBase(b *testing.B) { viewCostServer(b, true) }
