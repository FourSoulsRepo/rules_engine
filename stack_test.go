package rulesengine

import (
	"errors"
	"testing"
)

// toAction runs a test game to the active player's open action phase.
func toAction(t *testing.T, players int) *Game {
	t.Helper()
	g := newTestGame(t, players)
	passUntilStep(t, g, StepAction)
	return g
}

// throwPending throws the die of every roll that waits for it: tests
// throw for the roller (15.59).
func throwPending(t *testing.T, g *Game) []Event {
	t.Helper()
	var out []Event
	for g.Prompt().Kind == PromptThrow {
		ev, err := g.Apply(Intent{Player: g.Prompt().Player, Kind: IntentThrow})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, ev...)
	}
	return out
}

func pass(t *testing.T, g *Game) []Event {
	t.Helper()
	thrown := throwPending(t, g)
	ev, err := g.Apply(Intent{Player: g.Prompt().Player, Kind: IntentPass})
	if err != nil {
		t.Fatal(err)
	}
	return append(thrown, ev...)
}

func resolved(ev []Event) []string {
	var out []string
	for _, e := range ev {
		if e.Kind == EvStackResolved {
			out = append(out, e.Label.String())
		}
	}
	return out
}

func TestStackIsLastInFirstOut(t *testing.T) {
	g := toAction(t, 3)
	a := g.Turn.Active
	b := g.next(a)
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: a, Label: eventRoll.Msg()})
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: b, Label: eventAttackRoll.Msg()})

	// Priority starts with the controller of the newest item (R-PRIO-03).
	if p := g.Prompt(); p.Player != b {
		t.Fatalf("priority with %d, want %d (R-PRIO-03)", p.Player, b)
	}
	var order []string
	for range 3 {
		order = append(order, resolved(pass(t, g))...)
	}
	if len(order) != 1 || order[0] != "event.attack_roll" {
		t.Fatalf("after one round of passes resolved %v, want the newest first (R-STACK-02)", order)
	}
	// After a resolution priority starts with the active player (R-STACK-04).
	if p := g.Prompt(); p.Player != a {
		t.Fatalf("after resolving, priority with %d, want active %d", p.Player, a)
	}
	for range 3 {
		order = append(order, resolved(pass(t, g))...)
	}
	if len(order) != 2 || order[1] != "event.roll" {
		t.Fatalf("resolved %v, want the attack roll, then the roll", order)
	}
	// Empty stack in the action phase: back to the active player (R-TURN-09).
	if !g.inOpenActionPhase() || g.Prompt().Player != a {
		t.Errorf("after the stack emptied: step %d, prompt %+v", g.Turn.Step, g.Prompt())
	}
}

func TestEveryonePassesBeforeResolution(t *testing.T) {
	g := toAction(t, 4)
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: g.Turn.Active, Label: eventRoll.Msg()})
	for i := range 3 {
		if r := resolved(pass(t, g)); len(r) != 0 {
			t.Fatalf("resolved after %d of 4 passes (R-STACK-03)", i+1)
		}
	}
	if r := resolved(pass(t, g)); len(r) != 1 {
		t.Fatal("did not resolve after all 4 players passed")
	}
}

func TestActivePlayerMayPassWithAStack(t *testing.T) {
	g := toAction(t, 2)
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: g.Turn.Active})
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentPass}); err != nil {
		t.Errorf("with something on the stack the active player may pass: %v", err)
	}
}

func TestNoEndTurnWithAStack(t *testing.T) {
	g := toAction(t, 2)
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: g.Turn.Active})
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentEndTurn}); err == nil {
		t.Error("ended the turn with something on the stack (R-TURN-06)")
	}
}

func TestPlayLoot(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	card := g.Players[a].Hand[0]
	hand := len(g.Players[a].Hand)
	if _, err := g.Apply(Intent{Player: a, Kind: IntentPlayLoot, Objects: []ObjectID{card}}); err != nil {
		t.Fatal(err)
	}
	if len(g.Stack) != 1 || g.Stack[0].Kind != StackLoot || len(g.Players[a].Hand) != hand-1 {
		t.Fatalf("stack %v, hand %d", g.Stack, len(g.Players[a].Hand))
	}
	if g.Object(g.Stack[0].Source).Zone.Kind != ZoneStack {
		t.Error("a played loot is on the stack (R-MECH-45)")
	}
	// The loot play is used up (R-CARD-08, R-TURN-05).
	next := g.Players[a].Hand[0]
	_, err := g.Apply(Intent{Player: a, Kind: IntentPlayLoot, Objects: []ObjectID{next}})
	var re *RuleError
	if !errors.As(err, &re) || re.Rule != "R-CARD-08" {
		t.Errorf("second loot: %v, want R-CARD-08", err)
	}
	pass(t, g)
	pass(t, g)
	if len(g.Stack) != 0 || len(g.Discards[LootDeck]) != 1 {
		t.Errorf("after resolving: stack %d, loot discard %d (R-CARD-07)", len(g.Stack), len(g.Discards[LootDeck]))
	}
}

