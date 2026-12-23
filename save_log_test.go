package rulesengine

import (
	"bytes"
	"errors"
	"math/rand/v2"
	"slices"
	"testing"
)

// nestSet has an item whose question is nested: it is asked inside an
// effect, so a save at it replays the steps since the last clean state
// (19.177).
var nestSet = CardSet{Name: "nests", Cards: []CardDef{
	{Ref: "nest_bag", Kind: TreasureCard, Outside: true, Tap: true, Abilities: []Ability{{
		Kind: Activated, Text: "↷: Gain 1¢, then choose: gain 1¢ or 2¢.", Costs: []Cost{Tap()},
		Effects: []Effect{EffectFunc(func(c *Ctx) {
			c.G.Players[c.Controller].Cents++
			c.Do(Ask(func(c *Ctx, a []int) { c.G.Players[c.Controller].Cents += 1 + a[0] },
				Question{Options: func(*Ctx, []int) []Msg { return []Msg{PlayerOption(0), PlayerOption(1)} }}))
		})},
	}}},
}}

var longSets = []CardSet{testSet, abilitySet, panicSet, nestSet}

// longGame plays n random steps of a 2-player game where each player has
// a nest bag and a bug bag; the bug bags are never activated. It calls
// each after every step.
func longGame(t *testing.T, n int, each func(g *Game)) *Game {
	t.Helper()
	g, _, err := NewGame(Setup{Seed: 21, Players: 2, Sets: longSets})
	if err != nil {
		t.Fatal(err)
	}
	g.WinSouls = 1000 // the game must last n steps
	throwFirstRoll(t, g)
	for p := range g.Players {
		giveItem(g, PlayerID(p), "nest_bag")
		giveItem(g, PlayerID(p), "bug_bag")
	}
	if _, err := g.Save(); err != nil { // the direct changes become the origin
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(21, 5)) //nolint:gosec // test moves, not security
	for i := range n {
		if g.Over {
			t.Fatalf("the game ended at step %d", i)
		}
		p := g.Prompt()
		allowed := slices.DeleteFunc(g.Allowed(p.Player), func(in Intent) bool {
			return in.Kind == IntentActivate && g.Object(in.Objects[0]).Card == "bug_bag"
		})
		in := fuzzPick(byte(rng.Uint32()), allowed) //nolint:gosec // any low byte
		if in.Kind == IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if _, err := g.Step(in); err != nil {
			t.Fatalf("step %d: %+v refused: %v", i, in, err)
		}
		each(g)
	}
	return g
}

// TestSaveLogStaysShort: the save origin moves forward at a clean state
// every originEvery steps, so the log of steps since it stays short all
// game (EV-53). A nested-ask save and the panic restore still work late
// in the game, from a moved origin.
func TestSaveLogStaysShort(t *testing.T) {
	longest, nested := 0, 0
	g := longGame(t, 4000, func(g *Game) {
		longest = max(longest, len(g.saved.since))
		if g.NestedAsk() {
			nested++
		}
	})
	// The bound is the design (EV-53): the origin lags at most
	// originEvery steps at a clean state, plus the steps of one nested
	// ask, which are few here (one question). Whatever originEvery is,
	// the log stays a small share of the game.
	if longest > originEvery+8 || longest > 400 {
		t.Errorf("the save log grew to %d steps; at most %d plus a nested ask (EV-53)", longest, originEvery)
	}
	if nested == 0 {
		t.Fatal("no nested ask in 4,000 steps: the nested-ask save is not tested")
	}

	// A save at a nested ask round-trips (19.177).
	a := activateLate(t, g, "nest_bag")
	passWhile(t, g, func() bool { return len(g.Stack) > 0 && !g.NestedAsk() })
	if !g.NestedAsk() || g.Prompt().Kind != PromptChoose {
		t.Fatalf("prompt %+v; the nest bag's nested question", g.Prompt())
	}
	data, err := g.Save()
	if err != nil {
		t.Fatalf("save at a nested ask: %v", err)
	}
	l, err := Load(data, longSets...)
	if err != nil {
		t.Fatalf("load at a nested ask: %v", err)
	}
	cents := g.Players[a].Cents
	answer := Intent{Player: a, Kind: IntentChoose, Choice: 1}
	var rec StepRecord
	for _, x := range []*Game{g, l} {
		if rec, err = x.Step(answer); err != nil {
			t.Fatal(err)
		}
	}
	// nest_bag: the second option gains 2¢.
	if g.Players[a].Cents != cents+2 {
		t.Errorf("cents %d; the answer gains 2¢ from %d", g.Players[a].Cents, cents)
	}
	if err = sameSave(g, l); err != nil {
		t.Fatalf("saved at a nested ask, loaded and answered: %v", err)
	}
	// The save is a rollback checkpoint too: ReplayFrom it and the steps
	// since rebuilds the game (EV-47).
	r, err := ReplayFrom(data, []StepRecord{rec}, longSets...)
	if err != nil {
		t.Fatalf("replay from a nested-ask save: %v", err)
	}
	if err = sameSave(g, r); err != nil {
		t.Fatalf("replayed from a nested-ask save: %v", err)
	}

	// The panic restore puts back the exact state, replaying from the
	// moved origin (ADR 048, Decision 2).
	passWhile(t, g, func() bool { return len(g.Stack) > 0 })
	activateLate(t, g, "bug_bag")
	before, err := stepToPanic(t, g)
	var ie *InternalError
	if !errors.As(err, &ie) || ie.Broken {
		t.Fatalf("error %v; a restored *InternalError (ADR 048, 2.3)", err)
	}
	if err := sameSave(g, before); err != nil {
		t.Fatalf("after the panic: %v (ADR 048, 2.3)", err)
	}
}

