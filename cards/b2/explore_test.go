package b2

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// Explore (ADR 039): a stack resolved one move at a time, as the
// website's step-by-step view asks it. Expected values come from the
// card texts and rules named next to each check (CLAUDE.md 5.25).

// footBomb is the website's example (internal/website/testdata,
// stacked-bomb-and-lucky-foot.json): Isaac's roll of 2, his Bomb! on
// Maggy, and his Lucky Foot on the roll, bottom first. Isaac also holds
// A Penny!, Maggy 2 Cents!.
const footBomb = `{"sets": ["b2"], "seed": 7, "setup": {
	"players": [
		{"character": "isaac", "items": ["lucky_foot"], "deactivated": ["lucky_foot"], "hand": ["a_penny"]},
		{"character": "maggy", "hand": ["two_cents"]}
	],
	"active": 0,
	"stack": [
		{"dice_roll": 2, "owner": 0},
		{"kind": "play", "card": "bomb", "owner": 0, "choices": ["player 2 (maggy)"]},
		{"kind": "activate", "card": "lucky_foot", "owner": 0, "choices": ["ask.roll_of 2"]}
	]
},
"action": {"player": 0, "kind": "pass"}}`

func explore(t *testing.T, payload string, moves ...engine.Move) engine.Exploration {
	t.Helper()
	x, err := engine.Explore([]byte(payload), moves, Set)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Moves) != len(moves) {
		t.Fatalf("%d results for %d moves", len(x.Moves), len(moves))
	}
	return x
}

// topFirst names the stack's items, top first: a card, or "roll N".
func topFirst(v engine.GameView) []string {
	var out []string
	for _, it := range slices.Backward(v.Stack) {
		switch it.Kind {
		case engine.StackRoll:
			out = append(out, "roll "+strconv.Itoa(it.Roll))
		case engine.StackDamage:
			out = append(out, "damage")
		default:
			out = append(out, string(it.Card))
		}
	}
	return out
}

// holder is who holds priority, or -1.
func holder(v engine.GameView) engine.PlayerID {
	if v.Waiting.Kind != engine.PromptPriority {
		return -1
	}
	return v.Waiting.Player
}

func resolved(r engine.MoveResult) []string {
	var out []string
	for _, e := range r.Events {
		if e.Kind == engine.EvStackResolved {
			out = append(out, string(e.Card))
		}
	}
	return out
}

var (
	resolve = engine.Move{Kind: "resolve"}
	pass    = engine.Move{Kind: "pass"}
	throw   = engine.Move{Kind: "throw"}
)

func choose(labels ...string) engine.Move { return engine.Move{Kind: "choose", Choices: labels} }