// A loot card that leaves the stack says so, from its object on the
// stack (15.74): resolved or cancelled.
func TestLootLeavesTheStackWithAnEvent(t *testing.T) {
	discarded := func(ev []Event, prev ObjectID) bool {
		for _, e := range ev {
			if e.Kind == EvDiscarded && e.Prev == prev && e.Text == "stack" && e.Card != "" {
				return true
			}
		}
		return false
	}
	g := toAction(t, 2)
	a := g.Turn.Active
	if _, err := g.Apply(Intent{Player: a, Kind: IntentPlayLoot, Objects: []ObjectID{g.Players[a].Hand[0]}}); err != nil {
		t.Fatal(err)
	}
	src := g.Stack[0].Source
	ev := pass(t, g)
	ev = append(ev, pass(t, g)...)
	if !discarded(ev, src) {
		t.Errorf("resolved loot: no discarded event from object %d in %v", src, ev)
	}
	g = toAction(t, 2)
	a = g.Turn.Active
	if _, err := g.Apply(Intent{Player: a, Kind: IntentPlayLoot, Objects: []ObjectID{g.Players[a].Hand[0]}}); err != nil {
		t.Fatal(err)
	}
	it := g.Stack[0]
	g.events = nil
	g.CancelStackItem(it.ID)
	if !discarded(g.events, it.Source) {
		t.Errorf("cancelled loot: no discarded event from object %d in %v", it.Source, g.events)
	}
}

func TestOnlyTheActivePlayerHasALootPlay(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	b := g.next(a)
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: a})
	pass(t, g) // a passes; b gets priority
	if g.Prompt().Player != b {
		t.Fatalf("priority with %d", g.Prompt().Player)
	}
	_, err := g.Apply(Intent{Player: b, Kind: IntentPlayLoot, Objects: []ObjectID{g.Players[b].Hand[0]}})
	if err == nil {
		t.Error("a non-active player played loot without an ability allowing it (R-CARD-08)")
	}
}

// pushRoll puts a roll of p on the stack, as a card's roll effect does;
// p throws its die first (R-DICE-02).
func pushRoll(g *Game, p PlayerID) int {
	return g.push(StackItem{Kind: StackRoll, Controller: p, Label: eventRoll.Msg()})
}

func TestRollGoesOnTheStack(t *testing.T) {
	g := toAction(t, 2)
	pushRoll(g, g.Turn.Active)
	g.run()
	throwPending(t, g)
	if len(g.Stack) != 1 || g.Stack[0].Kind != StackRoll || g.Stack[0].Roll < 1 || g.Stack[0].Roll > 6 {
		t.Fatalf("stack %+v (R-DICE-01, R-DICE-02)", g.Stack)
	}
}

func TestNoValueBeforeTheThrow(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	b := g.next(a)
	g.ForceRolls(4)
	pushRoll(g, a)
	g.run()
	if w := g.Prompt(); w.Kind != PromptThrow || w.Player != a || w.Text.String() != "event.roll" {
		t.Fatalf("prompt %+v; the roller throws before anyone acts (15.59)", w)
	}
	if g.Stack[0].Roll != 0 || len(g.forcedRolls) != 1 {
		t.Fatalf("roll %d, %d forced left; no value exists before the throw", g.Stack[0].Roll, len(g.forcedRolls))
	}
	for _, in := range []Intent{{Player: a, Kind: IntentPass}, {Player: b, Kind: IntentThrow}} {
		if _, err := g.Apply(in); err == nil {
			t.Errorf("%+v accepted while the roll waits for its throw", in)
		}
	}
	if got := g.Allowed(a); len(got) != 1 || got[0].Kind != IntentThrow {
		t.Errorf("allowed %+v; only the throw", got)
	}
	ev, err := g.Apply(Intent{Player: a, Kind: IntentThrow})
	if err != nil {
		t.Fatal(err)
	}
	if g.Stack[0].Roll != 4 {
		t.Errorf("roll %d; the forced roll decides the value", g.Stack[0].Roll)
	}
	if !hasEvent(ev, EvDiceRolled, 4, "") {
		t.Errorf("events %+v; the throw rolls a 4", ev)
	}
	if w := g.Prompt(); w.Kind != PromptPriority || w.Player != a {
		t.Errorf("prompt %+v; after the throw the roller gets priority (R-PRIO-03)", w)
	}
}

