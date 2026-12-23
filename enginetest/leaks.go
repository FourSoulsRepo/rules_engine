package enginetest

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// LeakWatch checks, step by step, that nothing a viewer receives names
// a card the rules hide from them (A-07, A-16): the whole view
// (ViewFor) and the step's events after FilterEvents. Make it before
// the first step; call Check after every step.
//
//	lw := enginetest.NewLeakWatch(g)
//	ev, _ := g.Apply(in)
//	if err := lw.Check(g, ev); err != nil { t.Fatal(err) }
//
// What each viewer may see, and the rule for it:
//
//   - a seated player: their own hand (R-ZONE-08); every hand in a
//     co-op challenge (R-COOP-07, Q-42); a hand Guppy's Eye reveals
//     ("each other player plays with their hand revealed"). A
//     teammate's hand stays hidden (R-WIN-09: teammates share no
//     loot). The cards of their own open question: its objects,
//     subject, the cards they order and the deck top they look at
//     (Choice.Subject 19.11, Ordering 19.16, Look 20.18), and the
//     question's own words and options: the card that asks says what
//     they look at, search or reveal (R-ABIL-05; Joker, Red Key, The
//     Rainmaker). The top treasure while There's Options lets them
//     look ("at any time on your turn").
//   - a spectator: no hand (SP-01), only a revealed one; no look.
//   - the judge: every hand (SP-02) and whatever a player sees now;
//     never the rest of a deck.
//   - nobody: the other deck cards (R-ZONE-04) and face-down presents
//     (R-KRAMPUS-05, R-ZONE-16).
//   - anyone: a card they were shown stays known while it is the same
//     object, e.g. a revealed card put back into its deck (R-ATK-08,
//     R-SETUP-05, Boss Rush!), and a card they saw stays a name they
//     know, e.g. a played Soul Heart shuffled back as a boost's source.
//     A card every seat looks at in one step is revealed: a spectator
//     knows it too (Black Candle, Boss Rush!: "reveal").
//
// A leak is any of these in what the viewer receives:
//
//   - a hidden deck card's object ID: setup makes deck objects in card
//     order, so the ID names the card (EV-22). A hand card's or a
//     present's ID is new (it moved there), so it names no card;
//   - a struct that pairs a hidden object's ID with a card, e.g. a
//     CardView or an event's Object and Card;
//   - a card ref, a message's card arg too, whose every copy is hidden
//     from the viewer and that they never saw; for events, also hidden
//     as the step began: a card public then may be named. A ref next to
//     a visible object's ID is that object's card;
//   - in an event filtered for the viewer: any object ID or card left.
//
// Events keep a private event whole for its audience (Player, SeenBy,
// the judge), as FilterEvents does: what a player looked at during the
// step. Public events that show a card going out of sight, or out of a
// deck, are shown whole: card_revealed (a reveal is for everyone),
// moved_to_deck (a public card put into a deck in sight) and a loot
// "from the discard" (R-ZONE-02, R-ZONE-07).
type LeakWatch struct {
	seen []viewerMemory
	// before is the table as the step began: the one the last Check
	// built.
	before *leakTable
	types  leakTypes
}

// viewerMemory is what one viewer was shown so far.
type viewerMemory struct {
	// objects are the objects whose card they were shown, and refs the
	// cards they saw.
	objects map[engine.ObjectID]bool
	refs    map[engine.CardRef]bool
}

// NewLeakWatch starts watching g before its next step.
func NewLeakWatch(g *engine.Game) *LeakWatch {
	t := newLeakTable(g)
	w := &LeakWatch{before: t, types: leakTypes{}}
	base := g.ViewBase()
	for i, v := range t.viewers {
		m := viewerMemory{objects: map[engine.ObjectID]bool{}, refs: map[engine.CardRef]bool{}}
		sc := &leakScan{types: w.types, t: t, vi: i, m: &m, learnOnly: true}
		sc.walk(reflect.ValueOf(g.ViewFor(base, v)))
		w.seen = append(w.seen, m)
	}
	return w
}

