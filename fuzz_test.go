package rulesengine

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// fuzzSets are the cards fuzzing plays with; the real sets join in step 5.
var fuzzSets = []CardSet{testSet, abilitySet}

// maxFuzzSteps caps one fuzz game. Every step hashes the whole state, so
// very long inputs would slow fuzzing down without finding more.
const maxFuzzSteps = 2000

// playFuzz plays a game from fuzz input: seed, flags and a stream of
// choices among allowed intents. Flags: the player count (2 + flags%3),
// bit 2 giving ¢, bit 3 a short game to 2 souls (the cards package's
// shortSouls). focus cards start in every player's play area. It checks
// the invariants after every step, a Clone and a Resume every few steps,
// and for one input in four the replay and an undo.
func playFuzz(t *testing.T, seed uint64, flags uint8, choices []byte, focus []CardRef) {
	t.Helper()
	s := Setup{Seed: seed, Players: 2 + int(flags%3), Sets: fuzzSets, BonusSouls: true, GiveCents: flags&4 != 0}
	g, _, err := NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, card := range focus {
		for p := range g.Players {
			giveItem(g, PlayerID(p), card)
		}
	}
	if flags&8 != 0 {
		g.WinSouls = 2
	}
	if err = g.CheckInvariants(); err != nil {
		t.Fatalf("after setup: %v", err)
	}
	base, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var steps []StepRecord
	leaks := NewLeakWatch(g) // the whole view and the events (A-07, EV-19)
	every := 16 << (seed >> 2 & 3)
	r := &fuzzReader{b: choices}
	for i := 0; i < maxFuzzSteps && !r.done() && !g.Over; i++ {
		// Of several players who may answer at once (start-of-game
		// choices, 20.22), a byte of its own picks who answers first
		// (EV-31).
		who := g.Prompt().Who()
		seat := who[0]
		if len(who) > 1 {
			seat = who[int(r.next())%len(who)]
		}
		p := g.PromptFor(seat)
		allowed := g.Allowed(p.Player)
		if len(allowed) == 0 {
			t.Fatalf("step %d: nothing allowed for the waiting player, prompt %+v", i, p)
		}
		in := fuzzPick(r.next(), allowed)
		if in.Kind == IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if in.Kind == IntentGive {
			in.Amount = 1 + int(r.next())%in.Amount // the template holds the most (ADR 041, item 4.1)
		}
		snap := g.TakeSnapshot()
		st, err := g.Step(in)
		if err != nil {
			t.Fatalf("step %d: allowed intent %+v refused: %v", i, in, err)
		}
		steps = append(steps, st)
		if err := g.CheckInvariants(); err != nil {
			t.Fatalf("step %d after %+v: %v", i, in, err)
		}
		if err := g.CheckEvents(snap, st.Events); err != nil {
			t.Fatalf("step %d after %+v: %v", i, in, err)
		}
		if err := leaks.Check(g, st.Events); err != nil {
			t.Fatalf("step %d after %+v: %v (A-07)", i, in, err)
		}
		if (i+1)%every == 0 {
			checkCloneResume(t, g, i)
		}
	}
	if seed%4 != 0 { // the replay and the undo cost two more games (EV-29)
		return
	}
	if len(focus) == 0 && flags&8 == 0 { // a replay starts without the focus items, at 4 souls
		if _, err := Replay(s, steps); err != nil {
			t.Fatalf("replay: %v (A-08)", err)
		}
	}
	checkUndoRedoFuzz(t, g, base, steps, r.last()*len(steps)/255)
}

// fuzzReader reads a fuzz input one byte at a time; past the end it
// reads 0.
type fuzzReader struct {
	b []byte
	i int
}

func (r *fuzzReader) next() byte {
	if r.i >= len(r.b) {
		return 0
	}
	r.i++
	return r.b[r.i-1]
}

func (r *fuzzReader) done() bool { return r.i >= len(r.b) }

// last is the input's last byte, 0 when it is empty: the step to roll
// back to before, as a share of the game.
func (r *fuzzReader) last() int {
	if len(r.b) == 0 {
		return 0
	}
	return int(r.b[len(r.b)-1])
}

// fuzzPick picks the intent byte c names. Three bytes in four pick among
// the moves that do something: not a pass, an end of turn or an offer of
// ¢, so a game moves on (EV-28).
func fuzzPick(c byte, allowed []Intent) Intent {
	n := int(c >> 2)
	if c&3 != 0 {
		var acts []Intent
		for _, in := range allowed {
			if in.Kind != IntentPass && in.Kind != IntentEndTurn && in.Kind != IntentGive {
				acts = append(acts, in)
			}
		}
		if len(acts) > 0 {
			return acts[n%len(acts)]
		}
	}
	return allowed[n%len(allowed)]
}