func TestRerollAsksTheRoller(t *testing.T) {
	g := newAbilityGame(t)
	a := g.Turn.Active
	b := g.next(a)
	d6 := giveItem(g, b, "d6")
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: a})
	pass(t, g) // a passes; b rerolls a's roll
	g.ForceRolls(5)
	activate(t, g, b, d6, 0)
	choose(t, g, "ask.roll_of 3")
	for g.Prompt().Kind == PromptPriority { // no throwing helpers here
		if _, err := g.Apply(Intent{Player: g.Prompt().Player, Kind: IntentPass}); err != nil {
			t.Fatal(err)
		}
	}
	if w := g.Prompt(); w.Kind != PromptThrow || w.Player != a || g.Stack[0].Roll != 0 {
		t.Fatalf("prompt %+v, roll %d; the roll's own player throws again (R-MECH-47)", w, g.Stack[0].Roll)
	}
	ev := throwPending(t, g)
	if g.Stack[0].Roll != 5 || !hasEvent(ev, EvDiceRolled, 5, "reroll") {
		t.Errorf("roll %d, events %+v; the reroll throws a 5", g.Stack[0].Roll, ev)
	}
}

func TestRollGoneBeforeItsThrow(t *testing.T) {
	g := toAction(t, 2)
	id := pushRoll(g, g.Turn.Active)
	g.CancelStackItem(id)
	g.run()
	if w := g.Prompt(); w.Kind != PromptPriority {
		t.Errorf("prompt %+v; a roll that left the stack is never thrown", w)
	}
}

func hasEvent(ev []Event, kind EventKind, amount int, text string) bool {
	for _, e := range ev {
		if e.Kind == kind && e.Amount == amount && e.Text == text {
			return true
		}
	}
	return false
}

// A changed roll names the card that changed it and the roll (15.76).
func TestRollChangedNamesItsSource(t *testing.T) {
	g := toAction(t, 2)
	p := g.Turn.Active
	id := g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: p})
	src := g.Players[p].Character
	changed := func(want int) {
		t.Helper()
		for _, e := range g.events {
			if e.Kind == EvRollChanged && e.Amount == want && e.Source == src && e.StackID == id && e.Player == p {
				return
			}
		}
		t.Errorf("no roll_changed to %d from %d for roll %d in %+v", want, src, id, g.events)
	}
	g.events = nil
	g.SetRoll(id, 5, src)
	changed(5)
	g.events = nil
	ModifyRoll(1, 0).apply(&Ctx{G: g, Controller: p, Source: src, Targets: []Chosen{{StackID: id}}})
	changed(6)
}

// checkedAgain reports whether the roll id, last checked at its value,
// meets "would roll" triggers again as it tries to resolve (R-DICE-13).
func checkedAgain(t *testing.T, g *Game, id int) bool {
	t.Helper()
	g.events = nil
	g.resolveTop()
	for _, e := range g.events {
		if e.Kind == EvRollWouldResolve && e.StackID == id {
			return true
		}
	}
	return false
}

// A reroll is a new throw: a 1 again is checked again (19.66).
func TestRerollToTheSameValueIsCheckedAgain(t *testing.T) {
	g := toAction(t, 2)
	id := g.push(StackItem{Kind: StackRoll, Roll: 1, Controller: g.Turn.Active})
	g.Stack[0].Checked = 2 // "would roll" triggers saw the 1
	g.ForceRolls(1)
	g.Reroll(id)
	g.Waiting = Prompt{} // let the queued throw run
	g.run()
	throwPending(t, g)
	if g.Stack[0].Roll != 1 {
		t.Fatalf("roll %d; the reroll throws a 1", g.Stack[0].Roll)
	}
	if !checkedAgain(t, g, id) {
		t.Error("a reroll to 1 skipped the \"would roll\" check")
	}
}

// A roll changed and changed back was still changed (19.66).
func TestRollChangedBackIsCheckedAgain(t *testing.T) {
	g := toAction(t, 2)
	p := g.Turn.Active
	id := g.push(StackItem{Kind: StackRoll, Roll: 1, Controller: p})
	g.Stack[0].Checked = 2
	ctx := &Ctx{G: g, Controller: p, Targets: []Chosen{{StackID: id}}}
	ModifyRoll(1, 0).apply(ctx)
	ModifyRoll(-1, 0).apply(ctx)
	if !checkedAgain(t, g, id) {
		t.Error("a 1 changed to 2 and back skipped the \"would roll\" check")
	}
}

// A roll set to its own value is not changed (R-DICE-13).
func TestRollSetToItsValueIsNotCheckedAgain(t *testing.T) {
	g := toAction(t, 2)
	id := g.push(StackItem{Kind: StackRoll, Roll: 1, Controller: g.Turn.Active})
	g.Stack[0].Checked = 2
	g.SetRoll(id, 1, 0)
	if checkedAgain(t, g, id) {
		t.Error("a 1 set to 1 met the \"would roll\" check again")
	}
}
