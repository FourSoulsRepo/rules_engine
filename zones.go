package rulesengine

import (
	"fmt"
	"slices"
	"strconv"
)

// DeckZone is the zone of a deck.
func DeckZone(d DeckKind) Zone { return Zone{Kind: ZoneDeck, Deck: d} }

// DiscardZone is the zone of a discard pile.
func DiscardZone(d DeckKind) Zone { return Zone{Kind: ZoneDiscard, Deck: d} }

// AddToDeck puts new cards on top of a deck, in order (the last one ends
// on top). It is for setup, situations, the sandbox and tests.
func (g *Game) AddToDeck(d DeckKind, cards ...CardRef) {
	for _, c := range cards {
		g.Decks[d] = append(g.Decks[d], g.newObject(c, DeckZone(d), NoPlayer))
	}
}

// ShuffleDeck puts a deck in random order. Every shuffle of a deck
// with cards has its shuffled event, which names the deck (19.178).
// Who remembers where its cards lie forgets them (ADR 033, Decision
// 19.8); other reorders out of sight tell deck_order.
func (g *Game) ShuffleDeck(d DeckKind) {
	deck := g.Decks[d]
	g.RNG.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	if g.changes != nil {
		g.changes.shuffled[d] = true
	}
	if len(deck) > 0 {
		g.emit(Event{Kind: EvShuffled, Player: NoPlayer, Text: DeckText(d, "")})
	}
}

// emitDeckOrder tells that deck d's cards changed places out of sight
// (ADR 033, Decision 19.8).
func (g *Game) emitDeckOrder(d DeckKind) {
	g.emit(Event{Kind: EvDeckOrder, Player: NoPlayer, Text: DeckText(d, "")})
}

// drawTop removes the top card of a deck and returns its object.
// An empty deck is refilled from its shuffled discard first (R-ZONE-05).
// ok is false when both are empty.
func (g *Game) drawTop(d DeckKind) (id ObjectID, ok bool) {
	if len(g.Decks[d]) == 0 {
		g.refillDeck(d)
	}
	n := len(g.Decks[d])
	if n == 0 {
		return 0, false
	}
	id = g.Decks[d][n-1]
	g.Decks[d] = g.Decks[d][:n-1]
	return id, true
}

// refillDeck shuffles the discard pile into the empty deck (R-ZONE-05).
// One moved_to_deck with no object tells it: Amount cards, Text
// "<deck> deck". It names no card, so no deck card's object shows
// (19.174).
func (g *Game) refillDeck(d DeckKind) {
	n := len(g.Discards[d])
	for _, id := range g.Discards[d] {
		g.Decks[d] = append(g.Decks[d], g.move(id, DeckZone(d), NoPlayer))
	}
	g.Discards[d] = nil
	if n > 0 {
		g.emit(Event{Kind: EvMovedToDeck, Player: NoPlayer, Amount: n, Text: DeckText(d, "")})
	}
	g.ShuffleDeck(d)
}

// discard puts an object on top of its deck's discard pile (R-ZONE-06)
// and returns the new object. Callers remove it from its old zone list.
func (g *Game) discard(id ObjectID, d DeckKind) ObjectID {
	if own, _ := g.cards.find(g.Object(id).Card); d == MonsterDeck && own.Outside {
		// Not part of the monster deck, so no pile: it leaves the game
		// and may come back from outside (R-ZONE-06, R-CARD-40, 19.258).
		return g.move(id, Zone{Kind: ZoneOutside}, NoPlayer)
	}
	nid := g.move(id, DiscardZone(d), NoPlayer)
	g.Discards[d] = append(g.Discards[d], nid)
	return nid
}

// discardText is the Text of the discarded event of a monster card that
// discard moved to nid: TextOutside when it left the game.
func (g *Game) discardText(nid ObjectID) string {
	if g.Object(nid).Zone.Kind == ZoneOutside {
		return TextOutside
	}
	return ""
}

// TopOf returns the object on top of a slot: the one in play (R-ZONE-02).
func (s Slot) TopOf() (ObjectID, bool) {
	if len(s.Cards) == 0 {
		return 0, false
	}
	return s.Cards[len(s.Cards)-1], true
}

// deckNames are the names used in prompts and events.
var deckNames = [deckCount]string{"treasure", "loot", "monster", "room"}

func (d DeckKind) String() string { return deckNames[d] }

