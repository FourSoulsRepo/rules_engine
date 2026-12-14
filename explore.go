package rulesengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// MaxExploreMoves is how many moves Explore takes (ADR 039, 2.10): each
// call replays them all.
const MaxExploreMoves = 100

// Move is one step of an exploration (ADR 039, 2): a small move on a
// situation's table, never more than its kind says.
//
//   - "resolve": players pass in turn order from the priority holder until
//     the top item has left the stack, a question opens, a roll waits
//     to be thrown, or the game ends.
//   - "pass": the priority holder passes once.
//   - "throw": throws the roll that waits.
//   - "choose": answers the open question with Choices, by option label,
//     as a step's choices; it stops when they run out.
//   - "play", "activate": a response by the priority holder, with Card,
//     Ability and Choices, as a payload's action.
//   - "give": the priority holder offers Amount¢ to the seat To (ADR
//     041); Choices answer the receiver's question.
type Move struct {
	Kind    string   `json:"kind"`
	Card    CardRef  `json:"card,omitempty"`
	Ability int      `json:"ability,omitempty"`
	Choices []string `json:"choices,omitempty"`
	To      *int     `json:"to,omitempty"`
	Amount  int      `json:"amount,omitempty"`
}

// label names a move in errors: its kind and card, "play bomb".
func (m Move) label() string {
	return SituationAction{Kind: m.Kind, Card: m.Card}.label()
}

// MoveResult is what one move did. A refused move changed nothing; Rule
// is the rule that refused it, Say the player's words (ADR 021).
type MoveResult struct {
	Allowed bool    `json:"allowed"`
	Rule    string  `json:"rule,omitempty"`
	Reason  string  `json:"reason,omitempty"` // English, for developers
	Say     Msg     `json:"say,omitzero"`
	Events  []Event `json:"events,omitempty"`
}

// Exploration is the table after a situation's moves (ADR 039, 3).
type Exploration struct {
	// Moves are the moves' results, in order.
	Moves []MoveResult
	// View is the table after the last move, as the judge sees it:
	// every hand, never deck order or the RNG.
	View GameView
	// Options are the open question's options by label (Game.Plain), as
	// a choose move names them; none when no question is open.
	Options []string
	// Damage is each player's marked damage.
	Damage []int
}

// Explore builds the table of a situation payload as RunSituation does
// and runs each move on it (ADR 039). The payload's action, steps and
// expect are not used: the moves take their place. A refused move stays
// in the result with its refusal and changes nothing; a move that can't
// be made (no roll waits for a throw, an unknown label) is an error that
// names it. No move settles beyond what its kind says.
func Explore(payload []byte, moves []Move, sets ...CardSet) (Exploration, error) {
	if len(moves) > MaxExploreMoves {
		return Exploration{}, fmt.Errorf("explore: %d moves; at most %d", len(moves), MaxExploreMoves)
	}
	var s Situation
	if err := json.Unmarshal(payload, &s); err != nil {
		return Exploration{}, fmt.Errorf("situation: %w", err)
	}
	g, err := s.build(sets)
	if err != nil {
		return Exploration{}, err
	}
	out := Exploration{Moves: make([]MoveResult, 0, len(moves))}
	for i, m := range moves {
		res, err := g.explore(m)
		if perr := g.takePickErr(); perr != nil {
			err = perr // a bad named pick comes first, as in RunSituation
		}
		if err != nil {
			return Exploration{}, fmt.Errorf("explore: move %d (%s): %s", i+1, m.label(), strings.TrimPrefix(err.Error(), "situation: "))
		}
		out.Moves = append(out.Moves, res)
	}
	out.View = g.View(Viewer{Kind: ViewJudge})
	if w := g.Prompt(); w.Kind == PromptChoose || w.Kind == PromptOrder {
		out.Options = g.PlainOptions()
	}
	for _, p := range g.Players {
		out.Damage = append(out.Damage, p.Damage)
	}
	return out, nil
}

