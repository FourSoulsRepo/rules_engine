package rulesengine

import (
	"fmt"
	"slices"
)

// Question is one question an Ask effect puts to the ability's
// controller while it resolves. Options gets the answers so far and
// returns the option labels; no options skips the question (answer -1).
type Question struct {
	// Text is the question's key; its words are in en.json (ADR 021).
	Text Key
	// Args, if set, are the question's values.
	Args    func(c *Ctx, answers []int) []Arg
	Options func(c *Ctx, answers []int) []Msg
	// Player, if set, is who answers; by default the controller.
	Player func(c *Ctx, answers []int) PlayerID
	// Random: nobody answers; the game picks an option at random
	// ("choose a player at random").
	Random bool
	// Subject, if set, is the card the question is about, e.g. the deck
	// top a player looks at; the chooser sees it while deciding (19.11).
	Subject func(c *Ctx, answers []int) ObjectID
	// Order, if set, makes this an order question (19.16): the chooser
	// puts these cards in order, top first, in one answer. Its answer
	// is 0; do reads the order from c.Order. No cards skips it (-1).
	Order func(c *Ctx, answers []int) []ObjectID
	// Looks, if set, are the deck cards the options are, one per option:
	// a look at a deck's top cards, as The Moon's (20.18). Everyone then
	// sees which deck is looked at and how many cards; an order
	// question's cards count without it.
	Looks func(c *Ctx, answers []int) []ObjectID
	// Peek: Subject is a deck's top card the chooser looks at, as
	// Cain's Eye's (19.147). Everyone then sees the look at that deck,
	// as with Looks; the options stay the question's own.
	Peek bool
}

type askEffect struct {
	questions []Question
	do        func(c *Ctx, answers []int)
	// roll is the table of a roll that do makes (AskWithRoll).
	roll *RollTable
	// nested: made while another effect ran, not as the ability's own
	// effect; Asking.Effect cannot find it, so a save replays (19.177).
	nested bool
	// nums are the printed numbers its code reads (Numbered).
	nums []Number
	// unprinted: its numbers are not printed (EqualToRoll).
	unprinted bool
}

// Ask asks the controller questions in order while the ability resolves,
// then calls do with the answers: Ask(do, q1, q2). Targets and "choose
// one-" are not questions: they are picked on activation (R-ABIL-04).
// What do queues happens before the ability's later effects.
func Ask(do func(c *Ctx, answers []int), questions ...Question) Effect {
	return askEffect{questions: questions, do: do}
}

// AskWithRoll is Ask whose do makes a roll with c.Do(Roll(table)): the
// roll's result runs table ("choose another player; they roll and gain
// ¢ equal to the result").
func AskWithRoll(do func(c *Ctx, answers []int), table RollTable, questions ...Question) Effect {
	return askEffect{questions: questions, do: do, roll: &table}
}

// Asking is an Ask effect waiting for answers. It is plain data, so a
// saved game can continue; the effect itself is found again by ref.
type Asking struct {
	Ability    AbilityRef `json:"ability"`
	Mode       int        `json:"mode,omitempty"`
	RollResult int        `json:"roll_result,omitempty"`
	Effect     int        `json:"effect"` // index in the effect list
	// Key finds the effect while the game runs, also when it is nested
	// in another effect; Effect is the fallback after a Load. A nested
	// one is never loaded this way: its save replays (19.177).
	Key        int      `json:"key"`
	Controller PlayerID `json:"controller"`
	Source     ObjectID `json:"source"`
	Targets    []Chosen `json:"targets,omitempty"`
	Answers    []int    `json:"answers,omitempty"`
	// Order is the answer of an order question, top first.
	Order []ObjectID `json:"order,omitempty"`
	// EventPlayer and EventAmount come from the trigger, if any.
	EventPlayer PlayerID `json:"event_player,omitempty"`
	EventAmount int      `json:"event_amount,omitempty"`
	EventStack  int      `json:"event_stack,omitempty"`
	EventObject ObjectID `json:"event_object,omitempty"`
	// EventSource is what caused the event, e.g. the monster that dealt damage.
	EventSource ObjectID `json:"event_source,omitempty"`
	// EventBy is the player who dealt the damage, plus 1 (Event.By).
	EventBy int `json:"event_by,omitempty"`
	// Noted come from the stack item (Ability.Note, Q-67).
	Noted []int `json:"noted,omitempty"`
	// Pushing is the trigger waiting to go on the stack with these
	// answers as its targets (Ability.ChooseOnStack, Q-75).
	Pushing *StackItem `json:"pushing,omitempty"`
}