// DecksInPlay lists the decks this game uses (a deck or its discard has
// cards), in a fixed order: the options of "choose a deck".
func (g *Game) DecksInPlay() []DeckKind {
	var out []DeckKind
	for d := range deckCount {
		if len(g.Decks[d])+len(g.Discards[d]) > 0 {
			out = append(out, d)
		}
	}
	return out
}

// DeckTop returns up to n cards from the top of a deck, top first.
func (g *Game) DeckTop(d DeckKind, n int) []ObjectID {
	deck := g.Decks[d]
	n = min(n, len(deck))
	out := make([]ObjectID, 0, n)
	for i := len(deck) - 1; i >= len(deck)-n; i-- {
		out = append(out, deck[i])
	}
	return out
}

// SetDeckTop puts cards that are already on top of a deck back in a new
// order, order[0] on top. They stay the same objects: only the order
// changes.
func (g *Game) SetDeckTop(d DeckKind, order []ObjectID) {
	deck := g.Decks[d]
	rest := deck[:len(deck)-len(order)]
	for i := len(order) - 1; i >= 0; i-- {
		rest = append(rest, order[i])
	}
	g.Decks[d] = rest
	g.emitDeckOrder(d)
}

// MillTop puts the top card of a deck into its discard.
func (g *Game) MillTop(d DeckKind) {
	id, ok := g.drawTop(d)
	if !ok {
		return
	}
	nid := g.discard(id, d)
	g.emit(Event{Kind: EvDiscarded, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Text: DeckText(d, "")})
}

// DiscardTopToDeck puts the top card of a discard on top of its deck.
func (g *Game) DiscardTopToDeck(d DeckKind) {
	pile := g.Discards[d]
	if len(pile) == 0 {
		return
	}
	id := pile[len(pile)-1]
	g.Discards[d] = pile[:len(pile)-1]
	nid := g.move(id, DeckZone(d), NoPlayer)
	g.Decks[d] = append(g.Decks[d], nid)
	g.emit(Event{Kind: EvMovedToDeck, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Text: DeckText(d, "")})
}

// HandToDeckTop puts a loot card from p's hand on top of the loot deck.
// Only p knows which card it was.
func (g *Game) HandToDeckTop(p PlayerID, id ObjectID) {
	g.Players[p].Hand = remove(g.Players[p].Hand, id)
	nid := g.move(id, DeckZone(LootDeck), NoPlayer)
	g.Decks[LootDeck] = append(g.Decks[LootDeck], nid)
	g.emit(Event{Kind: EvMovedToDeck, Player: p, Object: nid, Card: g.Object(nid).Card, Text: DeckText(LootDeck, ""), Private: true})
}

// GiveHandCard moves a loot card from one hand to another (R-MECH-37).
// The receiver learns the card; the giver knew it already, so both see
// it in the event and nobody else does (V-14).
func (g *Game) GiveHandCard(from, to PlayerID, id ObjectID) ObjectID {
	g.Players[from].Hand = remove(g.Players[from].Hand, id)
	nid := g.move(id, Zone{Kind: ZoneHand}, to)
	g.Players[to].Hand = append(g.Players[to].Hand, nid)
	g.emit(Event{
		Kind: EvGaveCard, Player: to, Object: nid, Card: g.Object(nid).Card,
		Text: strconv.Itoa(int(from)), Private: true, SeenBy: []PlayerID{from},
	})
	return nid
}

// LookAt shows cards to p only. A hand card's event names the hand's
// owner in By, so the look can say whose hand it is (19.71).
func (g *Game) LookAt(p PlayerID, ids ...ObjectID) {
	for _, id := range ids {
		o := g.Object(id)
		by := 0
		if o.Zone.Kind == ZoneHand {
			by = int(o.Controller) + 1
		}
		g.emit(Event{Kind: EvLookedAt, Player: p, Object: id, Card: o.Card, Private: true, By: by, Deck: g.deckPlace(id)})
	}
}

// deckPlace is where a deck card lies, or nil for a card in no deck.
func (g *Game) deckPlace(id ObjectID) *DeckPlace {
	z := g.Object(id).Zone
	if z.Kind != ZoneDeck {
		return nil
	}
	deck := g.Decks[z.Deck]
	i := slices.Index(deck, id)
	if i < 0 {
		return nil
	}
	return &DeckPlace{Deck: z.Deck, Depth: len(deck) - 1 - i}
}

