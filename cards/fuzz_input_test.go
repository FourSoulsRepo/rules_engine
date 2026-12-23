package cards

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// maxFuzzSteps caps one fuzz game. Every step hashes the whole state, so
// longer inputs only slow fuzzing down.
const maxFuzzSteps = 2000

// fuzzBytes reads a fuzz input one byte at a time; past the end it
// reads 0.
type fuzzBytes struct {
	b []byte
	i int
}

func (r *fuzzBytes) next() byte {
	if r.i >= len(r.b) {
		return 0
	}
	r.i++
	return r.b[r.i-1]
}

func (r *fuzzBytes) done() bool { return r.i >= len(r.b) }

// last is the input's last byte, 0 when it is empty.
func (r *fuzzBytes) last() byte {
	if len(r.b) == 0 {
		return 0
	}
	return r.b[len(r.b)-1]
}

// nextMove reads one move from the input: who answers, when several may
// at once (start-of-game choices, 20.22), from a byte of its own (EV-31);
// then the intent. ok is false when the player may do nothing.
func nextMove(g *engine.Game, r *fuzzBytes) (p engine.Prompt, allowed []engine.Intent, in engine.Intent, ok bool) {
	who := g.Prompt().Who()
	if len(who) == 0 {
		return g.Prompt(), nil, engine.Intent{}, false
	}
	seat := who[0]
	if len(who) > 1 {
		seat = who[int(r.next())%len(who)]
	}
	p = g.PromptFor(seat)
	allowed = g.Allowed(p.Player)
	if len(allowed) == 0 {
		return p, nil, engine.Intent{}, false
	}
	in = pickIntent(r.next(), allowed)
	if in.Kind == engine.IntentDiscard {
		in.Objects = in.Objects[:p.Count]
	}
	if in.Kind == engine.IntentGive {
		in.Amount = 1 + int(r.next())%in.Amount // the template holds the most (ADR 041, item 4.1)
	}
	return p, allowed, in, true
}

// pickIntent picks the intent byte c names. Three bytes in four pick
// among the moves that do something: not a pass, an end of turn or an
// offer of ¢. So a game moves on and ends more often (EV-28), as the
// sims prefer acting (pick).
func pickIntent(c byte, allowed []engine.Intent) engine.Intent {
	n := int(c >> 2)
	if c&3 != 0 {
		var acts []engine.Intent
		for _, in := range allowed {
			switch in.Kind {
			case engine.IntentPass, engine.IntentEndTurn, engine.IntentGive:
			default:
				acts = append(acts, in)
			}
		}
		if len(acts) > 0 {
			return acts[n%len(acts)]
		}
	}
	return allowed[n%len(allowed)]
}

// setsSetup is the game FuzzSets and FuzzHostile play: every real set,
// 2 to 4 players. Flag bit 2 adds rooms, bit 3 deck ratios, bit 6 giving
// ¢ (ADR 041). With 4 players bit 4 makes it 2 vs 2 (ADR 040); bit 5
// picks the teams: seats 0 and 2 against 1 and 3, or 0 and 1 against 2
// and 3.
func setsSetup(seed uint64, flags uint8) engine.Setup {
	s := engine.Setup{
		Seed: seed, Players: 2 + int(flags%3), Sets: Sets(), BonusSouls: true,
		Rooms: flags&4 != 0, DeckRatios: flags&8 != 0, GiveCents: flags&64 != 0,
	}
	if s.Players == 4 && flags&16 != 0 {
		s.Teams = []int{0, 1, 0, 1}
		if flags&32 != 0 {
			s.Teams = []int{0, 0, 1, 1}
		}
	}
	return s
}

// deepCheck says whether a fuzz input also replays its game and undoes
// and redoes part of it: one input in four, by seed. Those checks cost
// two more games; the fuzzer runs more inputs without them (EV-29).
func deepCheck(seed uint64) bool { return seed%4 == 0 }

// alongEvery is how many steps pass between the Clone and Resume checks
// of an input: 64, 128, 256 or 512, by seed (EV-30). One check costs
// about as much as twenty steps with the real sets; at this rate the checks
// cost what the replay and undo save.
func alongEvery(seed uint64) int { return 64 << (seed >> 2 & 3) }

// checkAlong checks, at one point of a game, that a Clone is the same
// game and shares nothing with it, and that a save resumes to the same
// game (N-20). Resume is checked at a clean state only: a nested-ask
// save is loadCheck's.
func checkAlong(t *testing.T, g *engine.Game, step int, sets []engine.CardSet) {
	t.Helper()
	c, err := g.Clone()
	if err != nil {
		t.Fatalf("step %d: clone: %v", step, err)
	}
	if err = sameGame(g, c); err != nil {
		t.Fatalf("step %d: clone: %v", step, err)
	}
	if err = enginetest.NoSharing(g, c); err != nil {
		t.Fatalf("step %d: clone: %v", step, err)
	}
	if g.NestedAsk() {
		return
	}
	data, err := g.Save()
	if err != nil {
		t.Fatalf("step %d: save: %v", step, err)
	}
	r, err := engine.Resume(data, engine.StateMeaning, sets...)
	if err != nil {
		t.Fatalf("step %d: resume: %v", step, err)
	}
	a, errA := g.Checksum()
	b, errB := r.Checksum()
	if errA != nil || errB != nil {
		t.Fatal(errA, errB)
	}
	if a != b {
		t.Fatalf("step %d: the resumed game differs", step)
	}
}

// checkTeamWin fails unless the winners of a 2 vs 2 game are whole
// teams: a winner's teammate wins too, alive or dead (R-WIN-07).
func checkTeamWin(t *testing.T, g *engine.Game) {
	t.Helper()
	if !g.Over || g.Teams == nil {
		return
	}
	if len(g.Winners) == 0 {
		t.Fatal("a 2 vs 2 game ended without winners (R-WIN-05)")
	}
	for _, w := range g.Winners {
		if m := g.Teammate(w); !slices.Contains(g.Winners, m) {
			t.Fatalf("winners %v: player %d won without teammate %d (R-WIN-07)", g.Winners, w, m)
		}
	}
}