// Check checks the view of every viewer and the step's events after g
// took one step, then watches the next step.
func (w *LeakWatch) Check(g *engine.Game, events []engine.Event) error {
	t := newLeakTable(g)
	before := w.before
	w.before = t
	if len(t.viewers) != len(w.seen) {
		return fmt.Errorf("leak watch: %d viewers, watched %d", len(t.viewers), len(w.seen))
	}
	base := g.ViewBase()
	shownAll := shownToAll(g, events)
	for i, v := range t.viewers {
		m := &w.seen[i]
		for id := range shownAll {
			m.objects[id] = true
		}
		if err := m.check(w.types, g, t, before, i, base, events); err != nil {
			return fmt.Errorf("viewer %s: %w", viewerName(v), err)
		}
	}
	return nil
}

func (m *viewerMemory) check(types leakTypes, g *engine.Game, t, before *leakTable, vi int, base engine.ViewBase, events []engine.Event) error {
	v := t.viewers[vi]
	for j, e := range engine.FilterEvents(events, v) {
		sc := &leakScan{types: types, t: t, before: before, vi: vi, m: m}
		switch {
		case e.Private && events[j].Card != "" && e.Card == "":
			sc.strict = true // filtered for v (EV-22): nothing may point at the card
		case e.Private, e.Kind == engine.EvCardRevealed, e.Kind == engine.EvMovedToDeck,
			e.Kind == engine.EvLooted && e.Text == engine.TextFromDiscard:
			sc.learnOnly = true // shown whole (see LeakWatch)
		}
		sc.push("event "+string(e.Kind), j)
		sc.walk(reflect.ValueOf(e))
		if sc.err != nil {
			return sc.err
		}
	}
	view := g.ViewFor(base, v)
	sc := &leakScan{types: types, t: t, vi: vi, m: m}
	sc.push("view", -1)
	if v.Kind == engine.ViewJudge || (v.Kind == engine.ViewPlayer && slices.Contains(view.Waiting.Who(), v.Player)) {
		// The chooser's own question (see LeakWatch); the judge sees it too.
		learn := &leakScan{types: types, t: t, vi: vi, m: m, learnOnly: true}
		learn.walk(reflect.ValueOf(view.Waiting))
		view.Waiting.Options, view.Waiting.Text = nil, engine.Msg{}
	}
	sc.walk(reflect.ValueOf(view))
	return sc.err
}

// shownToAll are the objects every seat looked at in the step's
// events: a reveal shows a card to everyone (Black Candle, Boss Rush!),
// so a spectator knows it too (SP-01: public information).
func shownToAll(g *engine.Game, events []engine.Event) map[engine.ObjectID]bool {
	var who map[engine.ObjectID]map[engine.PlayerID]bool
	for _, e := range events {
		if e.Kind == engine.EvLookedAt && e.Object != 0 {
			if who == nil {
				who = map[engine.ObjectID]map[engine.PlayerID]bool{}
			}
			if who[e.Object] == nil {
				who[e.Object] = map[engine.PlayerID]bool{}
			}
			who[e.Object][e.Player] = true
		}
	}
	out := map[engine.ObjectID]bool{}
	for id, ps := range who {
		if len(ps) == len(g.Players) {
			out[id] = true
		}
	}
	return out
}

func viewerName(v engine.Viewer) string {
	switch v.Kind {
	case engine.ViewSpectator:
		return "spectator"
	case engine.ViewJudge:
		return "judge"
	default:
		return fmt.Sprintf("player %d", v.Player)
	}
}

// Where an object lies, as the leak check sorts it.
const (
	placeGone    int8 = iota // moved on (ZoneGone)
	placePublic              // anywhere everyone sees
	placeDeck                // a deck (R-ZONE-04)
	placeHand                // a hand (R-ZONE-08); hand says whose
	placePresent             // a face-down present (R-KRAMPUS-05)
)

// leakTable is where every object lies after one step, and what each
// viewer may see of it. Check builds one per step; the next step reads
// it as the state before.
type leakTable struct {
	place []int8
	hand  []engine.PlayerID
	cards []engine.CardRef
	// byRef lists the live objects of each card; built when first asked.
	byRef   map[engine.CardRef][]engine.ObjectID
	viewers []engine.Viewer
	// looks are the hidden cards each viewer looks at now; seesHand[v][p]
	// says viewer v sees player p's hand.
	looks    []map[engine.ObjectID]bool
	seesHand [][]bool
}