// turnOrderFrom lists every player in turn order, starting with p.
func (g *Game) turnOrderFrom(p PlayerID) []PlayerID {
	out := make([]PlayerID, 0, len(g.Players))
	for range g.Players {
		out = append(out, p)
		p = g.next(p)
	}
	return out
}

// DeckToBottom moves a card that is in a deck to its bottom; it stays the
// same object. Everyone sees a card move within the deck (deck_order).
func (g *Game) DeckToBottom(d DeckKind, id ObjectID) {
	g.deckToBottom(d, id)
	g.emitDeckOrder(d)
}

// deckToBottom is DeckToBottom for callers that tell the move by an
// event of their own (top_choice, deck_bottom).
func (g *Game) deckToBottom(d DeckKind, id ObjectID) {
	g.Decks[d] = append([]ObjectID{id}, remove(g.Decks[d], id)...)
}

// KeepOrBottom is p's answer after looking at the top card id of deck
// d: it stays on top, or goes to the bottom. Everyone learns which;
// only p sees the card (19.90).
func (g *Game) KeepOrBottom(p PlayerID, d DeckKind, id ObjectID, bottom bool) {
	where := DeckTextTop
	if bottom {
		g.deckToBottom(d, id)
		where = DeckTextBottom
	}
	g.emit(Event{Kind: EvTopChoice, Player: p, Object: id, Card: g.Object(id).Card, Text: DeckText(d, where), Private: true})
}

// RevealUntilMonster reveals cards from the top of the monster deck,
// for p, until a non-event monster card; then every revealed card goes
// to the bottom in random order (Q-22). An empty deck refills from its
// discard as usual (R-ZONE-05). It returns the monster's card, or ""
// when deck and discard hold none (Q-47.7, Q-47.8). Events met on the
// way only show.
func (g *Game) RevealUntilMonster(p PlayerID) CardRef {
	var shown []ObjectID
	var found CardRef
	for found == "" {
		if len(g.Decks[MonsterDeck]) == 0 {
			if len(g.Discards[MonsterDeck]) == 0 {
				break
			}
			g.refillDeck(MonsterDeck)
		}
		deck := g.Decks[MonsterDeck]
		id := deck[len(deck)-1]
		g.Decks[MonsterDeck] = deck[:len(deck)-1] // off the deck while shown
		shown = append(shown, id)
		g.emit(Event{Kind: EvCardRevealed, Player: p, Object: id, Card: g.Object(id).Card})
		if g.kindOf(id) == MonsterCard {
			found = g.Object(id).Card
		}
	}
	g.ToBottomRandom(MonsterDeck, shown)
	return found
}

// RevealTill reveals cards from the top of deck d to everyone till want
// of them match: "Reveal cards from the top of the monster deck till you
// reveal 2 boss cards" (Boss Rush!). Each match is set aside at the
// bottom of the deck, under every card still to reveal, till the caller
// places it; the rest go to the discard. Set aside, a match is off the
// deck: when only matches are left, the deck is empty and refills at
// once from its shuffled discard, on top of them (R-ZONE-05, 19.290).
// After one refill the reveal stops when the deck runs out again, as
// every card was then revealed (Q-81, main session default). It returns
// the matches in the order revealed.
func (g *Game) RevealTill(d DeckKind, want int, match func(ObjectID) bool) []ObjectID {
	var found []ObjectID
	refilled := false
	for len(found) < want {
		if len(g.Decks[d]) == len(found) { // only set-aside cards are left
			if refilled || len(g.Discards[d]) == 0 {
				break
			}
			aside := g.Decks[d]
			g.Decks[d] = nil
			g.refillDeck(d)
			g.Decks[d] = append(aside, g.Decks[d]...)
			refilled = true
			continue
		}
		top := g.Decks[d][len(g.Decks[d])-1]
		for _, pl := range g.Players {
			g.LookAt(pl.ID, top)
		}
		if match(top) {
			found = append(found, top)
			g.DeckToBottom(d, top)
			continue
		}
		g.MillTop(d)
	}
	return found
}

// EvAbilitiesGained means monster Object gained the abilities of the
// card named by Text (a card ref) till end of turn, for Player
// (GainRevealedMonster).
const EvAbilitiesGained EventKind = "abilities_gained"

