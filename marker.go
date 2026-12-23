package rulesengine

import "slices"

// NumberKind is a kind of number Magic Marker can change (R-ABIL-39,
// ADR 046). Records keep these values: a new kind is appended.
type NumberKind int

// The numbers the engine knows in effect text.
const (
	NumLoot   NumberKind = iota // "loot N"
	NumCents                    // "gain N¢"
	NumDamage                   // "deal N damage"
	NumRoll                     // a roll result in a roll table, or a roll a trigger waits for: "6: …"
	NumStat                     // a fixed stat change: "+1 ATK" (Number.Stat)
	NumText                     // any other printed number card code reads
)

// Number is one number in an object's effect text. Value has no sign:
// "-1 DC" is the number 1. Stat names the stat of a NumStat number.
type Number struct {
	Kind  NumberKind `json:"kind"`
	Value int        `json:"value"`
	Stat  Stat       `json:"stat,omitempty"`
}

// numberKeys name a number as the card says it: "loot 2".
var numberKeys = [...]Key{
	NumLoot:   NewKey("ask.number.loot"),
	NumCents:  NewKey("ask.number.cents"),
	NumDamage: NewKey("ask.number.damage"),
	NumRoll:   NewKey("ask.number.roll"),
	NumStat:   NewKey("ask.number.stat"),
	NumText:   NewKey("ask.number.text"),
}

// statNumberKeys name a NumStat number by its stat: "1 ATK", so two
// stats of one card with one value read apart. A stat with a printed
// amount and no key here takes ask.number.stat.
var statNumberKeys = func() map[Stat]Key {
	out := map[Stat]Key{}
	for s := range numStats {
		if printedStat(s) && statKeys[s] != "" {
			out[s] = NewKey("ask.number.stat." + statKeys[s])
		}
	}
	for s, k := range listedStatKeys {
		out[s] = NewKey("ask.number.stat." + k)
	}
	return out
}()

// listedStatKeys name the stats whose amount is no number but where a
// card lists it as one (ADR 046 item 13): Curse of Fatigue's "more
// than 1 item", Cursed Lil Haunt's "2 dice" (32.13).
var listedStatKeys = map[Stat]string{
	StatRechargeLimit:      "recharge_limit",
	StatTwoDiceLeftChooses: "dice",
}

// Label names the number as the card says it, as an option.
func (n Number) Label() Msg {
	k := numberKeys[NumRoll]
	if n.Kind >= 0 && int(n.Kind) < len(numberKeys) {
		k = numberKeys[n.Kind]
	}
	if sk, ok := statNumberKeys[n.Stat]; ok && n.Kind == NumStat {
		k = sk
	}
	return k.Msg(N("n", n.Value))
}

// Marker changes a number of an object's effect text till end of turn
// (Magic Marker).
type Marker struct {
	Object ObjectID   `json:"object"`
	Kind   NumberKind `json:"kind"`
	Stat   Stat       `json:"stat,omitempty"`
	From   int        `json:"from"`
	To     int        `json:"to"`
}

