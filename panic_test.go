package rulesengine

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

// panicSet has a card whose effect is an engine bug: it changes the
// state, then panics (ADR 048, Decision 2).
var panicSet = CardSet{Name: "panics", Cards: []CardDef{
	{Ref: "bug_bag", Kind: TreasureCard, Outside: true, Tap: true, Abilities: []Ability{
		{Kind: Activated, Text: "↷: A bug.", Costs: []Cost{Tap()}, Effects: []Effect{EffectFunc(func(c *Ctx) {
			c.G.Players[c.Controller].Cents += 50
			c.G.Players[c.Controller].Damage++
			panic("test card: a bug")
		})}},
	}},
}}

func newPanicGame(t *testing.T) *Game {
	t.Helper()
	g, _, err := NewGame(Setup{Seed: 11, Players: 2, Sets: []CardSet{testSet, abilitySet, panicSet}})
	if err != nil {
		t.Fatal(err)
	}
	throwFirstRoll(t, g)
	passUntilStep(t, g, StepAction)
	return g
}

// stepToPanic passes until a step fails; it returns that error and a
// clone of the game just before it.
func stepToPanic(t *testing.T, g *Game) (*Game, error) {
	t.Helper()
	var before *Game
	var err error
	for range 20 {
		throwPending(t, g)
		before = g.clone(true)
		if _, err = g.Step(Intent{Player: g.Prompt().Player, Kind: IntentPass}); err != nil {
			break
		}
	}
	if err == nil {
		t.Fatal("the bug card never resolved")
	}
	return before, err
}

// TestApplyRecoversPanic: a panicking effect costs the one intent; the
// state is the one before it, and play goes on (ADR 048, Decision 2).
func TestApplyRecoversPanic(t *testing.T) {
	g := newPanicGame(t)
	a := g.Turn.Active
	bug := giveItem(g, a, "bug_bag")
	bags := []ObjectID{giveItem(g, a, "coin_bag"), giveItem(g, a, "coin_bag"), giveItem(g, g.next(a), "coin_bag")}
	if _, err := g.Save(); err != nil { // the direct changes become the origin
		t.Fatal(err)
	}
	g.ForceRolls(4, 5) // after the origin: its replay keeps them too
	// Steps since the origin, so the restore replays some.
	activate(t, g, a, bags[0], 0)
	resolveAll(t, g)
	activate(t, g, a, bug, 0)

	before, err := stepToPanic(t, g)
	var ie *InternalError
	if !errors.As(err, &ie) {
		t.Fatalf("error %v; a panic is an *InternalError (ADR 048, 2.2)", err)
	}
	if ie.Broken || ie.Value != "test card: a bug" || len(ie.Stack) == 0 || ie.Intent.Kind != IntentPass {
		t.Errorf("internal error %+v; the panic value, its stack and the intent, not broken (ADR 048, 2.2)", ie)
	}
	if !strings.Contains(err.Error(), "test card: a bug") || !strings.Contains(err.Error(), "panic_test.go") {
		t.Errorf("error text %q; the panic value and its stack", err.Error())
	}
	// The state before the step, saved and unsaved (ADR 048, 2.3).
	if !maps.Equal(g.maxHP, before.maxHP) {
		t.Errorf("max HP cache %v, before %v", g.maxHP, before.maxHP)
	}
	if !slices.Equal(g.forcedRolls, []int{4, 5}) {
		t.Errorf("forced rolls %v; the two forced before the step", g.forcedRolls)
	}
	if len(g.asks) != len(before.asks) || len(g.events) != 0 {
		t.Errorf("asks %d (before %d), events %d", len(g.asks), len(before.asks), len(g.events))
	}
	before.forcedRolls = []int{4, 5} // a Clone leaves them out; a save keeps them (EV-13)
	want, err := before.Save()
	if err != nil {
		t.Fatal(err)
	}
	got, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("after the panic the save differs from the one before the step (ADR 048, 2.3)\ngot  %s\nwant %s", got, want)
	}

	// Play goes on: another intent is accepted. Coin bag: "↷: Gain 3¢."
	p := g.Prompt().Player
	bag := bags[1]
	if p != a {
		bag = bags[2]
	}
	cents := g.Players[p].Cents
	if _, err := g.Step(Intent{Player: p, Kind: IntentActivate, Objects: []ObjectID{bag}}); err != nil {
		t.Fatalf("after a recovered panic: %v", err)
	}
	passWhile(t, g, func() bool { return len(g.Stack) > 1 })
	if g.Players[p].Cents != cents+3 {
		t.Errorf("cents %d; the coin bag gains 3¢ from %d", g.Players[p].Cents, cents)
	}
}

// TestApplyPanicWithoutSaveLog: with tracking off there is nothing to
// rebuild from, so the game is broken and refuses every later intent
// (ADR 048, 2.4 and 2.5).
func TestApplyPanicWithoutSaveLog(t *testing.T) {
	g := newPanicGame(t)
	a := g.Turn.Active
	bug := giveItem(g, a, "bug_bag")
	g.saved = tracking{off: true} // as an imagined world
	activate(t, g, a, bug, 0)
	_, err := stepToPanic(t, g)
	var ie *InternalError
	if !errors.As(err, &ie) || !ie.Broken {
		t.Fatalf("error %v; a broken *InternalError (ADR 048, 2.4)", err)
	}
	if !strings.Contains(err.Error(), "broken") {
		t.Errorf("error text %q; it says the game is broken", err.Error())
	}
	for _, in := range []Intent{{Player: g.Prompt().Player, Kind: IntentPass}, {Player: a, Kind: IntentEndTurn}} {
		if _, err := g.Apply(in); !errors.Is(err, ErrBroken) {
			t.Errorf("apply %+v after the break: %v; want ErrBroken (ADR 048, 2.5)", in, err)
		}
	}
	if _, err := g.Step(Intent{Player: g.Prompt().Player, Kind: IntentPass}); !errors.Is(err, ErrBroken) {
		t.Errorf("step after the break: %v; want ErrBroken (ADR 048, 2.5)", err)
	}
}

// TestInternalErrorUnwrap: a panic with an error value unwraps to it.
func TestInternalErrorUnwrap(t *testing.T) {
	cause := errors.New("cause")
	if err := error(&InternalError{Value: cause}); !errors.Is(err, cause) {
		t.Error("an error panic value unwraps")
	}
	if (&InternalError{Value: "text"}).Unwrap() != nil {
		t.Error("a non-error panic value unwraps to nil")
	}
}

// TestStepErrorKeepsChain: a failed Step changes neither the chain, the
// count nor the save log (EV-05).
func TestStepErrorKeepsChain(t *testing.T) {
	g := newPanicGame(t)
	a := g.Turn.Active
	bug := giveItem(g, a, "bug_bag")
	if _, err := g.Save(); err != nil {
		t.Fatal(err)
	}
	activate(t, g, a, bug, 0)
	chain, applied, since := g.Chain, 0, 0
	for range 20 {
		throwPending(t, g)
		chain, applied, since = g.Chain, g.Applied, len(g.saved.since)
		if _, err := g.Step(Intent{Player: g.Prompt().Player, Kind: IntentPass}); err != nil {
			break
		}
	}
	if g.Chain != chain || g.Applied != applied || len(g.saved.since) != since {
		t.Errorf("chain %d applied %d since %d; before the failed step %d %d %d", g.Chain, g.Applied, len(g.saved.since), chain, applied, since)
	}
}