// GainRevealedMonster makes monster id gain the abilities of the monster
// card RevealUntilMonster finds, till end of turn (Ghostly Trickery,
// R-TRICK-13, Q-47). Abilities only: stats, rewards and soul stay its
// own. Several gains add up (Q-46). It returns the gained card, or "".
// A gain emits abilities_gained.
func (g *Game) GainRevealedMonster(id ObjectID, p PlayerID) CardRef {
	card := g.RevealUntilMonster(p)
	if card != "" && g.Object(id).Zone.Kind == ZoneInPlay {
		g.GainAbilities(id, card, GainEndOfTurn)
		g.emit(Event{Kind: EvAbilitiesGained, Player: p, Object: id, Card: g.Object(id).Card, Text: string(card)})
	}
	return card
}

// ToBottomRandom puts cards on the bottom of a deck in random order; no
// player orders them (Q-22). A card in a deck stays the same object; a
// card in a slot leaves it. The deck cards' move is one public
// deck_bottom event (19.147); a slot card has its own moved_to_deck.
func (g *Game) ToBottomRandom(d DeckKind, ids []ObjectID) {
	ids = slices.Clone(ids)
	g.RNG.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	n := 0
	for _, id := range ids {
		if g.Object(id).Zone.Kind == ZoneInPlay {
			g.SlotToDeckBottom(id)
		} else {
			g.deckToBottom(d, id)
			n++
		}
	}
	if n > 0 {
		g.emit(Event{Kind: EvDeckBottom, Player: NoPlayer, Amount: n, Text: DeckText(d, "")})
	}
}

// DestroyObject destroys an item, curse or soul that p controls: it goes
// to the discard of its deck, or outside the game if it has none
// (R-MECH-23). Eternal objects stay (R-ABIL-18). It reports whether the
// object was destroyed.
func (g *Game) DestroyObject(p PlayerID, id ObjectID) bool {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || o.Controller != p || g.Eternal(id) {
		return false
	}
	if o.Zone.Slot == ShopSlot && o.Controller == NoPlayer {
		// A shop item: its abilities don't work in the shop (R-CARD-05),
		// so it is simply discarded and its slot refilled (R-SHOP-06).
		g.removeFromSlot(id)
		nid := g.discard(id, TreasureDeck)
		g.emit(Event{Kind: EvDestroyed, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: id})
		g.enqueue(Action{Kind: ActRefillSlots, Player: NoPlayer})
		return true
	}
	if f := g.def(id).InsteadOfDestroy; f != nil && f(g, id) {
		return false // replaced (Bag Lunch)
	}
	if g.def(id).SoulWhenDestroyed && o.Role == RoleItem {
		// The Chest "becomes a soul": no gaining, the curse can't stop it (Q-60).
		o.Role, o.Charged, o.NoAbilities = RoleSoul, false, true
		o.clearCounters()
		g.emit(Event{Kind: EvGainedSoul, Player: p, Object: id, Card: o.Card, Text: TextBecameSoul})
		return false
	}
	attackable := o.Role == RoleItem && g.def(id).Attackable
	g.Players[p].InPlay = remove(g.Players[p].InPlay, id)
	var nid ObjectID
	if d, ok := g.kindOf(id).Deck(); ok {
		nid = g.discard(id, d)
	} else {
		nid = g.move(id, Zone{Kind: ZoneOutside}, NoPlayer)
	}
	g.emit(Event{Kind: EvDestroyed, Player: p, Object: nid, Card: g.Object(nid).Card, Prev: id})
	if attackable {
		// Destroyed any way, an attackable item gives the active player
		// its rewards (R-MECH-05, S-DCR #70: Punching Bag).
		g.moveRewardChanges(id, nid)
		g.rewardsStep(nid)
	}
	return true
}

// GainControl moves an item in play to p: "steal an item". It stays the
// same object; only its controller changes (R-MECH-38); the event's By
// names the old controller (19.193). A shop item leaves its slot, which
// is refilled.
func (g *Game) GainControl(p PlayerID, id ObjectID) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || o.Controller == p {
		return // it left play in the meantime, or is p's already
	}
	if o.Zone.Slot == ShopSlot && o.Controller == NoPlayer {
		g.removeFromSlot(id)
		nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
		g.enterAsItem(p, nid)
		g.emit(Event{Kind: EvGainedTreasure, Player: p, Object: nid, Card: o.Card, Prev: id, Text: "stolen"})
		g.enqueue(Action{Kind: ActRefillSlots, Player: NoPlayer})
		return
	}
	from := o.Controller
	g.Players[from].InPlay = remove(g.Players[from].InPlay, id)
	o.Controller = p
	g.Players[p].InPlay = append(g.Players[p].InPlay, id)
	g.emit(Event{Kind: EvGainedTreasure, Player: p, Object: id, Card: o.Card, Text: "stolen", By: int(from) + 1}) // 19.193
}