// NumbersOf lists the numbers in the effect text of an object's cards,
// once each, in the order they are printed: CardNumbers of every face.
func (g *Game) NumbersOf(id ObjectID) []Number {
	var out []Number
	for _, card := range g.facesOf(id) {
		d, ok := g.cards.find(card)
		if !ok {
			continue
		}
		for _, n := range cardNumbers(d) {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

// CardNumbers lists the numbers of a card's effect text, once each, with
// no game (ADR 046 item 6): those of its shared effect blocks, costs and
// triggers, its statics with a printed amount, EntersWithCounters, then
// CardDef.Numbers, the numbers its own code reads.
func CardNumbers(d CardDef) []Number { return cardNumbers(&d) }

func cardNumbers(d *CardDef) []Number {
	var out []Number
	add := func(n Number) {
		if n.Kind != NumStat {
			n.Stat = 0
		}
		if n.Value < 0 {
			n.Value = -n.Value
		}
		if n.Value > 0 && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	for _, ab := range d.Abilities {
		abilityNumbers(ab, add)
	}
	for _, ab := range d.Lingering {
		abilityNumbers(ab, add)
	}
	for _, s := range d.Statics {
		if n, ok := s.number(); ok {
			add(n)
		}
	}
	add(Number{Kind: NumText, Value: d.EntersWithCounters})
	for _, n := range d.Numbers {
		add(n)
	}
	return out
}

// abilityNumbers adds the numbers of one ability: its costs, its
// trigger, its effects and its modes' effects.
func abilityNumbers(ab Ability, add func(Number)) {
	for _, c := range ab.Costs {
		if nc, ok := c.(numberedCost); ok {
			add(nc.number())
		}
	}
	for _, n := range ab.Trigger.Numbers {
		add(n)
	}
	effectNumbers(ab.Effects, add)
	for _, m := range ab.Modes {
		effectNumbers(m.Effects, add)
	}
}

// numberedCost is a cost with a printed number: "Pay 3¢:".
type numberedCost interface {
	number() Number
}

// numberer is a shared effect block with printed numbers.
type numberer interface {
	numbers() []Number
}

// effectNumbers adds the numbers of shared effect blocks, also inside
// blocks that hold others. An unprinted effect adds none (EqualToRoll).
func effectNumbers(effects []Effect, add func(Number)) {
	scanTable := func(t RollTable) {
		for r, effects := range t {
			if printedResult(effects) && !insideRange(t, r) {
				add(Number{Kind: NumRoll, Value: r + 1})
			}
			effectNumbers(effects, add)
		}
	}
	for _, e := range effects {
		switch x := e.(type) {
		case unprintedEffect:
		case numberer:
			for _, n := range x.numbers() {
				add(n)
			}
		case askEffect:
			if x.unprinted {
				continue
			}
			for _, n := range x.nums {
				add(n)
			}
			if x.roll != nil {
				scanTable(*x.roll)
			}
		case numberedEffect:
			for _, n := range x.nums {
				add(n)
			}
			effectNumbers([]Effect{x.Effect}, add)
		case rollEffect:
			scanTable(x.table)
		case rollTimesEffect:
			scanTable(x.t)
		case destroySelfThen:
			effectNumbers(x.then, add)
		case eachPlayerEffect:
			effectNumbers(x.effects, add)
		}
	}
}

// insideRange reports whether result index i of t is inside a range,
// not one of its ends: the 2 of "1-3" is not printed (markedTable).
func insideRange(t RollTable, i int) bool {
	same := func(j int) bool { return j >= 0 && j < 6 && len(t[j]) > 0 && len(t[i]) > 0 && &t[j][0] == &t[i][0] }
	return same(i-1) && same(i+1)
}

// printedResult reports whether a roll table's result is printed: it
// has effects and not only unprinted ones ("equal to the roll").
func printedResult(effects []Effect) bool {
	for _, e := range effects {
		if !unprinted(e) {
			return true
		}
	}
	return false
}

// Numbered lists ns as printed numbers of e, for CardNumbers: a block
// whose code reads its numbers with c.Num, as cardkit's helpers do. An
// Ask stays an Ask, so the engine still finds it; any other effect is
// wrapped, so use it on an Ask or an EffectFunc only.
func Numbered(e Effect, ns ...Number) Effect {
	if a, ok := e.(askEffect); ok {
		a.nums = append(slices.Clip(a.nums), ns...)
		return a
	}
	return numberedEffect{Effect: e, nums: ns}
}

// numberedEffect is an effect with the numbers Numbered gave it.
type numberedEffect struct {
	Effect
	nums []Number
}

// unprintedEffect is an effect whose numbers the card does not print
// (EqualToRoll).
type unprintedEffect struct{ Effect }

// apply runs the effect with no markers on its blocks: they print no
// number, so a marked number of the same kind and value is not theirs
// (XL Floor's "expand by 1" and its extra attack, 32.13).
func (e unprintedEffect) apply(c *Ctx) {
	was := c.unprinted
	c.unprinted = true
	e.Effect.apply(c)
	c.unprinted = was
}

// unprinted reports whether e is an effect EqualToRoll made.
func unprinted(e Effect) bool {
	if a, ok := e.(askEffect); ok {
		return a.unprinted
	}
	_, ok := e.(unprintedEffect)
	return ok
}

// EqualToRoll is a roll table whose results are not printed: "deal
// damage equal to the roll". each(r) are the effects of a roll of r;
// CardNumbers lists neither the results nor the numbers in them, and
// their blocks read no markers (ADR 046 item 15). An Ask in it stays an
// Ask.
func EqualToRoll(each func(r int) []Effect) RollTable {
	var t RollTable
	for r := 1; r <= 6; r++ {
		for _, e := range each(r) {
			if a, ok := e.(askEffect); ok {
				a.unprinted = true
				t[r-1] = append(t[r-1], a)
				continue
			}
			t[r-1] = append(t[r-1], unprintedEffect{e})
		}
	}
	return t
}

// Num is the printed number n of the ability's object as markers change
// it now (ADR 046 item 5): card code reads every printed number with it,
// and lists Number{Kind: k, Value: n} in CardDef.Numbers. A negative n
// keeps its sign: Num(NumText, -2) is -2, or -3 once the 2 reads 3.
func (c *Ctx) Num(k NumberKind, n int) int { return c.G.Num(c.Source, k, n) }

// num is Num for the engine's own blocks: inside an Unprinted or
// EqualToRoll effect a block prints no number, so it reads n as it is
// (32.13). Card code's Num reads markers there too: a number it reads
// is printed (Pageant Boy's 4 in "4 times the result").
func (c *Ctx) num(k NumberKind, n int) int {
	if c.unprinted {
		return n
	}
	return c.Num(k, n)
}

// numberNow is num for a number with a stat: a block's boost.
func (c *Ctx) numberNow(n Number) int {
	if c.unprinted {
		return n.Value
	}
	return c.G.NumberNow(c.Source, n)
}

// Num is Ctx.Num for code with no Ctx: the printed number n of src.
func (g *Game) Num(src ObjectID, k NumberKind, n int) int {
	return g.NumberNow(src, Number{Kind: k, Value: n})
}

// NumberNow is the number n of src as markers change it now; a negative
// Value keeps its sign. A NumStat number names its stat.
func (g *Game) NumberNow(src ObjectID, n Number) int {
	if n.Value < 0 {
		n.Value = -n.Value
		return -g.number(src, n)
	}
	return g.number(src, n)
}

// MarkDeltas lists the changes Magic Marker may make to the number n of
// an object, +1 then -1: by 1 from its value now, to a result from 1 to
// 6 ("by 1 … The number can't go below 1 or above 6": card text). A 10
// has none (19.285); whether it may become 9 is Q-83.
func (g *Game) MarkDeltas(id ObjectID, n Number) []int {
	now := g.number(id, n)
	var out []int
	for _, d := range [...]int{1, -1} {
		if to := now + d; to >= 1 && to <= 6 {
			out = append(out, d)
		}
	}
	return out
}

// MarkableNumbers lists the numbers of NumbersOf that Magic Marker may
// change (MarkDeltas).
func (g *Game) MarkableNumbers(id ObjectID) []Number {
	var out []Number
	for _, n := range g.NumbersOf(id) {
		if len(g.MarkDeltas(id, n)) > 0 {
			out = append(out, n)
		}
	}
	return out
}

// MarkNumber changes a number of an object's effect text by delta till
// end of turn. A change MarkDeltas does not list changes nothing.
func (g *Game) MarkNumber(id ObjectID, n Number, delta int) {
	if !slices.Contains(g.MarkDeltas(id, n), delta) {
		return
	}
	to := g.number(id, n) + delta
	for i, m := range g.Markers {
		if m.Object == id && m.Kind == n.Kind && m.Stat == n.Stat && m.From == n.Value {
			g.Markers[i].To = to
			return
		}
	}
	g.Markers = append(g.Markers, Marker{Object: id, Kind: n.Kind, Stat: n.Stat, From: n.Value, To: to})
}

// number is n as changed by markers on src. Value is the printed
// number, with no sign.
func (g *Game) number(src ObjectID, n Number) int {
	if n.Kind != NumStat {
		n.Stat = 0
	}
	for _, m := range g.Markers {
		if m.Object == src && m.Kind == n.Kind && m.Stat == n.Stat && m.From == n.Value {
			return m.To
		}
	}
	return n.Value
}

// markedTable applies roll markers on src to a roll table: the printed
// result From now reads To. A range ("3-4") grows or shrinks at that
// end; a single result moves.
func (g *Game) markedTable(src ObjectID, t RollTable) RollTable {
	for _, m := range g.Markers {
		if m.Object != src || m.Kind != NumRoll || m.From == m.To {
			continue
		}
		from, to := m.From-1, m.To-1
		entry := t[from]
		if len(entry) == 0 {
			continue
		}
		same := func(i int) bool { return i >= 0 && i < 6 && len(t[i]) > 0 && &t[i][0] == &entry[0] }
		if insideRange(t, from) {
			continue // a number inside a range is not printed
		}
		out := t // a copy: RollTable is an array
		lo, hi := min(from, to), max(from, to)
		grow := (to > from && same(from-1)) || (to < from && same(from+1))
		shrink := (to < from && same(from-1)) || (to > from && same(from+1))
		switch {
		case grow:
			for i := lo; i <= hi; i++ {
				out[i] = entry
			}
		case shrink:
			out[from] = nil
		default:
			out[from], out[to] = nil, entry
		}
		t = out
	}
	return t
}
