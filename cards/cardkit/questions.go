package cardkit

import (
	"slices"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// PickQuestions ask for cards one at a time: q once for each card. n is
// the count as printed; count(c) is the count now, e.g. n read through
// markers. There is a question for each card it may come to (up to 6);
// one past count(c) has no options, so it is never asked. left(c, a)
// lists the cards left to pick after the answers a (leftAfter).
func PickQuestions(n int, count func(c *engine.Ctx) int, q engine.Question, left func(c *engine.Ctx, a []int) []engine.ObjectID) []engine.Question {
	qs := make([]engine.Question, max(n, 6))
	for i := range qs {
		qs[i] = q
		qs[i].Options = func(c *engine.Ctx, a []int) []engine.Msg {
			if i >= count(c) {
				return nil
			}
			return c.G.Labels(left(c, a))
		}
	}
	return qs
}

// leftAfter is ids without the ones picked one at a time: each answer
// is an index into what is left after the answers before it. An answer
// that picked none (-1) ends the picks: nothing is left to pick.
func leftAfter(ids []engine.ObjectID, picks []int) []engine.ObjectID {
	left := slices.Clone(ids)
	for _, i := range picks {
		if i < 0 || i >= len(left) {
			return nil
		}
		left = slices.Delete(left, i, i+1)
	}
	return left
}

// Picked lists the cards of ids the answers picked one at a time, as
// leftAfter reads them, in the order picked.
func Picked(ids []engine.ObjectID, picks []int) []engine.ObjectID {
	left := slices.Clone(ids)
	var out []engine.ObjectID
	for _, i := range picks {
		if i < 0 || i >= len(left) {
			break
		}
		out = append(out, left[i])
		left = slices.Delete(left, i, i+1)
	}
	return out
}

// HandLeft is the controller's hand without the cards the answers a
// picked (leftAfter).
func HandLeft(c *engine.Ctx, a []int) []engine.ObjectID {
	return leftAfter(c.G.Players[c.Controller].Hand, a)
}

// KeepOrBottom are the options "keep it on top" and "put it on the
// bottom" for a deck's top card.
func KeepOrBottom(card engine.CardRef) []engine.Msg {
	return []engine.Msg{AskKeepOnTop.Msg(engine.CardArg("card", card)), AskPutOnBottom.Msg(engine.CardArg("card", card))}
}

// DieFaces are the options 1 to 6, as dice values (18.27).
func DieFaces(*engine.Ctx, []int) []engine.Msg {
	out := make([]engine.Msg, 6)
	for i := range out {
		out[i] = engine.DiceOption(i + 1)
	}
	return out
}

// yesNo are the options "yes" and "no".
func yesNo(*engine.Ctx, []int) []engine.Msg { return engine.Options(engine.AskYes, engine.AskNo) }

// May asks "yes or no" and runs the effects on yes: "you may …". It
// lists the printed numbers of the effects (Listing).
func May(question engine.Key, effects ...engine.Effect) engine.Effect {
	return MayArgs(question, nil, effects...)
}

// MayArgs is May whose question has values: args, when not nil. A
// question that names a printed number passes it as it reads now
// (NumArg, 32.13): "Loot {n}, then discard a loot card?".
func MayArgs(question engine.Key, args func(c *engine.Ctx, a []int) []engine.Arg, effects ...engine.Effect) engine.Effect {
	return Listing(engine.Ask(func(c *engine.Ctx, a []int) {
		if a[0] == 0 {
			c.Do(effects...)
		}
	}, engine.Question{Text: question, Options: yesNo, Args: args}), effects...)
}

// NumArg is a question's value {n}: the printed number n of kind k as
// it reads now (c.Num, ADR 046 item 14).
func NumArg(k engine.NumberKind, n int) func(c *engine.Ctx, a []int) []engine.Arg {
	return func(c *engine.Ctx, _ []int) []engine.Arg { return []engine.Arg{engine.N("n", c.Num(k, n))} }
}

// ChangeRollBy asks how much to change a roll by: "Add up to 2 to a
// roll" is ChangeRollBy(1, 2), "Subtract up to 2" ChangeRollBy(-1, -2).
// The printed number is the largest; a marked "up to 3" offers 1 to 3.
func ChangeRollBy(amounts ...int) engine.Effect {
	top, sign := 0, 1
	for _, n := range amounts {
		if n < 0 {
			sign = -1
		}
		top = max(top, sign*n)
	}
	options := func(c *engine.Ctx) []int {
		m := c.Num(engine.NumText, top)
		if m == top {
			return amounts
		}
		out := make([]int, m)
		for i := range out {
			out[i] = sign * (i + 1)
		}
		return out
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		opts := options(c)
		if a[0] < 0 || a[0] >= len(opts) {
			return
		}
		if it, ok := c.G.StackItemByID(c.Targets[0].StackID); ok {
			c.G.SetRoll(it.ID, it.Roll+opts[a[0]], c.Source)
		}
	}, engine.Question{Text: AskChangeRollBy, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		var out []engine.Msg
		for _, n := range options(c) {
			out = append(out, engine.NumberOption(n))
		}
		return out
	}}), engine.Number{Kind: engine.NumText, Value: top})
}

// PickAPlayer asks the controller for a living player.
func PickAPlayer(text engine.Key) engine.Question {
	return engine.Question{Text: text, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		return PlayerLabels(c.G, LivingPlayers(c.G, engine.NoPlayer))
	}}
}