// ShopItems lists the items on top of the shop slots.
func (g *Game) ShopItems() []ObjectID {
	var out []ObjectID
	for _, s := range g.Shop {
		if top, ok := s.TopOf(); ok {
			out = append(out, top)
		}
	}
	return out
}

// DiscardMonster puts a monster in a slot into the monster discard; the
// slot is refilled later (RefillSlots). A final boss or minion stays.
func (g *Game) DiscardMonster(id ObjectID) {
	if g.Held(id) {
		return // R-CHAL-04, R-CHAL-10
	}
	g.removeFromSlot(id)
	nid := g.discard(id, MonsterDeck)
	g.emit(Event{Kind: EvDiscarded, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: id, Text: g.discardText(nid)})
}

// DiscardRoom puts a room in a room slot into discard; the slot is
// refilled (R-TURN-12, R-SHOP-06).
func (g *Game) DiscardRoom(id ObjectID) {
	if o := g.Object(id); o.Zone.Kind != ZoneInPlay || o.Zone.Slot != RoomSlot {
		return
	}
	if stay := g.def(id).NoDiscard; stay != nil && stay(g, id) {
		return
	}
	g.removeFromSlot(id)
	nid := g.discard(id, RoomDeck)
	g.emit(Event{Kind: EvDiscarded, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: id})
	g.RefillSlots()
}

// RefillSlots queues the refill of empty slots (R-SHOP-06).
func (g *Game) RefillSlots() { g.enqueue(Action{Kind: ActRefillSlots, Player: NoPlayer}) }

// enterAsItem makes a new object in play an item of p: charged, unless
// the card says it enters deactivated, with its starting counters.
func (g *Game) enterAsItem(p PlayerID, id ObjectID) {
	o, d := g.Object(id), g.def(id)
	o.Role, o.Charged = RoleItem, !d.EntersDeactivated
	if d.EntersWithCounters > 0 {
		o.addCounters("", d.EntersWithCounters)
	}
	g.Players[p].InPlay = append(g.Players[p].InPlay, id)
}

// PlaceQuietly moves the card of the deck object id to seat p: a loot
// card into p's hand, a treasure card or a trinket into p's play area
// as an item, as a draw and a gain would (ADR 033, Decision 20.5). It
// makes the new object with the engine's own move (R-ZONE-01, so Follow
// finds it) and returns it with the events since the last step.
//
// It is quiet: its events trigger nothing, so a card that does
// something as it enters play does not do it. The last max HP still
// follows the new item (R-MECH-21, EV-16): a rule of the state, not a
// trigger. It is for tools that measure a card on a copy of a game
// (enginetest.PlaceQuietly, EV-58); never for a played game.
func (g *Game) PlaceQuietly(id ObjectID, p PlayerID, toPlay bool) (ObjectID, []Event, error) {
	if p < 0 || int(p) >= len(g.Players) {
		return 0, nil, fmt.Errorf("place: no seat %d", p)
	}
	if id < 0 || int(id) >= len(g.Objects) || g.Object(id).Zone.Kind != ZoneDeck {
		return 0, nil, fmt.Errorf("place: object %d is not in a deck", id)
	}
	o, def := g.Object(id), g.def(id)
	if toPlay && def.Kind != TreasureCard && !def.Trinket {
		return 0, nil, fmt.Errorf("place: %s is no item", o.Card)
	}
	if !toPlay && def.Kind != LootCard {
		return 0, nil, fmt.Errorf("place: %s is no loot card", o.Card)
	}
	d := o.Zone.Deck
	g.Decks[d] = remove(g.Decks[d], id)
	if !toPlay {
		nid := g.move(id, Zone{Kind: ZoneHand}, p)
		g.Players[p].Hand = append(g.Players[p].Hand, nid)
		g.events = append(g.events, Event{Kind: EvLooted, Player: p, Object: nid, Card: g.Object(nid).Card, Private: true})
		return nid, g.takeEvents(), nil
	}
	nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
	g.enterAsItem(p, nid)
	card := g.Object(nid).Card
	g.events = append(g.events, // not emit: no trigger sees them
		Event{Kind: EvGainedItem, Player: p, Object: nid, Card: card},
		Event{Kind: EvEnteredPlay, Player: p, Object: nid, Card: card})
	g.checkMaxHP()
	return nid, g.takeEvents(), nil
}