func newLeakTable(g *engine.Game) *leakTable {
	n := len(g.Objects)
	t := &leakTable{place: make([]int8, n), hand: make([]engine.PlayerID, n), cards: make([]engine.CardRef, n)}
	for i := range g.Objects {
		o := &g.Objects[i]
		t.cards[i] = o.Card
		switch o.Zone.Kind {
		case engine.ZoneGone:
			t.place[i] = placeGone
			continue
		case engine.ZoneDeck:
			t.place[i] = placeDeck
		case engine.ZoneHand:
			t.place[i], t.hand[i] = placeHand, o.Controller
		default:
			t.place[i] = placePublic
		}
	}
	if ch := g.Challenge; ch != nil {
		for _, pr := range ch.Presents {
			if !pr.Destroyed && !pr.Flipped && t.place[pr.Object] == placePublic && g.Object(pr.Object).Zone.Kind == engine.ZoneOutside {
				t.place[pr.Object] = placePresent
			}
		}
	}
	t.viewers = []engine.Viewer{{Kind: engine.ViewSpectator}, {Kind: engine.ViewJudge}}
	for _, pl := range g.Players {
		t.viewers = append(t.viewers, engine.Viewer{Kind: engine.ViewPlayer, Player: pl.ID})
	}
	revealed := make([]bool, len(g.Players))
	for _, pl := range g.Players {
		revealed[pl.ID] = handRevealed(g, pl.ID)
	}
	for _, v := range t.viewers {
		t.looks = append(t.looks, looksAt(g, v))
		sees := make([]bool, len(g.Players))
		for _, pl := range g.Players {
			sees[pl.ID] = seesHand(g, v, pl.ID, revealed[pl.ID])
		}
		t.seesHand = append(t.seesHand, sees)
	}
	return t
}

// hidden: viewer vi may not see object id's card, and it is no card
// they were shown (m).
func (t *leakTable) hidden(vi int, id engine.ObjectID, m *viewerMemory) bool {
	if id < 0 || int(id) >= len(t.place) || t.looks[vi][id] || m.objects[id] {
		return false
	}
	switch t.place[id] {
	case placeDeck, placePresent:
		return true
	case placeHand:
		return !t.seesHand[vi][t.hand[id]]
	}
	return false
}

// secretRef: every live copy of r is hidden from viewer vi, and they
// never saw r.
func (t *leakTable) secretRef(vi int, r engine.CardRef, m *viewerMemory) bool {
	if m.refs[r] {
		return false
	}
	if t.byRef == nil {
		t.byRef = map[engine.CardRef][]engine.ObjectID{}
		for i, c := range t.cards {
			if t.place[i] != placeGone {
				t.byRef[c] = append(t.byRef[c], engine.ObjectID(i))
			}
		}
	}
	ids := t.byRef[r]
	for _, id := range ids {
		if !t.hidden(vi, id, m) {
			return false
		}
	}
	return len(ids) > 0
}

// seesHand: v may see player q's hand (see LeakWatch); revealed says
// Guppy's Eye reveals it.
func seesHand(g *engine.Game, v engine.Viewer, q engine.PlayerID, revealed bool) bool {
	switch {
	case v.Kind == engine.ViewJudge: // SP-02
		return true
	case v.Kind == engine.ViewPlayer && v.Player == q: // R-ZONE-08
		return true
	case v.Kind == engine.ViewPlayer && g.Challenge != nil: // R-COOP-07
		return true
	}
	return revealed
}

// handRevealed: Guppy's Eye reveals q's hand to everyone ("each other
// player plays with their hand revealed").
func handRevealed(g *engine.Game, q engine.PlayerID) bool {
	for _, p := range g.Parts(engine.StatRevealHand, q, 0) {
		if p.Amount > 0 {
			return true
		}
	}
	return false
}

// looksAt are the hidden cards v looks at now: a player's own, the
// judge every player's (see LeakWatch).
func looksAt(g *engine.Game, v engine.Viewer) map[engine.ObjectID]bool {
	out := map[engine.ObjectID]bool{}
	switch v.Kind {
	case engine.ViewPlayer:
		playerLooks(g, v.Player, out)
	case engine.ViewJudge:
		for _, pl := range g.Players {
			playerLooks(g, pl.ID, out)
		}
	default: // a spectator looks at nothing (SP-01)
	}
	return out
}

