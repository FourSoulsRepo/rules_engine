package rulesengine

import (
	"fmt"
	"reflect"
	"slices"
)

// Known is what a seat remembers of cards it cannot see now (ADR 033,
// Decision 2.7 – 2.9 and 19). The zero Known remembers nothing.
type Known struct {
	// Hands are the cards remembered in each player's hand, by seat. The
	// seat's own hand is never hidden from it, so its entry does nothing.
	Hands [][]CardRef
	// Tops are the cards remembered on each deck, top first; Bottoms
	// from the bottom up. "" is a place the seat does not remember.
	Tops    [deckCount][]CardRef
	Bottoms [deckCount][]CardRef
}

// Imagine returns a copy of the game as seat p may imagine it (ADR 033,
// Decision 2): every card p cannot see now is pooled with the hidden
// cards of its kind, shuffled and dealt back, so each zone keeps its
// size and p's view of the copy is p's view of the game. Cards in
// known are dealt where p remembers them, when such a card is among
// the hidden ones; else it is skipped. The copy's RNG starts from seed:
// its dice and draws are not the game's. The game is not changed.
//
// What is hidden is listed in hiddenFrom; a new place that hides a card
// from a seat must be added there (docs/wiki/Rules-engine.md, "Imagined
// game").
func (g *Game) Imagine(p PlayerID, seed uint64, known Known) (*Game, error) {
	if p < 0 || int(p) >= len(g.Players) {
		return nil, fmt.Errorf("imagine: no player %d", p)
	}
	c := g.clone(false) // a world never saves: no copy of the save tracking
	rng := NewRNG(seed)
	slots := g.hiddenFrom(p)
	// hidden is each pool's cards, sorted: what p knows of them is only
	// the pool (ADR 033, Decision 2.14).
	hidden := map[int][]CardRef{}
	for _, s := range slots {
		hidden[s.pool] = append(hidden[s.pool], g.Objects[s.id].Card)
	}
	for _, pool := range hidden {
		slices.Sort(pool)
	}
	for i, ref := range g.dealHidden(slots, hidden, known, &rng) {
		c.Objects[slots[i].id].Card = ref
	}
	c.relabelHidden(p, hidden, &rng)
	c.RNG = rng
	// The real game's clean state and steps hold the hidden cards; a
	// world never saves, so it keeps none and logs no steps.
	c.saved = tracking{off: true}
	return c, nil
}

// hiddenSlot is one object whose card a seat cannot see.
type hiddenSlot struct {
	id ObjectID
	// pool is the card's deck, or deckCount plus its kind for a card of
	// no deck: cards are redealt only within their pool.
	pool int
	// hand is the player whose hand holds it, or NoPlayer; deck and pos
	// (from the bottom) place a deck card, pos is -1 for others.
	hand PlayerID
	deck DeckKind
	pos  int
}

// hiddenFrom lists the objects whose card seat p cannot see now, in a
// fixed order: deck cards bottom up, deck by deck; the other players'
// hands in seat order; face-down presents. A card p looks at now stays
// out of the list (seenBy).
func (g *Game) hiddenFrom(p PlayerID) []hiddenSlot {
	seen := g.seenBy(p)
	var out []hiddenSlot
	for d := range deckCount {
		for i, id := range g.Decks[d] {
			if !seen[id] {
				out = append(out, hiddenSlot{id: id, pool: int(d), hand: NoPlayer, deck: d, pos: i})
			}
		}
	}
	for _, pl := range g.Players {
		if g.seesHand(p, pl.ID) {
			continue
		}
		for _, id := range pl.Hand {
			if !seen[id] {
				out = append(out, hiddenSlot{id: id, pool: g.poolOf(g.Objects[id].Card), hand: pl.ID, pos: -1})
			}
		}
	}
	if ch := g.Challenge; ch != nil {
		for _, pr := range ch.Presents {
			// A live present lies face down outside the game (R-KRAMPUS-05).
			if !pr.Destroyed && !pr.Flipped && g.Objects[pr.Object].Zone.Kind == ZoneOutside && !seen[pr.Object] {
				out = append(out, hiddenSlot{id: pr.Object, pool: g.poolOf(g.Objects[pr.Object].Card), hand: NoPlayer, pos: -1})
			}
		}
	}
	return out
}