// DealDamageTo puts n damage aimed at t on the stack (R-MECH-15), for
// effects that pick the target on resolution.
func (g *Game) DealDamageTo(t Target, n int, controller PlayerID, source ObjectID) {
	if n <= 0 {
		return
	}
	g.push(StackItem{Kind: StackDamage, Controller: controller, Source: source, Amount: n, Label: eventDamage.Msg(), Target: t})
}

// DealCombatDamageTo is DealDamageTo for combat damage passed on from
// combat damage: "damage dealt to this is also dealt to …" keeps it
// combat damage (S-DCR #145, Q-68).
func (g *Game) DealCombatDamageTo(t Target, n int, controller PlayerID, source ObjectID) {
	if n <= 0 {
		return
	}
	g.push(StackItem{Kind: StackDamage, Controller: controller, Source: source, Amount: n, Label: eventDamage.Msg(), Target: t, Attack: true})
}

// PayHP makes p pay n HP (R-MECH-44): it is lost, not damage. It
// reports whether p could pay.
func (g *Game) PayHP(p PlayerID, n int) bool {
	if g.PlayerHP(p) < n || g.Players[p].Dead {
		return false
	}
	g.Players[p].Damage += n
	g.emit(Event{Kind: EvPaid, Player: p, Amount: n, Text: "HP"})
	if g.PlayerHP(p) == 0 {
		g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Player: p, IsPlayer: true}})
	}
	return true
}

// RerollItem destroys an item; if it is destroyed, its controller gains
// 1 treasure. A shop item is replaced by the top treasure card instead
// (R-MECH-48).
func (g *Game) RerollItem(id ObjectID) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || o.Role != RoleItem {
		return
	}
	if o.Controller == NoPlayer && o.Zone.Slot == ShopSlot {
		g.removeFromSlot(id)
		nid := g.discard(id, TreasureDeck)
		g.emit(Event{Kind: EvDestroyed, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: id})
		g.RefillSlots()
		return
	}
	if p := o.Controller; g.DestroyObject(p, id) {
		g.enqueue(Action{Kind: ActGainTreasure, Player: p, Amount: 1})
	}
}

// Kind returns the card kind of an object.
func (g *Game) Kind(id ObjectID) CardKind { return g.kindOf(id) }

// DiscardShopItem puts a shop item into the treasure discard; the slot is
// refilled later (RefillSlots).
func (g *Game) DiscardShopItem(id ObjectID) {
	g.removeFromSlot(id)
	nid := g.discard(id, TreasureDeck)
	g.emit(Event{Kind: EvDiscarded, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: id})
	g.RefillSlots()
}

// SlotToDeckBottom puts the top card of a shop or monster slot on the
// bottom of its deck; the slot is refilled later (RefillSlots). A final
// boss or minion stays.
func (g *Game) SlotToDeckBottom(id ObjectID) {
	d, ok := g.kindOf(id).Deck()
	if !ok || g.Held(id) { // R-CHAL-04, R-CHAL-10
		return
	}
	g.removeFromSlot(id)
	nid := g.move(id, DeckZone(d), NoPlayer)
	g.Decks[d] = append([]ObjectID{nid}, g.Decks[d]...)
	g.emit(Event{Kind: EvMovedToDeck, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Text: DeckText(d, DeckTextBottom), Prev: id})
}

// DiscardToDeckTop puts a card from a discard pile on top of its deck.
func (g *Game) DiscardToDeckTop(d DeckKind, id ObjectID) {
	g.Discards[d] = remove(g.Discards[d], id)
	nid := g.move(id, DeckZone(d), NoPlayer)
	g.Decks[d] = append(g.Decks[d], nid)
	g.emit(Event{Kind: EvMovedToDeck, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Text: DeckText(d, "")})
}

// RevealTop shows the top card of a deck to everyone.
func (g *Game) RevealTop(d DeckKind) {
	if top := g.DeckTop(d, 1); len(top) > 0 {
		g.emit(Event{Kind: EvCardRevealed, Player: NoPlayer, Object: top[0], Card: g.Object(top[0]).Card, Text: DeckText(d, "")})
	}
}

