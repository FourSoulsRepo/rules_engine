package cards

import (
	"runtime"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

const (
	// heapGames: the live games the heap is shared by.
	heapGames = 8
	// heapSteps: each game is played this far, or to its end.
	heapSteps = 2000
	// heapLimit bounds the live heap of one game after heapSteps
	// steps. The review measured about 1 MB (34.1, section G); since
	// the games share one card index (34.12, EV-46) it is about 540 KB,
	// and since objects keep their rare fields apart (34.15, EV-51)
	// about 250 KB. Twice that leaves room for noise, not for a leak
	// that grows all game.
	heapLimit = 512 << 10
)

// liveHeap is the heap in use after a full collection.
func liveHeap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// TestHeapPerGame bounds the live heap of a game on the server (EV-55):
// heapGames 4-player games with every set, rooms and bonus souls, each
// played heapSteps steps by pick. It averages over the games, so one
// short game does not decide it. It logs the heap of a fresh game too.
func TestHeapPerGame(t *testing.T) {
	if testing.Short() {
		t.Skip("plays whole games")
	}
	sets := Sets()
	setup := func(i int) engine.Setup {
		return engine.Setup{Seed: uint64(200 + i), Players: 4, Sets: sets, BonusSouls: true, Rooms: true} //nolint:gosec // i is small
	}
	// A first game outside the count builds anything shared once.
	if _, err := playBench(setup(-1), 10, nil); err != nil {
		t.Fatal(err)
	}
	before := liveHeap()
	games := make([]*engine.Game, heapGames)
	for i := range games {
		g, _, err := engine.NewGame(setup(i))
		if err != nil {
			t.Fatal(err)
		}
		games[i] = g
	}
	fresh := perGame(before, liveHeap())
	steps, over := 0, 0
	for i := range games {
		g, err := playBench(setup(i), heapSteps, nil)
		if err != nil {
			t.Fatal(err)
		}
		games[i] = g
		steps += g.Applied
		if g.Over {
			over++
		}
	}
	grown := perGame(before, liveHeap())
	t.Logf("live heap per game: fresh %d KB; after %d steps on average (%d of %d games over) %d KB; limit %d KB",
		fresh>>10, steps/heapGames, over, heapGames, grown>>10, heapLimit>>10)
	if grown > heapLimit {
		t.Errorf("live heap per game %d KB, over the limit of %d KB (EV-55)", grown>>10, heapLimit>>10)
	}
	runtime.KeepAlive(games)
}

// perGame is the heap growth from before to after, shared by heapGames.
func perGame(before, after uint64) uint64 {
	if after < before {
		return 0
	}
	return (after - before) / heapGames
}