// explore runs one move.
func (g *Game) explore(m Move) (MoveResult, error) {
	w := g.Prompt()
	switch m.Kind {
	case "choose":
		if w.Kind != PromptChoose && w.Kind != PromptOrder {
			return MoveResult{}, fmt.Errorf("choose: no question is open; the game waits for %s", waitingFor(w.Kind))
		}
		if len(m.Choices) == 0 {
			return MoveResult{}, fmt.Errorf("choose needs choices, options %v", g.PlainOptions())
		}
		return g.answerAll(nil, m.Choices)
	case "throw":
		if w.Kind != PromptThrow {
			return MoveResult{}, fmt.Errorf("throw: no roll waits to be thrown; the game waits for %s", waitingFor(w.Kind))
		}
		return g.applyMove(Intent{Player: w.Player, Kind: IntentThrow}, nil)
	}
	if w.Kind != PromptPriority {
		return MoveResult{}, fmt.Errorf("%s: no player has priority; the game waits for %s", m.Kind, waitingFor(w.Kind))
	}
	switch m.Kind {
	case "pass":
		return g.applyMove(Intent{Player: w.Player, Kind: IntentPass}, nil)
	case "resolve":
		return g.exploreResolve(w.Player)
	case "play", "activate", "give":
		in, err := SituationAction{Player: int(w.Player), Kind: m.Kind, Card: m.Card, Ability: m.Ability, To: m.To, Amount: m.Amount}.intent(g)
		if err != nil {
			return MoveResult{}, err
		}
		return g.applyMove(in, m.Choices)
	}
	return MoveResult{}, fmt.Errorf("unknown move kind %q (resolve, pass, throw, choose, play, activate, give)", m.Kind)
}

// applyMove applies in; when allowed, choices answer the questions that
// follow (answerAll). A refusal changes nothing (Game.Apply).
func (g *Game) applyMove(in Intent, choices []string) (MoveResult, error) {
	ev, err := g.Apply(in)
	if res, refused, rerr := refusal(err); refused || rerr != nil {
		return res, rerr
	}
	return g.answerAll(ev, choices)
}

// answerAll answers the open questions with choices, in order, and
// stops when they run out or no question is open; it never passes and
// never throws. A choice left with no question open is an error.
func (g *Game) answerAll(ev []Event, choices []string) (MoveResult, error) {
	for len(choices) > 0 {
		w := g.Prompt()
		if w.Kind != PromptChoose && w.Kind != PromptOrder {
			return MoveResult{}, fmt.Errorf("choices %q left: no question is open; the game waits for %s", choices, waitingFor(w.Kind))
		}
		var in Intent
		var err error
		if in, choices, err = g.answerIntent(w, choices); err != nil {
			return MoveResult{}, err
		}
		more, err := g.Apply(in)
		if err != nil {
			return MoveResult{}, err
		}
		ev = append(ev, more...)
	}
	return MoveResult{Allowed: true, Events: ev}, nil
}

// exploreResolve passes in turn order, from holder, until the item on top
// of the stack now has left it; it stops earlier when a question opens,
// a roll waits to be thrown, or the game ends (ADR 039, 2.1–2.3).
func (g *Game) exploreResolve(holder PlayerID) (MoveResult, error) {
	if len(g.Stack) == 0 {
		return MoveResult{}, errors.New("resolve: the stack is empty; pass instead")
	}
	top := g.Stack[len(g.Stack)-1].ID
	var events []Event
	for range 1000 {
		ev, err := g.Apply(Intent{Player: holder, Kind: IntentPass})
		res, refused, err := refusal(err)
		if err != nil {
			return MoveResult{}, err
		}
		if refused {
			if len(events) > 0 {
				// A pass after the first changed the table: no refusal
				// may leave it half done.
				return MoveResult{}, fmt.Errorf("resolve: a later pass was refused by %s: %s", res.Rule, res.Reason)
			}
			return res, nil
		}
		events = append(events, ev...)
		w := g.Prompt()
		onStack := slices.ContainsFunc(g.Stack, func(it StackItem) bool { return it.ID == top })
		if !onStack || g.Over || w.Kind != PromptPriority {
			return MoveResult{Allowed: true, Events: events}, nil
		}
		holder = w.Player
	}
	return MoveResult{}, errors.New("resolve: the top item never left the stack")
}

// refusal reads Apply's error: a rule's refusal as a result, refused
// true; any other error as it is.
func refusal(err error) (MoveResult, bool, error) {
	var re *RuleError
	switch {
	case errors.As(err, &re):
		return MoveResult{Rule: re.Rule, Reason: re.Reason, Say: re.Msg()}, true, nil
	case err != nil:
		return MoveResult{}, false, err
	}
	return MoveResult{}, false, nil
}
