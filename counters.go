package rulesengine

import "sync"

// "Counter" in a card text means a counter of any kind: general, gold,
// level and the rest. A named kind ("a gold counter", "levels") means
// only that kind (R-MECH-12, S-DCR #74, 19.270). Putting "a counter" on
// a card puts a general one; counting and removing "counters" take
// every kind.

// LevelCounter names level counters: level up puts one, level down
// removes one (R-MECH-41).
const LevelCounter = "level"

var (
	marksMu sync.Mutex
	marks   = map[string]bool{}
)

// Mark registers name as a mark and returns it. A mark is a number a
// card keeps among an object's counters for its own bookkeeping, as
// "the first time" of a bonus soul or the items Lemegeton still owes;
// the card text names no such counter, so it is no counter of the game:
// "any counter" leaves it out.
func Mark(name string) string {
	marksMu.Lock()
	defer marksMu.Unlock()
	marks[name] = true
	return name
}

// IsMark reports whether name is a mark, not a kind of counter.
func IsMark(name string) bool {
	marksMu.Lock()
	defer marksMu.Unlock()
	return marks[name]
}

// AnyCounters is how many counters of every kind the object has: "the
// number of counters on this" (R-MECH-12). Marks are no counters.
func (o *Object) AnyCounters() int {
	n := 0
	for _, c := range o.Counters() {
		if !IsMark(c.Name) {
			n += c.Count
		}
	}
	return n
}

// CounterKinds lists the object's counters by kind, marks left out:
// general counters first, then the others in the order they came.
func (o *Object) CounterKinds() []Counter {
	var out []Counter
	if n := o.CountersOf(""); n > 0 {
		out = append(out, Counter{Count: n})
	}
	for _, c := range o.Counters() {
		if c.Name != "" && c.Count > 0 && !IsMark(c.Name) {
			out = append(out, c)
		}
	}
	return out
}

// counterLeft is what is left of avail after picks, one counter each.
func counterLeft(avail []Counter, picks []string) []Counter {
	left := make([]Counter, 0, len(avail))
	for _, c := range avail {
		for _, p := range picks {
			if p == c.Name {
				c.Count--
			}
		}
		if c.Count > 0 {
			left = append(left, c)
		}
	}
	return left
}

// counterOptions lists the kinds the next of n counters to remove may
// be, after picks; nil when the choice no longer matters: nothing is
// left to remove, one kind is left, or every counter left goes.
func counterOptions(avail []Counter, n int, picks []string) []string {
	need := n - len(picks)
	left := counterLeft(avail, picks)
	total := 0
	for _, c := range left {
		total += c.Count
	}
	if need <= 0 || len(left) < 2 || total <= need {
		return nil
	}
	out := make([]string, len(left))
	for i, c := range left {
		out[i] = c.Name
	}
	return out
}

// counterTake is the n counters to remove from avail: the picks, then
// the rest that is forced, in avail's order. It takes fewer if avail
// has fewer.
func counterTake(avail []Counter, n int, picks []string) []Counter {
	var take []Counter
	add := func(name string, k int) {
		for i := range take {
			if take[i].Name == name {
				take[i].Count += k
				return
			}
		}
		take = append(take, Counter{Name: name, Count: k})
	}
	for _, p := range picks {
		add(p, 1)
	}
	need := n - len(picks)
	for _, c := range counterLeft(avail, picks) {
		if need <= 0 {
			break
		}
		k := min(c.Count, need)
		add(c.Name, k)
		need -= k
	}
	return take
}

// counterPicks turns the answers of the pick questions into kinds.
func counterPicks(avail []Counter, n int, answers []int) []string {
	var picks []string
	for _, a := range answers {
		opts := counterOptions(avail, n, picks)
		if a < 0 || a >= len(opts) {
			continue
		}
		picks = append(picks, opts[a])
	}
	return picks
}

// counterLabels are the options of a pick question, one per kind.
func counterLabels(kinds []string) []Msg {
	out := make([]Msg, len(kinds))
	for i, k := range kinds {
		if k == "" {
			out[i] = AskCounterRemove.Msg()
		} else {
			// A kind's name is a code ("gold"), not a key.
			out[i] = AskCounterRemoveNamed.Msg(Str("name", k))
		}
	}
	return out
}