// TestExploreThreeItemsStepByStep is 26.10's done-when 3.1: a stack of
// three resolves one item at a time, and a shorter list of moves gives
// the table back as it was.
func TestExploreThreeItemsStepByStep(t *testing.T) {
	x := explore(t, footBomb)
	// Bottom first in the setup, so Lucky Foot is on top (R-STACK-02);
	// priority goes to the top item's owner (wiki Situation-payload,
	// Priority).
	if got, want := topFirst(x.View), []string{"lucky_foot", "bomb", "roll 2"}; !slices.Equal(got, want) {
		t.Fatalf("stack %v, want %v", got, want)
	}
	if holder(x.View) != 0 {
		t.Fatalf("priority %d, want Isaac's 0", holder(x.View))
	}

	// Everyone passes, so Lucky Foot resolves (R-STACK-03). "Add up to
	// 2": its controller says how much, so the move stops at that
	// question (ADR 039, 2.3).
	moves := []engine.Move{resolve}
	x = explore(t, footBomb, moves...)
	if !x.Moves[0].Allowed || x.View.Waiting.Kind != engine.PromptChoose || x.View.Waiting.Player != 0 {
		t.Fatalf("after resolve: %+v, waiting %+v; want Isaac asked how much", x.Moves[0], x.View.Waiting)
	}
	if !slices.Contains(x.Options, "2") {
		t.Fatalf("options %v, want 2 among them (Lucky Foot: up to 2)", x.Options)
	}

	// Add 2: the roll of 2 is a 4 (Lucky Foot). Bomb! is on top now;
	// after an item resolves the active player gets priority first
	// (R-STACK-04, R-PRIO-02).
	moves = append(moves, choose("2"))
	x = explore(t, footBomb, moves...)
	if got, want := topFirst(x.View), []string{"bomb", "roll 4"}; !slices.Equal(got, want) {
		t.Fatalf("after choose: stack %v, want %v", got, want)
	}
	if holder(x.View) != 0 {
		t.Fatalf("after choose: priority %d, want the active player 0", holder(x.View))
	}
	if got := append(resolved(x.Moves[0]), resolved(x.Moves[1])...); !slices.Equal(got, []string{"lucky_foot"}) {
		t.Fatalf("resolve and choose resolved %v, want lucky_foot", got)
	}

	// Bomb! resolves: "Deal 1 damage to a … Player" puts its damage on
	// the stack aimed at Maggy; it is marked only when it resolves
	// (R-MECH-15).
	moves = append(moves, resolve)
	x = explore(t, footBomb, moves...)
	if got, want := topFirst(x.View), []string{"damage", "roll 4"}; !slices.Equal(got, want) {
		t.Fatalf("after Bomb!: stack %v, want %v", got, want)
	}
	if top := x.View.Stack[len(x.View.Stack)-1]; !top.Target.IsPlayer || top.Target.Player != 1 {
		t.Fatalf("damage aimed at %+v, want Maggy", top.Target)
	}
	if x.Damage[1] != 0 {
		t.Fatalf("Maggy's damage %d before the damage resolves, want 0", x.Damage[1])
	}

	moves = append(moves, resolve)
	x = explore(t, footBomb, moves...)
	if x.Damage[1] != 1 || topFirst(x.View)[0] != "roll 4" {
		t.Fatalf("after the damage: Maggy %d damage, stack %v; want 1 and the roll", x.Damage[1], topFirst(x.View))
	}

	moves = append(moves, resolve)
	x = explore(t, footBomb, moves...)
	if len(x.View.Stack) != 0 || holder(x.View) != 0 {
		t.Fatalf("after the roll: stack %v, priority %d; want empty, the active player", topFirst(x.View), holder(x.View))
	}

	// Back: the moves before the last give the table before it.
	x = explore(t, footBomb, moves[:2]...)
	if got := topFirst(x.View); !slices.Equal(got, []string{"bomb", "roll 4"}) || x.Damage[1] != 0 {
		t.Fatalf("back two moves: stack %v, Maggy %d damage", got, x.Damage[1])
	}
}

// TestExploreResponseAndRefusal: a response between two resolutions,
// and a refused one that changes nothing.
func TestExploreResponseAndRefusal(t *testing.T) {
	moves := []engine.Move{resolve, choose("2"), {Kind: "play", Card: "a_penny"}}
	x := explore(t, footBomb, moves...)
	// Isaac, the active player, has a loot play (R-TURN-05) and
	// priority (R-CARD-08): A Penny! goes on top of Bomb!.
	if got, want := topFirst(x.View), []string{"a_penny", "bomb", "roll 4"}; !slices.Equal(got, want) {
		t.Fatalf("after the play: stack %v, want %v", got, want)
	}
	moves = append(moves, resolve)
	x = explore(t, footBomb, moves...)
	if x.View.Players[0].Cents != 1 || topFirst(x.View)[0] != "bomb" {
		t.Fatalf("after A Penny!: Isaac %d¢, stack %v; want 1¢ (Gain 1¢) and Bomb! on top", x.View.Players[0].Cents, topFirst(x.View))
	}

	// Isaac passes once: priority goes on in turn order (R-PRIO-02),
	// to Maggy.
	moves = append(moves, pass)
	x = explore(t, footBomb, moves...)
	if holder(x.View) != 1 {
		t.Fatalf("after a pass: priority %d, want Maggy's 1", holder(x.View))
	}
	// Maggy has no loot play on Isaac's turn (R-TURN-05, R-CARD-08).
	moves = append(moves, engine.Move{Kind: "play", Card: "two_cents"})
	x = explore(t, footBomb, moves...)
	last := x.Moves[len(x.Moves)-1]
	if last.Allowed || last.Rule != "R-CARD-08" || last.Say.IsZero() {
		t.Fatalf("Maggy's play: %+v, want refused by R-CARD-08 with a message", last)
	}
	if x.View.Players[1].HandSize != 1 || topFirst(x.View)[0] != "bomb" || holder(x.View) != 1 {
		t.Fatalf("after the refusal: hand %d, stack %v, priority %d; want nothing changed", x.View.Players[1].HandSize, topFirst(x.View), holder(x.View))
	}
	// The moves after a refusal still run: Maggy passes, Bomb! resolves.
	moves = append(moves, resolve)
	x = explore(t, footBomb, moves...)
	if got := resolved(x.Moves[len(x.Moves)-1]); !slices.Equal(got, []string{"bomb"}) {
		t.Fatalf("resolve after the refusal resolved %v, want bomb", got)
	}
}