// seesHand: p's view shows q's hand (ViewFor): p's own, a revealed
// hand, or any hand of a co-op challenge (R-COOP-07).
func (g *Game) seesHand(p, q PlayerID) bool {
	return p == q || g.bonus(StatRevealHand, q, 0) > 0 || g.Challenge != nil
}

// seenBy lists the deck and hand cards p looks at now, as ViewFor shows
// them: the treasure peek, and the cards of p's open question: its
// options, subject, deck look and order.
func (g *Game) seenBy(p PlayerID) map[ObjectID]bool {
	seen := map[ObjectID]bool{}
	if g.peeksTreasure(p) {
		for _, id := range g.DeckTop(TreasureDeck, 1) {
			seen[id] = true
		}
	}
	w, ch := g.Waiting, g.Choice
	if i := g.startIndex(p); i >= 0 {
		w, ch = g.startPrompt(i), &g.StartChoices[i]
	}
	if ch == nil || w.Player != p || (w.Kind != PromptChoose && w.Kind != PromptOrder) {
		return seen
	}
	for _, id := range ch.Objects {
		seen[id] = true
	}
	for _, r := range ch.Replacements {
		seen[r.Object] = true
	}
	for _, t := range ch.Targets {
		seen[t.Object] = true
	}
	if ch.Subject != 0 {
		seen[ch.Subject] = true
	}
	// A deck look without its cards in Objects is a look at the top
	// (Question.Looks, 20.18).
	if l := ch.Look; l != nil && len(ch.Objects) == 0 {
		for _, id := range g.DeckTop(l.Deck, l.Count) {
			seen[id] = true
		}
	}
	return seen
}

// poolOf is the pool of a card: its deck, or deckCount plus its kind.
// A card with no definition gets a pool of its own (-1).
func (g *Game) poolOf(ref CardRef) int {
	d, ok := g.cards.find(ref)
	if !ok {
		return -1
	}
	if deck, ok := d.Kind.Deck(); ok {
		return int(deck)
	}
	return int(deckCount) + int(d.Kind)
}