// removeCounterKinds removes the counters take lists from an object in
// play, one counters event per kind.
func (g *Game) removeCounterKinds(id ObjectID, p PlayerID, take []Counter) {
	o := g.Object(id)
	for _, c := range take {
		before := o.CountersOf(c.Name)
		o.addCounters(c.Name, -c.Count)
		if d := o.CountersOf(c.Name) - before; d != 0 {
			g.emit(Event{Kind: EvCounters, Player: p, Object: id, Card: o.Card, Amount: d, Text: c.Name})
		}
	}
}

// RemoveAnyCounters removes n counters of any kind from an object in
// play with no question: general ones first, then the others in their
// order. Only for a place that can't ask, as a damage prevention (The
// Dead Cat); an ability asks (RemoveCountersFromThis).
func (g *Game) RemoveAnyCounters(id ObjectID, n int) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || n <= 0 {
		return
	}
	g.removeCounterKinds(id, o.Controller, counterTake(o.CounterKinds(), n, nil))
}

// RemoveAllCounters removes every counter of every kind from an object
// in play: "remove all counters from this". Marks stay.
func (g *Game) RemoveAllCounters(id ObjectID) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay {
		return
	}
	g.removeCounterKinds(id, o.Controller, o.CounterKinds())
}

// RemoveCountersFromThis removes n counters of any kind from the
// ability's object ("remove 6 counters from this"). With several kinds
// the controller picks the kind of each, one at a time, while the
// choice matters (19.270); fewer go if it has fewer.
func RemoveCountersFromThis(n int) Effect {
	avail := func(c *Ctx) []Counter { return c.G.Object(c.Source).CounterKinds() }
	// A question for each counter the number may come to (Magic Marker:
	// up to 6); one past the count has no options and is never asked.
	qs := make([]Question, max(n, 6))
	for i := range qs {
		qs[i] = Question{
			Text: askRemoveWhichCounter, Subject: func(c *Ctx, _ []int) ObjectID { return c.Source },
			Options: func(c *Ctx, a []int) []Msg {
				if c.G.Object(c.Source).Zone.Kind != ZoneInPlay {
					return nil
				}
				m := c.num(NumText, n)
				return counterLabels(counterOptions(avail(c), m, counterPicks(avail(c), m, a)))
			},
		}
	}
	return Numbered(Ask(func(c *Ctx, a []int) {
		if c.G.Object(c.Source).Zone.Kind != ZoneInPlay {
			return
		}
		av, m := avail(c), c.num(NumText, n)
		c.G.removeCounterKinds(c.Source, c.Controller, counterTake(av, m, counterPicks(av, m, a)))
	}, qs...), Number{Kind: NumText, Value: n})
}

// nextCounterPick asks which kind each counter a "remove N counters"
// cost takes is, one at a time while the choice matters (R-MECH-12,
// 19.270); then the activation pays and goes on the stack.
func (g *Game) nextCounterPick() {
	a := g.Activating
	if n := g.counterCost(*a); n > 0 {
		if kinds := counterOptions(g.Object(a.Source).CounterKinds(), n, a.Counters); len(kinds) > 0 {
			labels := append(counterLabels(kinds), AskCancel.Msg())
			g.ask(Choice{Purpose: ChooseCounters, Player: a.Player, Rule: "R-MECH-12", Subject: a.Source, Question: askRemoveWhichCounter.Msg()}, labels)
			return
		}
	}
	g.finishActivation()
}

// chooseCounter records the kind of the next counter the cost takes,
// or cancels before anything is paid.
func (g *Game) chooseCounter(i int) {
	a := g.Activating
	kinds := counterOptions(g.Object(a.Source).CounterKinds(), g.counterCost(*a), a.Counters)
	if i >= len(kinds) {
		g.cancelActivation()
		return
	}
	a.Counters = append(a.Counters, kinds[i])
	g.nextCounterPick()
}

// counterCost is how many counters the activation's costs remove; 0
// for a copy or a loot card, which pay nothing here.
func (g *Game) counterCost(a Activation) int {
	if a.Copy || a.Loot {
		return 0
	}
	n := 0
	for _, c := range g.ability(a.Ability).Costs {
		if rc, ok := c.(removeCountersCost); ok {
			n += rc.amount(g, a.Source)
		}
	}
	return n
}