// checkCloneResume checks at one point of a game that a Clone saves to
// the same bytes and checksum, and that a save resumes to the same game
// (N-20, EV-30). Resume is checked at a clean state only.
func checkCloneResume(t *testing.T, g *Game, step int) {
	t.Helper()
	sum, err := g.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	c, err := g.Clone()
	if err != nil {
		t.Fatalf("step %d: clone: %v", step, err)
	}
	if got, cerr := c.Checksum(); cerr != nil || got != sum {
		t.Fatalf("step %d: the clone differs (err %v)", step, cerr)
	}
	if g.NestedAsk() {
		return
	}
	a, errA := g.Save()
	b, errB := c.Save()
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("step %d: the clone saves differently", step)
	}
	r, err := Resume(a, StateMeaning, fuzzSets...)
	if err != nil {
		t.Fatalf("step %d: resume: %v", step, err)
	}
	if got, err := r.Checksum(); err != nil || got != sum {
		t.Fatalf("step %d: the resumed game differs (err %v)", step, err)
	}
}

// checkUndoRedoFuzz rolls the game back to before step k and plays the
// undone steps again. Each step's checksum covers the whole state, the
// RNG included, so the undo is exact; the redo must end in the same
// bytes as the game (ADR 020, item 7).
func checkUndoRedoFuzz(t *testing.T, g *Game, base []byte, steps []StepRecord, k int) {
	t.Helper()
	r, err := ReplayFrom(base, steps[:k], fuzzSets...)
	if err != nil {
		t.Fatalf("undo to before step %d: %v", k, err)
	}
	undone, err := r.Save()
	if err != nil {
		t.Fatal(err)
	}
	if r, err = ReplayFrom(undone, steps[k:], fuzzSets...); err != nil {
		t.Fatalf("redo from step %d: %v", k, err)
	}
	a, errA := r.Save()
	b, errB := g.Save()
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("undo to before step %d, then redo, ends in a different state", k)
	}
}

// FuzzAllCards plays random games with every card (TS-05, "all cards").
// CI runs only the seed corpus; real fuzzing runs locally:
//
//	go test -run '^$' -fuzz=FuzzAllCards -fuzztime=10m -fuzzminimizetime=5s .
func FuzzAllCards(f *testing.F) {
	f.Add(uint64(1), uint8(0), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add(uint64(42), uint8(2), []byte(strings.Repeat("\x01\x00\x03\x02", 60)))
	f.Add(uint64(7), uint8(1), []byte(strings.Repeat("\x00", 200)))
	// Long games, with the replay and the undo (seed%4 == 0).
	// A visible trinket's purchase beside object 0, a trinket in its deck:
	// the leak check once read the unset Prev as object 0 (34.8).
	f.Add(uint64(0), uint8(0), longFuzzSeed(0, 3000))
	f.Add(uint64(12), uint8(4+2), longFuzzSeed(3, 3000))
	f.Add(uint64(40), uint8(8+2), longFuzzSeed(10, 3000))
	f.Add(uint64(52), uint8(8+4+1), longFuzzSeed(13, 3000))
	f.Add(uint64(76), uint8(4+2), longFuzzSeed(19, 3000))
	f.Fuzz(func(t *testing.T, seed uint64, flags uint8, choices []byte) {
		playFuzz(t, seed, flags, choices, nil)
	})
}

// longFuzzSeed is n bytes of a fixed random stream: a long seed input, so
// the seed corpus plays whole games (EV-28).
func longFuzzSeed(seed uint64, n int) []byte {
	rng := NewRNG(seed)
	out := make([]byte, n)
	for i := range out {
		out[i] = byte(rng.Intn(256)) //nolint:gosec // 0 to 255
	}
	return out
}

// FuzzFocused keeps the cards named in FOUR_SOULS_FOCUS (comma-separated)
// in every player's play area (TS-05, "focused" mode for new cards):
//
//	FOUR_SOULS_FOCUS=razor,d6 go test -run '^$' -fuzz=FuzzFocused -fuzztime=5m .
func FuzzFocused(f *testing.F) {
	focus := []CardRef{"razor", "coin_bag", "d6"}
	if env := os.Getenv("FOUR_SOULS_FOCUS"); env != "" {
		focus = nil
		for _, c := range strings.Split(env, ",") {
			focus = append(focus, CardRef(strings.TrimSpace(c)))
		}
	}
	f.Add(uint64(3), uint8(1), []byte(strings.Repeat("\x02\x05\x01", 80)))
	f.Add(uint64(9), uint8(0), []byte{1, 1, 1, 0, 0, 2, 3, 4})
	f.Add(uint64(4), uint8(4+8+2), longFuzzSeed(9, 3000))
	f.Fuzz(func(t *testing.T, seed uint64, flags uint8, choices []byte) {
		playFuzz(t, seed, flags, choices, focus)
	})
}