// dealHidden returns the card each slot gets: first the known cards,
// each where p remembers it while its pool still holds it, then the
// rest of each pool, shuffled, in slot order. hidden holds each pool's
// cards, sorted, so the deal depends on them, known and rng only: never
// on where the real cards lie.
func (g *Game) dealHidden(slots []hiddenSlot, hidden map[int][]CardRef, known Known, rng *RNG) []CardRef {
	pools := make(map[int][]CardRef, len(hidden))
	keys := make([]int, 0, len(hidden))
	for k, pool := range hidden {
		pools[k] = slices.Clone(pool)
		keys = append(keys, k)
	}
	dealt := make([]CardRef, len(slots))
	// place deals ref to slot i, if the slot is free and ref is still in
	// the slot's pool.
	place := func(i int, ref CardRef) bool {
		if i < 0 || ref == "" || dealt[i] != "" || g.poolOf(ref) != slots[i].pool {
			return false
		}
		pool := pools[slots[i].pool]
		j := slices.Index(pool, ref)
		if j < 0 {
			return false
		}
		pools[slots[i].pool] = slices.Delete(pool, j, j+1)
		dealt[i] = ref
		return true
	}
	deckSlot := func(d DeckKind, pos int) int {
		return slices.IndexFunc(slots, func(s hiddenSlot) bool { return s.hand == NoPlayer && s.pos == pos && s.deck == d })
	}
	for q, hand := range known.Hands {
		for _, ref := range hand {
			for i, s := range slots {
				if s.hand == PlayerID(q) && place(i, ref) {
					break
				}
			}
		}
	}
	for d := range deckCount {
		n := len(g.Decks[d])
		for k, ref := range known.Tops[d] {
			place(deckSlot(d, n-1-k), ref)
		}
		for k, ref := range known.Bottoms[d] {
			place(deckSlot(d, k), ref)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		pool := pools[k]
		rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
		for i, s := range slots {
			if s.pool == k && dealt[i] == "" {
				dealt[i], pool = pool[0], pool[1:]
			}
		}
	}
	return dealt
}

// relabelHidden renames hidden cards where the copy still names them
// after the deal: the past objects of the copy (a card drawn unseen
// left its old object behind) and the options of another player's
// prompt, which p's view does not show. Each such name becomes a card
// drawn by rng from the same pool, so the new name says nothing of the
// old one. A past object the state still points at keeps its card: the
// stack or a boost may show it (a trigger of a monster that left play).
// The loot card another player is playing from hand takes the card
// dealt to it.
func (g *Game) relabelHidden(p PlayerID, hidden map[int][]CardRef, rng *RNG) {
	rename := func(ref CardRef) CardRef {
		pool := hidden[g.poolOf(ref)]
		if _, ok := slices.BinarySearch(pool, ref); !ok {
			return ref
		}
		return pool[rng.Intn(len(pool))]
	}
	used := g.objectRefs()
	for i := range g.Objects {
		if o := &g.Objects[i]; o.Zone.Kind == ZoneGone && !used[o.ID] {
			o.Card = rename(o.Card)
		}
	}
	// A loot card stays in hand while its player picks mode and targets;
	// only that player's view shows it. Its ability names the card dealt
	// there, not the real one (19.221).
	if a := g.Activating; a != nil && g.Objects[a.Source].Zone.Kind == ZoneHand && !g.seesHand(p, a.Player) {
		g.dealActivatedLoot(p, a)
	}
	if g.Waiting.Kind == PromptChoose && g.Waiting.Player != p {
		for i := range g.Waiting.Options {
			args := g.Waiting.Options[i].Args
			for j, a := range args {
				if v, ok := a.Value.(CardValue); ok {
					args[j].Value = CardValue{Card: rename(v.Card)}
				}
			}
		}
	}
}

// dealActivatedLoot names the ability of the loot card another player
// is playing from hand after the card dealt to it. Everyone sees that
// the card has a loot ability (it is choosing targets or a mode), so if
// the dealt card has none, it swaps cards with the first hidden card of
// its pool that has one: the deal keeps its cards, and the activation
// can finish (ADR 048, Decision 5: Activating names a real ability).
func (g *Game) dealActivatedLoot(p PlayerID, a *Activation) {
	if d, _ := g.cards.find(a.Ability.Card); d.Kind != LootCard { //nolint:errcheck // no definition: not a loot card
		return // a copied ↷ ability of an item in play (CopiesTapOnPlay) names no hidden card
	}
	src := &g.Objects[a.Source]
	if d, _ := g.cards.find(src.Card); lootIndex(d) < 0 { //nolint:errcheck // no definition: no loot ability
		for _, s := range g.hiddenFrom(p) {
			o := &g.Objects[s.id]
			if d, _ := g.cards.find(o.Card); s.id != a.Source && s.pool == g.poolOf(src.Card) && lootIndex(d) >= 0 { //nolint:errcheck // as above
				src.Card, o.Card = o.Card, src.Card
				break
			}
		}
	}
	d, _ := g.cards.find(src.Card) //nolint:errcheck // as above
	a.Ability = AbilityRef{Card: src.Card, Index: lootIndex(d)}
}

// objectRefs lists every object the state points at outside the object
// list: zones, the stack, triggers, boosts, choices and the rest. It
// walks the state's types, so a new field is covered without a line here.
func (g *Game) objectRefs() []bool {
	out := make([]bool, len(g.Objects))
	v := reflect.ValueOf(g).Elem()
	t := v.Type()
	for i := range t.NumField() {
		switch t.Field(i).Name {
		case "Objects", "cards", "events", "asks", "saved", "changes":
			// The objects themselves; card definitions; the last step's
			// events, which a copy drops; ask effects, functions only;
			// the save and event-check logs, which a world drops: their
			// past intents name objects the view no longer shows.
			continue
		}
		addObjectRefs(v.Field(i), out)
	}
	return out
}

var objectIDType = reflect.TypeFor[ObjectID]()

// addObjectRefs marks every ObjectID inside v in out.
func addObjectRefs(v reflect.Value, out []bool) {
	if v.Type() == objectIDType {
		if id := v.Int(); id >= 0 && id < int64(len(out)) {
			out[id] = true
		}
		return
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			addObjectRefs(v.Elem(), out)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			addObjectRefs(v.Field(i), out)
		}
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.String {
			return
		}
		for i := range v.Len() {
			addObjectRefs(v.Index(i), out)
		}
	case reflect.Map:
		it := v.MapRange()
		for it.Next() {
			addObjectRefs(it.Key(), out)
			addObjectRefs(it.Value(), out)
		}
	default:
	}
}