func (e askEffect) apply(c *Ctx) {
	a := &Asking{
		Ability: c.ref, Mode: c.mode, RollResult: c.roll, Effect: c.effect,
		Controller: c.Controller, Source: c.Source, Targets: c.Targets, Noted: c.Noted,
		EventPlayer: c.EventPlayer, EventAmount: c.EventAmount, EventStack: c.EventStack, EventObject: c.EventObject, EventSource: c.EventSource, EventBy: c.EventBy,
	}
	c.G.AskSeq++
	a.Key = c.G.AskSeq
	e.nested = !c.direct
	if c.G.asks == nil {
		c.G.asks = map[int]askEffect{}
	}
	c.G.asks[a.Key] = e
	c.G.enqueue(Action{Kind: ActAsk, Player: c.Controller, Ask: a})
}

// Do runs more effects in the same context, e.g. from an Ask's do.
func (c *Ctx) Do(effects ...Effect) {
	for _, e := range effects {
		e.apply(c)
	}
}

func (a *Asking) ctx(g *Game) *Ctx {
	return &Ctx{
		G: g, Controller: a.Controller, Source: a.Source, Targets: a.Targets, Noted: a.Noted,
		EventPlayer: a.EventPlayer, EventAmount: a.EventAmount, EventStack: a.EventStack, EventObject: a.EventObject, EventSource: a.EventSource, EventBy: a.EventBy,
		Order: a.Order,
		ref:   a.Ability, mode: a.Mode, roll: a.RollResult, effect: a.Effect,
	}
}

func (g *Game) askEffectOf(a *Asking) askEffect {
	if e, ok := g.asks[a.Key]; ok {
		return e
	}
	effects := g.effectsOf(a.Source, a.Ability, a.Mode, a.RollResult)
	e, ok := effects[a.Effect].(askEffect)
	if !ok {
		panic("rulesengine: asking a non-ask effect of " + string(a.Ability.Card))
	}
	return e
}

// continueAsk asks the next question, or finishes the effect.
func (g *Game) continueAsk(a *Asking) {
	e := g.askEffectOf(a)
	c := a.ctx(g)
	c.unprinted = e.unprinted // its blocks read no markers (32.13)
	for len(a.Answers) < len(e.questions) {
		q := e.questions[len(a.Answers)]
		if q.Order != nil {
			if g.askOrder(a, q, c) {
				return
			}
			continue
		}
		opts := q.Options(c, a.Answers)
		if len(opts) == 0 {
			a.Answers = append(a.Answers, -1)
			continue
		}
		if q.Random {
			i := g.randomPick(opts)
			g.emit(Event{Kind: EvRandomPick, Player: a.Controller, Amount: i, Label: opts[i]})
			a.Answers = append(a.Answers, i)
			continue
		}
		who := a.Controller
		if q.Player != nil {
			who = q.Player(c, a.Answers)
		}
		ch := Choice{Purpose: ChooseAnswer, Player: who, Rule: "R-ABIL-05", Ask: a, Question: q.msg(c, a.Answers)}
		if q.Subject != nil {
			ch.Subject = q.Subject(c, a.Answers)
		}
		if q.Looks != nil {
			ch.Look = g.deckLook(q.Looks(c, a.Answers))
		}
		if q.Peek && q.Subject != nil {
			ch.Look = g.deckLook([]ObjectID{ch.Subject})
		}
		g.ask(ch, opts)
		return
	}
	if a.Pushing != nil {
		// The answers are the trigger's targets; now it goes on the
		// stack (Q-75).
		it := *a.Pushing
		delete(g.asks, a.Key)
		it.Targets = g.ability(it.Ability).ChooseOnStack(c, a.Answers)
		g.push(it)
		return
	}
	// What the effect queues goes before the rest of the queue.
	rest := g.Queue
	g.Queue = nil
	delete(g.asks, a.Key)
	e.do(c, a.Answers)
	g.Queue = append(g.Queue, rest...)
}