// lootFromDiscard puts the top n cards of the loot discard into p's
// hand (Compost).
func (g *Game) lootFromDiscard(p PlayerID, n int) {
	for range n {
		pile := g.Discards[LootDeck]
		if len(pile) == 0 {
			return
		}
		id := pile[len(pile)-1]
		g.Discards[LootDeck] = pile[:len(pile)-1]
		nid := g.move(id, Zone{Kind: ZoneHand}, p)
		g.Players[p].Hand = append(g.Players[p].Hand, nid)
		g.emit(Event{Kind: EvLooted, Player: p, Object: nid, Card: g.Object(nid).Card, Text: TextFromDiscard})
	}
}

// CoverMonsterSlot puts the top card of the monster deck on top of
// monster slot i, covering the card there (R-ZONE-10); an event's
// abilities trigger (R-CARD-15).
func (g *Game) CoverMonsterSlot(i int) {
	id, ok := g.drawTop(MonsterDeck)
	if !ok {
		return
	}
	g.enterMonsterSlot(g.coverMonsterSlot(id, i))
}

// PutOnDeck is AddToDeck. Only card tests still call it; they move to
// AddToDeck, then it goes (EV-61).
func (g *Game) PutOnDeck(d DeckKind, cards ...CardRef) { g.AddToDeck(d, cards...) }

// KillObject kills a monster or other object with HP: HP to 0, its
// death on the stack (R-MECH-23).
func (g *Game) KillObject(id ObjectID) { g.killObject(id, NoPlayer, 0) }

// killObject is KillObject by an ability of controller from source. A
// final boss takes 3 damage instead (boss armor, R-CHAL-05).
func (g *Game) killObject(id ObjectID, controller PlayerID, source ObjectID) {
	if g.Object(id).Zone.Kind != ZoneInPlay || g.Eternal(id) {
		return
	}
	if g.IsFinalBoss(id) {
		g.push(StackItem{Kind: StackDamage, Controller: controller, Source: source, Amount: bossArmor, Label: eventDamage.Msg(), Target: Target{Object: id}})
		return
	}
	g.Object(id).Extra().Damage = g.def(id).HP + g.bonus(StatMonsterHP, NoPlayer, id)
	g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Object: id}})
}

// LoseCentsNow queues "p loses n¢" (R-MECH-42).
func (g *Game) LoseCentsNow(p PlayerID, n int) {
	g.enqueue(Action{Kind: ActLoseCents, Player: p, Amount: n})
}

// PlayLootFree makes p play the loot card id from their hand without
// using a loot play (Distant Admiration).
func (g *Game) PlayLootFree(p PlayerID, id ObjectID) {
	g.enqueue(Action{Kind: ActPlayLootFree, Player: p, Object: id})
}

// DiscardToHand puts a card from a discard pile into p's hand ("put a
// card named Pills! from the loot discard into your hand").
func (g *Game) DiscardToHand(d DeckKind, id ObjectID, p PlayerID) {
	if !contains(g.Discards[d], id) {
		return
	}
	g.Discards[d] = remove(g.Discards[d], id)
	nid := g.move(id, Zone{Kind: ZoneHand}, p)
	g.Players[p].Hand = append(g.Players[p].Hand, nid)
	g.emit(Event{Kind: EvLooted, Player: p, Object: nid, Card: g.Object(nid).Card, Text: TextFromDiscard})
}

// PlaceFromDiscard puts a monster card from the monster discard on top
// of monster slot i, covering the card there ("put them in monster
// slots": Dad's Note).
func (g *Game) PlaceFromDiscard(id ObjectID, i int) {
	if !contains(g.Discards[MonsterDeck], id) || i < 0 || i >= len(g.Monsters) {
		return
	}
	g.Discards[MonsterDeck] = remove(g.Discards[MonsterDeck], id)
	g.enterMonsterSlot(g.coverMonsterSlot(id, i))
}

// AddCountersTo puts n generic counters on an object in play, or removes
// them if n is negative.
func (g *Game) AddCountersTo(id ObjectID, n int) { g.AddNamedCounters(id, "", n) }

