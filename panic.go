package rulesengine

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

// A panic in Apply is an engine bug. Apply recovers it, so one bug
// costs one refused move, not the process (ADR 048, Decision 2). The
// state before the step is rebuilt from the save log: the origin and
// the steps since it replay to it, as a load of a nested-ask save does.
// That costs nothing until a panic happens; a clone before every step
// would cost about 100 µs and 400 KB.

// InternalError is an engine bug found while applying an intent: a
// panic, with its value and stack. Broken says the state before the
// step could not be rebuilt; the game then refuses every later Apply
// with ErrBroken. Otherwise the game is as before the intent.
type InternalError struct {
	Value  any
	Stack  []byte
	Intent Intent
	Broken bool
}

func (e *InternalError) Error() string {
	state := "the game is as before it"
	if e.Broken {
		state = "the game is broken"
	}
	return fmt.Sprintf("rulesengine: internal error applying %+v (%s): %v\n%s", e.Intent, state, e.Value, e.Stack)
}

// Unwrap returns the panic value when it is an error.
func (e *InternalError) Unwrap() error {
	if err, ok := e.Value.(error); ok {
		return err
	}
	return nil
}

// ErrBroken means an internal error left the game half changed and its
// state before could not be rebuilt (no save log: an imagined world).
// The flag is not saved (ADR 048, Decision 2.6).
var ErrBroken = errors.New("rulesengine: an internal error broke the game; it cannot go on")

// originSide is what the origin's replay needs beyond its saved bytes:
// the unsaved state at that moment. maxHP drives checkMaxHP's first
// look; the forced rolls and picks (tests, sandbox, tutorials) are
// used up by the steps. Never changed in place, so a Clone shares it.
type originSide struct {
	maxHP     map[hpKey]int
	rolls     []int
	picks     []string
	pickCount int
	pickErr   error
}

// side takes the unsaved state for a new origin.
func (g *Game) side() originSide {
	return originSide{
		maxHP:     maps.Clone(g.maxHP),
		rolls:     slices.Clone(g.forcedRolls),
		picks:     slices.Clone(g.forcedPicks),
		pickCount: g.pickCount,
		pickErr:   g.pickErr,
	}
}

// setSide puts an origin's unsaved state on a game decoded from it.
func (g *Game) setSide(s originSide) {
	g.maxHP = maps.Clone(s.maxHP)
	g.forcedRolls = slices.Clone(s.rolls)
	g.forcedPicks = slices.Clone(s.picks)
	g.pickCount, g.pickErr = s.pickCount, s.pickErr
	g.saved.side = s
}

// stepMark is a few cheap facts of the state before a step. A rebuilt
// state must show the same, or it is not the state before.
type stepMark struct {
	rng       RNG
	chain     uint64
	applied   int
	objects   int
	askSeq    int
	since     int
	cleanAt   int
	rolls     int
	picks     int
	pickCount int
}

func (g *Game) mark() stepMark {
	return stepMark{
		rng: g.RNG, chain: g.Chain, applied: g.Applied, objects: len(g.Objects),
		askSeq: g.AskSeq, since: len(g.saved.since), cleanAt: g.saved.cleanAt,
		rolls: len(g.forcedRolls), picks: len(g.forcedPicks), pickCount: g.pickCount,
	}
}

// recoverStep turns a panic in Apply into an InternalError and puts
// back the state before the step. changed is false when the panic came
// before the step changed anything (in check, which changes nothing).
func (g *Game) recoverStep(in Intent, v any, stack []byte, before stepMark, changed bool) *InternalError {
	e := &InternalError{Value: v, Stack: stack, Intent: in}
	if changed && !g.restore(before) {
		g.broken, e.Broken = true, true
	}
	return e
}

// restore rebuilds the state before the step: the origin, then the
// steps since it, replayed as they were applied. It reports false when
// there is no save log or the rebuilt state does not match before.
func (g *Game) restore(before stepMark) bool {
	if g.saved.off || g.saved.origin == nil {
		return false
	}
	r, err := g.loadState(g.saved.origin)
	if err != nil {
		return false
	}
	r.setSide(g.saved.side)
	if err := r.replaySteps(g.saved.since); err != nil || r.broken || r.mark() != before {
		return false
	}
	r.changes = g.changes // the event check's log stays with the game
	*g = *r
	return true
}