// randomPick picks one of opts at random: "chosen at random", which
// every player at a table sees. Every random pick of the engine comes
// here (24.30): a question's (Question.Random) and a random attack's
// target. A situation may name the next picks by their plain labels
// (setup.random); a game never does, so it draws from the RNG as ever.
// A named pick that is no option is kept as pickErr and the pick falls
// back to the RNG; the situation runner reports it.
func (g *Game) randomPick(opts []Msg) int {
	if len(g.forcedPicks) == 0 {
		return g.RNG.Intn(len(opts))
	}
	want := g.forcedPicks[0]
	g.forcedPicks = g.forcedPicks[1:]
	g.pickCount++
	labels := make([]string, len(opts))
	for i, o := range opts {
		labels[i] = g.Plain(o)
	}
	if i := slices.Index(labels, want); i >= 0 {
		return i
	}
	if g.pickErr == nil {
		g.pickErr = fmt.Errorf("situation: random: pick %d %q is not an option of %q", g.pickCount, want, labels)
	}
	return g.RNG.Intn(len(opts))
}

// askOrder opens the order prompt of q and reports true, or answers it
// at once when there is nothing to order: no cards (-1) or one (0).
func (g *Game) askOrder(a *Asking, q Question, c *Ctx) bool {
	cards := q.Order(c, a.Answers)
	switch len(cards) {
	case 0:
		a.Answers = append(a.Answers, -1)
		return false
	case 1:
		a.Order = cards
		a.Answers = append(a.Answers, 0)
		return false
	}
	who := a.Controller
	if q.Player != nil {
		who = q.Player(c, a.Answers)
	}
	text := q.msg(c, a.Answers)
	look := g.deckLook(cards)
	g.Choice = &Choice{Purpose: ChooseOrder, Player: who, Rule: "R-ABIL-05", Ask: a, Question: text, Objects: cards, Look: look}
	g.Waiting = Prompt{Kind: PromptOrder, Player: who, Count: len(cards), Purpose: ChooseOrder, Text: text, Look: look}
	return true
}

// deckLook is the look at cards that are one deck's top cards, or nil
// (20.18). Cards set aside elsewhere in a deck, as Boss Rush!'s revealed
// bosses at its bottom (19.260), are no look at that deck.
func (g *Game) deckLook(ids []ObjectID) *DeckLook {
	if len(ids) == 0 {
		return nil
	}
	d := g.Object(ids[0]).Zone
	for _, id := range ids {
		if z := g.Object(id).Zone; z.Kind != ZoneDeck || z.Deck != d.Deck {
			return nil
		}
	}
	for _, id := range g.DeckTop(d.Deck, len(ids)) {
		if !slices.Contains(ids, id) {
			return nil
		}
	}
	return &DeckLook{Deck: d.Deck, Count: len(ids)}
}

// answerOrder carries out the order the chooser sent, top first.
func (g *Game) answerOrder(order []ObjectID) {
	c := *g.Choice
	g.Choice, g.Waiting = nil, Prompt{}
	c.Ask.Order = append([]ObjectID(nil), order...)
	c.Ask.Answers = append(c.Ask.Answers, 0)
	g.continueAsk(c.Ask)
}

func (g *Game) answerAsk(c Choice, i int) {
	c.Ask.Answers = append(c.Ask.Answers, i)
	g.continueAsk(c.Ask)
}