func playerLooks(g *engine.Game, p engine.PlayerID, out map[engine.ObjectID]bool) {
	// "At any time on your turn"; the last turn's view stays as the
	// game ends.
	if g.Turn.Active == p {
		for _, id := range g.Players[p].InPlay {
			if g.Def(id).PeeksTreasure { // There's Options
				for _, top := range g.DeckTop(engine.TreasureDeck, 1) {
					out[top] = true
				}
			}
		}
	}
	w, ch := g.Waiting, g.Choice
	if i := slices.IndexFunc(g.StartChoices, func(c engine.Choice) bool { return c.Player == p }); i >= 0 {
		w, ch = g.PromptFor(p), &g.StartChoices[i]
	}
	if ch == nil || w.Player != p || (w.Kind != engine.PromptChoose && w.Kind != engine.PromptOrder) {
		return
	}
	for _, id := range ch.Objects {
		out[id] = true
	}
	for _, r := range ch.Replacements {
		out[r.Object] = true
	}
	for _, t := range ch.Targets {
		out[t.Object] = true
	}
	if ch.Subject != 0 {
		out[ch.Subject] = true
	}
	if l := ch.Look; l != nil && len(ch.Objects) == 0 {
		for _, id := range g.DeckTop(l.Deck, l.Count) {
			out[id] = true
		}
	}
}

var cardRefType = reflect.TypeFor[engine.CardRef]()

// leakType is what the scan needs of one type: whether a value of it
// can hold an object ID or a card at all; a struct's ID and card
// fields, and the other fields that may hold one (sub); an element's
// type (elem).
type leakType struct {
	kind         reflect.Kind
	holds        bool
	id, card     bool
	ids, cardFds []int
	sub          []leakField
	elem         *leakType
}

// leakField is one struct field the scan walks into.
type leakField struct {
	i    int
	name string
	t    *leakType
}

// leakTypes caches leakType by type; one per LeakWatch, so no lock.
type leakTypes map[reflect.Type]*leakType

func (c leakTypes) of(t reflect.Type) *leakType {
	if lt, ok := c[t]; ok {
		return lt
	}
	// Filled in place: a recursive type finds this one, taken to hold.
	lt := &leakType{kind: t.Kind(), holds: true}
	c[t] = lt
	holds := false
	switch t.Kind() {
	case reflect.Interface:
		holds = true
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Map:
		lt.elem = c.of(t.Elem())
		holds = lt.elem.holds
	case reflect.Struct:
		for i := range t.NumField() {
			switch ft := t.Field(i).Type; ft {
			case objectIDType:
				lt.ids, holds = append(lt.ids, i), true
			case cardRefType:
				lt.cardFds, holds = append(lt.cardFds, i), true
			default:
				if f := c.of(ft); f.holds {
					lt.sub, holds = append(lt.sub, leakField{i, t.Field(i).Name, f}), true
				}
			}
		}
	case reflect.Int:
		lt.id = t == objectIDType
		holds = lt.id
	case reflect.String:
		lt.card = t == cardRefType
		holds = lt.card
	default: // numbers, bools, funcs: no card
	}
	lt.holds = holds
	return lt
}

// leakScan walks one value a viewer receives: it fails on a leak, and
// remembers what it shows (viewerMemory).
type leakScan struct {
	types     leakTypes
	t, before *leakTable
	vi        int
	m         *viewerMemory
	// strict: any object ID or card is a leak (a filtered event).
	strict bool
	// learnOnly: only remember; the value may be shown whole.
	learnOnly bool
	path      []pathPart
	err       error
}

// pathPart is a field name, then an index when i >= 0.
type pathPart struct {
	name string
	i    int
}

func (sc *leakScan) push(name string, i int) { sc.path = append(sc.path, pathPart{name, i}) }
func (sc *leakScan) pop()                    { sc.path = sc.path[:len(sc.path)-1] }

func (sc *leakScan) fail(format string, args ...any) {
	if sc.err != nil {
		return
	}
	var b strings.Builder
	for _, p := range sc.path {
		if p.name != "" {
			if b.Len() > 0 {
				b.WriteByte('.')
			}
			b.WriteString(p.name)
		}
		if p.i >= 0 {
			fmt.Fprintf(&b, "[%d]", p.i)
		}
	}
	sc.err = fmt.Errorf("%s: %s", b.String(), fmt.Sprintf(format, args...))
}

func (sc *leakScan) walk(v reflect.Value) { sc.walkT(v, sc.types.of(v.Type())) }