// TestExploreThrow: Book of Sin's roll waits for its throw (ADR 014);
// a resolve stops there, a throw makes it.
func TestExploreThrow(t *testing.T) {
	const book = `{"sets": ["b2"], "seed": 3, "setup": {
		"players": [{"character": "isaac", "items": ["book_of_sin"], "deactivated": ["book_of_sin"]}, {"character": "maggy"}],
		"active": 0,
		"rolls": [1],
		"stack": [{"kind": "activate", "card": "book_of_sin", "owner": 0}]
	}}`
	// Roll-: the roll is made after the ability resolves (R-ABIL-24);
	// its roller throws it (R-DICE-02).
	x := explore(t, book, resolve)
	if x.View.Waiting.Kind != engine.PromptThrow || x.View.Waiting.Player != 0 {
		t.Fatalf("after resolve: waiting %+v, want Isaac's throw", x.View.Waiting)
	}
	moves := []engine.Move{resolve, throw}
	for range 5 {
		x = explore(t, book, moves...)
		if len(x.View.Stack) == 0 {
			break
		}
		moves = append(moves, resolve)
	}
	// "1-2: Gain 1¢", with the roll of 1 the setup names.
	if len(x.View.Stack) != 0 || x.View.Players[0].Cents != 1 {
		t.Fatalf("stack %v, Isaac %d¢; want empty and 1¢", topFirst(x.View), x.View.Players[0].Cents)
	}
}

// TestExploreErrors: a move that can't be made names itself; more than
// the cap is an error that says the cap.
func TestExploreErrors(t *testing.T) {
	cases := []struct {
		moves []engine.Move
		want  string
	}{
		{[]engine.Move{throw}, "move 1 (throw): throw: no roll waits"},
		{[]engine.Move{choose("2")}, "move 1 (choose): choose: no question is open"},
		{[]engine.Move{resolve, pass}, "move 2 (pass): pass: no player has priority"},
		{[]engine.Move{resolve, choose("9")}, `move 2 (choose): "9" is not an option`},
		{[]engine.Move{{Kind: "play", Card: "bomb"}}, `move 1 (play bomb): "bomb" is not in player 0's hand`},
		{[]engine.Move{{Kind: "attack"}}, `unknown move kind "attack"`},
		{[]engine.Move{{Kind: "play", Card: "a_penny", Choices: []string{"x"}}}, `choices ["x"] left`},
		{make([]engine.Move, engine.MaxExploreMoves+1), "101 moves; at most 100"},
	}
	for _, c := range cases {
		_, err := engine.Explore([]byte(footBomb), c.moves, Set)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: error %v, want %q", c.moves, err, c.want)
		}
	}
	empty := `{"sets": ["b2"], "setup": {"players": [{"character": "isaac"}, {"character": "maggy"}]}}`
	if _, err := engine.Explore([]byte(empty), []engine.Move{resolve}, Set); err == nil || !strings.Contains(err.Error(), "the stack is empty") {
		t.Errorf("resolve on an empty stack: %v", err)
	}
	// 100 moves pass the cap: the first one's own error shows.
	if _, err := engine.Explore([]byte(empty), make([]engine.Move, engine.MaxExploreMoves), Set); err == nil || strings.Contains(err.Error(), "at most") {
		t.Errorf("100 empty moves: %v, want a move error, not the cap", err)
	}
}