// activateLate passes (or ends the turn) until a player may activate an
// item named card, and activates it. It returns that player.
func activateLate(t *testing.T, g *Game, card CardRef) PlayerID {
	t.Helper()
	for range 200 {
		throwPending(t, g)
		p := g.Prompt()
		for _, in := range g.Allowed(p.Player) {
			if in.Kind == IntentActivate && g.Object(in.Objects[0]).Card == card {
				if _, err := g.Step(in); err != nil {
					t.Fatal(err)
				}
				return p.Player
			}
		}
		allowed := g.Allowed(p.Player)
		in := allowed[0]
		for _, kind := range []IntentKind{IntentEndTurn, IntentPass} {
			if i := slices.IndexFunc(allowed, func(in Intent) bool { return in.Kind == kind }); i >= 0 {
				in = allowed[i]
			}
		}
		if in.Kind == IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if _, err := g.Step(in); err != nil {
			t.Fatal(err)
		}
	}
	t.Fatalf("no one could activate %s", card)
	return 0
}

// sameSave reports whether two games save to the same bytes.
func sameSave(g, c *Game) error {
	a, errA := g.Save()
	b, errB := c.Save()
	if err := errors.Join(errA, errB); err != nil {
		return err
	}
	if !bytes.Equal(a, b) {
		return errors.New("the saves differ")
	}
	return nil
}

// TestSnapshotKeepsNoSaveLog: Snapshot copies the game without the save
// log (EV-53), and it is the same game: same checksum and save.
func TestSnapshotKeepsNoSaveLog(t *testing.T) {
	g, _ := recordGame(t, Setup{Seed: 5, Players: 3, Sets: []CardSet{testSet, abilitySet}}, 40)
	if len(g.saved.since) == 0 {
		t.Fatal("no steps logged")
	}
	s := g.Snapshot()
	if !s.saved.off || s.saved.origin != nil || s.saved.since != nil {
		t.Errorf("snapshot tracking %+v; off, with no origin or steps", s.saved)
	}
	a, errA := g.Checksum()
	b, errB := s.Checksum()
	if errA != nil || errB != nil || a != b {
		t.Fatalf("checksums %x and %x (%v, %v)", a, b, errA, errB)
	}
	// It plays on without logging: a bot's world never saves.
	in := g.Allowed(s.Prompt().Player)[0]
	if in.Kind == IntentDiscard {
		in.Objects = in.Objects[:s.Prompt().Count]
	}
	if _, err := s.Apply(in); err != nil {
		t.Fatal(err)
	}
	if s.saved.since != nil || s.saved.origin != nil {
		t.Error("a snapshot logged a step")
	}
	// A save at a clean state works and turns the tracking on.
	if err := sameSave(g.Snapshot(), g.Snapshot()); err != nil {
		t.Fatal(err)
	}
}

// TestCloneObjectsHaveRoom: a clone's object list has spare room, so
// its first new object does not copy the list again (EV-52).
func TestCloneObjectsHaveRoom(t *testing.T) {
	g := newAbilityGame(t)
	for _, c := range []*Game{g.clone(true), g.Snapshot()} {
		if cap(c.Objects)-len(c.Objects) < objectsRoom {
			t.Errorf("objects %d, capacity %d; at least %d spare", len(c.Objects), cap(c.Objects), objectsRoom)
		}
		first := &c.Objects[0]
		giveItem(c, 0, "coin_bag")
		if &c.Objects[0] != first {
			t.Error("the first new object copied the list")
		}
	}
}