func (sc *leakScan) walkT(v reflect.Value, lt *leakType) {
	if sc.err != nil || !lt.holds {
		return
	}
	switch lt.kind {
	case reflect.Interface:
		if !v.IsNil() {
			sc.walk(v.Elem())
		}
	case reflect.Pointer:
		if !v.IsNil() {
			sc.walkT(v.Elem(), lt.elem)
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			sc.push("", i)
			sc.walkT(v.Index(i), lt.elem)
			sc.pop()
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			sc.walkT(it.Value(), lt.elem)
		}
	case reflect.Struct:
		sc.walkStruct(v, lt)
	case reflect.Int:
		if lt.id {
			sc.id(engine.ObjectID(v.Int()))
		}
	case reflect.String:
		if lt.card {
			sc.ref(engine.CardRef(v.String()))
		}
	default: // holds is false for every other kind
	}
}

func (sc *leakScan) walkStruct(v reflect.Value, lt *leakType) {
	// A struct with a visible object's ID shows that object's card; one
	// with a hidden object's ID may not show that object's card.
	// The card must be the hidden object's own: a challenge's ability
	// from a face-down present names the challenge card, not the
	// present's. An unset ID is 0 too, so object 0 pairs the same way.
	// A card a shown ID of the same struct has is that object's, not a
	// hidden one's: an event naming a visible trinket leaves its unset
	// Prev and Source at 0, and object 0 may be a copy of the trinket
	// still in its deck (34.8).
	shown := false
	var hiddenIDs []engine.ObjectID
	var shownCards []engine.CardRef
	for _, i := range lt.ids {
		id := engine.ObjectID(v.Field(i).Int())
		sc.id(id)
		switch hid := sc.t.hidden(sc.vi, id, sc.m); {
		case hid:
			hiddenIDs = append(hiddenIDs, id)
		case id != 0:
			shown = true
			shownCards = append(shownCards, sc.t.cards[id])
		}
	}
	var cards []engine.CardRef
	for _, i := range lt.cardFds {
		if r := engine.CardRef(v.Field(i).String()); r != "" {
			cards = append(cards, r)
		}
	}
	for _, c := range cards {
		switch {
		case sc.learnOnly:
			sc.m.learnRef(c)
		case sc.strict:
			sc.fail("keeps card %s", c)
		// An unset ID is 0 too: it pairs only with object 0's card.
		case !slices.Contains(shownCards, c) && slices.ContainsFunc(hiddenIDs, func(id engine.ObjectID) bool { return sc.t.cards[id] == c }):
			sc.fail("shows hidden object %d as its card %s", hiddenIDs[slices.IndexFunc(hiddenIDs, func(id engine.ObjectID) bool { return sc.t.cards[id] == c })], c)
		case shown:
			sc.m.learnRef(c)
		default:
			sc.ref(c)
		}
	}
	if sc.err == nil && len(cards) > 0 {
		for _, i := range lt.ids {
			if id := engine.ObjectID(v.Field(i).Int()); id != 0 && !sc.m.objects[id] {
				sc.m.objects[id] = true // shown with its card
			}
		}
	}
	for _, f := range lt.sub {
		sc.push(f.name, -1)
		sc.walkT(v.Field(f.i), f.t)
		sc.pop()
	}
}

// id checks a bare object ID.
func (sc *leakScan) id(id engine.ObjectID) {
	// Object 0 is a real card, but an unset field is 0 too: a bare 0
	// names nothing (Fuzzing.md, "Every change has an event").
	if sc.learnOnly || id == 0 {
		return
	}
	if sc.strict {
		sc.fail("names object %d", id)
		return
	}
	if sc.t.hidden(sc.vi, id, sc.m) && sc.t.place[id] == placeDeck {
		sc.fail("names hidden deck object %d (%s)", id, sc.t.cards[id])
	}
}

// ref checks a card ref no visible object goes with.
func (sc *leakScan) ref(r engine.CardRef) {
	if r == "" {
		return
	}
	switch {
	case sc.learnOnly:
	case sc.strict:
		sc.fail("keeps card %s", r)
		return
	case sc.t.secretRef(sc.vi, r, sc.m) && (sc.before == nil || sc.before.secretRef(sc.vi, r, sc.m)):
		sc.fail("names %s, hidden from this viewer", r)
		return
	}
	sc.m.learnRef(r)
}

// learnRef remembers card r; a read first, as most are known.
func (m *viewerMemory) learnRef(r engine.CardRef) {
	if !m.refs[r] {
		m.refs[r] = true
	}
}