// AddNamedCounters puts n counters named name on an object in play ("a
// gold counter", "levels up"), or removes them if n is negative.
func (g *Game) AddNamedCounters(id ObjectID, name string, n int) {
	o := g.Object(id)
	if (o.Zone.Kind != ZoneInPlay && !contains(g.BonusSouls, id)) || n == 0 {
		return // in play, or an active bonus soul (Soul of Lust)
	}
	before := o.CountersOf(name)
	o.addCounters(name, n)
	if d := o.CountersOf(name) - before; d != 0 {
		g.emit(Event{Kind: EvCounters, Player: o.Controller, Object: id, Card: o.Card, Amount: d, Text: name})
	}
}

// PutUnder puts a monster in a slot under holder: it leaves its slot,
// which is refilled, and is outside the game (R-ZONE-13: Friendly Ball).
func (g *Game) PutUnder(holder, id ObjectID) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || o.Zone.Slot != MonsterSlot || g.Object(holder).Zone.Kind != ZoneInPlay {
		return
	}
	g.removeFromSlot(id)
	nid := g.move(id, Zone{Kind: ZoneOutside}, NoPlayer)
	h := g.Object(holder)
	h.Extra().Under = append(h.Under(), nid)
	g.emit(Event{Kind: EvMovedToDeck, Player: h.Controller, Object: nid, Card: o.Card, Prev: id, Text: "under " + string(h.Card)})
	g.RefillSlots()
}

// FromUnder puts a card from under holder on top of monster slot i,
// covering the card there; it enters play.
func (g *Game) FromUnder(holder, id ObjectID, i int) ObjectID {
	h := g.Object(holder)
	if !contains(h.Under(), id) || i < 0 || i >= len(g.Monsters) {
		return 0
	}
	h.Extra().Under = remove(h.Under(), id)
	nid := g.coverMonsterSlotFrom(id, i, holder, TextOutside)
	g.enterMonsterSlot(nid)
	return nid
}

// DeckToHand takes a card out of a deck into p's hand; only p sees it.
func (g *Game) DeckToHand(d DeckKind, id ObjectID, p PlayerID) {
	if !contains(g.Decks[d], id) {
		return
	}
	g.Decks[d] = remove(g.Decks[d], id)
	nid := g.move(id, Zone{Kind: ZoneHand}, p)
	g.Players[p].Hand = append(g.Players[p].Hand, nid)
	g.emit(Event{Kind: EvLooted, Player: p, Object: nid, Card: g.Object(nid).Card, Private: true})
}

// TurnOrderFrom lists every player in turn order, starting with p.
func (g *Game) TurnOrderFrom(p PlayerID) []PlayerID { return g.turnOrderFrom(p) }

// coverMonsterSlot puts a card on top of monster slot i, covering the
// card there (R-ZONE-10). An Indomitable card, or one that would cover
// an Indomitable monster, goes into a new slot instead (R-ABIL-23).
func (g *Game) coverMonsterSlot(id ObjectID, i int) ObjectID {
	return g.coverMonsterSlotFrom(id, i, 0, "")
}

// coverMonsterSlotFrom is coverMonsterSlot whose card_revealed says where
// the card comes from, as putInSlotFrom does.
func (g *Game) coverMonsterSlotFrom(id ObjectID, i int, source ObjectID, text string) ObjectID {
	top, had := g.Monsters[i].TopOf()
	if g.def(id).Indomitable || (had && g.Object(top).Zone.Kind == ZoneInPlay && g.def(top).Indomitable) {
		return g.putInSlotFrom(id, MonsterSlot, g.newMonsterSlot(), 0, source, text)
	}
	if had {
		o := g.Object(top)
		o.Zone, o.Role = Zone{Kind: ZoneCovered, Slot: MonsterSlot, Index: i}, RoleNone
	}
	return g.putInSlotFrom(id, MonsterSlot, i, 0, source, text)
}

// newMonsterSlot expands monster slots by 1 and returns the new slot
// (R-MECH-31).
func (g *Game) newMonsterSlot() int {
	g.Monsters = append(g.Monsters, Slot{})
	g.emit(Event{Kind: EvExpanded, Player: NoPlayer, Amount: 1, Text: "monster"})
	return len(g.Monsters) - 1
}

// GiveCents makes from give up to n¢ to another player and returns how
// much was given; giving is not losing (R-MECH-35).
func (g *Game) GiveCents(from, to PlayerID, n int) int {
	n = min(n, g.Players[from].Cents)
	if n <= 0 || from == to {
		return 0
	}
	g.Players[from].Cents -= n
	g.Players[to].Cents += n
	g.emit(Event{Kind: EvGaveCents, Player: from, Amount: n, By: int(to) + 1})
	return n
}