// msg is the question with its values.
func (q Question) msg(c *Ctx, answers []int) Msg {
	if q.Args == nil {
		return q.Text.Msg()
	}
	return q.Text.Msg(q.Args(c, answers)...)
}

// DeckQuestion asks for a deck ("a deck"); the options are the decks in
// play. Read the answer with c.Deck.
func DeckQuestion(text Key) Question {
	return Question{Text: text, Options: func(c *Ctx, _ []int) []Msg {
		var out []Msg
		for _, d := range c.G.DecksInPlay() {
			out = append(out, DeckOption(d))
		}
		return out
	}}
}

// Deck is the deck an answer to DeckQuestion picked.
func (c *Ctx) Deck(answer int) DeckKind { return c.G.DecksInPlay()[answer] }

// HandQuestion asks the controller for a card in their hand. Read the
// answer with c.HandCard.
func HandQuestion(text Key) Question {
	return Question{Text: text, Options: func(c *Ctx, _ []int) []Msg {
		return c.G.Labels(c.G.Players[c.Controller].Hand)
	}}
}

// HandCard is the card an answer to HandQuestion picked.
func (c *Ctx) HandCard(answer int) ObjectID { return c.G.Players[c.Controller].Hand[answer] }

// OrderQuestions ask a player to put objects in order, one pick at a
// time: "which first?", then "which next?". Every question also offers
// rest ("the rest in slot order"), which keeps the others as they are;
// it is the quick answer. A question with fewer than 2 objects left is
// skipped. items must return the same objects for every question; skip
// is how many answers come before these questions.
func OrderQuestions(text, rest Key, skip, maxN int, who func(c *Ctx) PlayerID, items func(c *Ctx, a []int) []ObjectID) []Question {
	qs := make([]Question, 0, maxN)
	for range maxN {
		qs = append(qs, Question{
			Text: text,
			Player: func(c *Ctx, _ []int) PlayerID {
				if who == nil {
					return c.Controller
				}
				return who(c)
			},
			Options: func(c *Ctx, a []int) []Msg {
				all := items(c, a[:skip])
				left, done := orderLeft(all, a[skip:])
				if done || len(left) < 2 {
					return nil
				}
				labels := c.G.Labels(left)
				return append(labels, rest.Msg())
			},
		})
	}
	return qs
}

// Ordered turns the answers of OrderQuestions into the full order: the
// picked objects first, then the rest as they were.
func Ordered(all []ObjectID, answers []int) []ObjectID {
	left := append([]ObjectID(nil), all...)
	var out []ObjectID
	for _, i := range answers {
		if i < 0 || i >= len(left) {
			break
		}
		out = append(out, left[i])
		left = append(left[:i:i], left[i+1:]...)
	}
	return append(out, left...)
}

// orderLeft is what is still to be ordered after the answers so far, and
// whether the player chose to keep the rest as it is.
func orderLeft(all []ObjectID, answers []int) ([]ObjectID, bool) {
	left := append([]ObjectID(nil), all...)
	for _, i := range answers {
		if i < 0 || i >= len(left) {
			return left, true
		}
		left = append(left[:i:i], left[i+1:]...)
	}
	return left, false
}

// askOnPush asks e's questions for the trigger it before it goes on the
// stack (Ability.ChooseOnStack, Q-75).
func (g *Game) askOnPush(e askEffect, it StackItem) {
	it.Chose = true
	a := &Asking{
		Ability: it.Ability, Controller: it.Controller, Source: it.Source,
		EventPlayer: it.EventPlayer, EventAmount: it.EventAmount, EventStack: it.EventStack, EventObject: it.EventObject, EventSource: it.EventSource, EventBy: it.EventBy,
		Pushing: &it,
	}
	g.AskSeq++
	a.Key = g.AskSeq
	if g.asks == nil {
		g.asks = map[int]askEffect{}
	}
	g.asks[a.Key] = e
	g.enqueue(Action{Kind: ActAsk, Player: it.Controller, Ask: a})
}
