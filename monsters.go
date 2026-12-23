package rulesengine

import "slices"

// Events, curses and other monster-deck mechanics (step 5.6).

// enterMonsterSlot runs what happens when a card enters a monster slot:
// an event's abilities trigger and it goes to discard at once (R-CARD-15);
// a curse is given to a player (R-ABIL-20).
func (g *Game) enterMonsterSlot(id ObjectID) {
	if g.Object(id).Role != RoleEvent {
		return
	}
	g.emit(Event{Kind: EvEnteredPlay, Player: NoPlayer, Object: id, Card: g.Object(id).Card})
	if g.def(id).Curse {
		g.enqueue(Action{Kind: ActGiveCurse, Player: g.Turn.Active, Object: id})
		return
	}
	// Its abilities have triggered; the card goes to discard at once, so
	// it can't be covered and its slot refills (R-CARD-15, S-DCR #154,
	// Q-78).
	g.finishEvent(id)
}

// finishEvent puts an event whose abilities are done into discard; its
// slot is refilled, or removed if it is a minion slot (R-CARD-15,
// R-SHOP-06, R-CHAL-12). An event its own ability
// covered (Boss Rush! puts a boss in its slot) leaves from under that
// card, which stays (19.61).
func (g *Game) finishEvent(id ObjectID) {
	o := g.Object(id)
	if !eventSlot(o.Zone) || g.kindOf(id) != EventCard || g.def(id).Curse {
		return
	}
	switch o.Zone.Kind {
	case ZoneInPlay:
		g.removeFromSlot(id)
	case ZoneCovered:
		g.takeFromSlot(id)
	default:
		return
	}
	// Its event flies it from its slot to the discard (19.173).
	nid := g.discard(id, MonsterDeck)
	g.emit(Event{Kind: EvDiscarded, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: id})
	g.RefillSlots()
}

// askCurseTarget: the active player picks who gains the curse.
func (g *Game) askCurseTarget(curse ObjectID) {
	if g.Object(curse).Zone.Kind != ZoneInPlay {
		return
	}
	var labels []Msg
	var players []int
	all := make([]PlayerID, 0, len(g.Players))
	for _, pl := range g.Players {
		all = append(all, pl.ID)
	}
	for _, id := range g.choosablePlayers(all) { // R-ABIL-35
		players = append(players, int(id))
		labels = append(labels, PlayerOption(id))
	}
	g.ask(Choice{Purpose: ChooseCursed, Player: g.Turn.Active, Rule: "R-ABIL-20", Objects: []ObjectID{curse}, Slots: players}, labels)
}

// giveCurse moves a curse from its slot to player p.
func (g *Game) giveCurse(curse ObjectID, p PlayerID) {
	g.removeFromSlot(curse)
	nid := g.move(curse, Zone{Kind: ZoneInPlay}, p)
	g.Object(nid).Role = RoleCurse
	g.Players[p].InPlay = append(g.Players[p].InPlay, nid)
	g.emit(Event{Kind: EvCursed, Player: p, Object: nid, Card: g.Object(nid).Card})
	g.RefillSlots()
}

// dropCurses puts a dead player's curses into discard (R-ABIL-20).
func (g *Game) dropCurses(p PlayerID) {
	for _, id := range append([]ObjectID(nil), g.Players[p].InPlay...) {
		if g.Object(id).Role == RoleCurse {
			if f := g.def(id).InsteadOfDestroy; f != nil && f(g, id) {
				continue // "If this would be put into discard, instead …"
			}
			g.Players[p].InPlay = remove(g.Players[p].InPlay, id)
			nid := g.discard(id, MonsterDeck)
			g.emit(Event{Kind: EvDiscarded, Player: p, Object: nid, Card: g.Object(nid).Card, Prev: id})
		}
	}
}

// ExpandShop adds n shop slots; ExpandMonsters adds n monster slots.
// New slots are filled the next time a player would get priority.
func (g *Game) ExpandShop(n int) {
	for range n {
		g.Shop = append(g.Shop, Slot{})
	}
	g.emit(Event{Kind: EvExpanded, Player: NoPlayer, Amount: n, Text: "shop"})
	g.RefillSlots()
}

// ExpandMonsters adds n monster slots (R-MECH-31).
func (g *Game) ExpandMonsters(n int) {
	for range n {
		g.Monsters = append(g.Monsters, Slot{})
	}
	g.emit(Event{Kind: EvExpanded, Player: NoPlayer, Amount: n, Text: "monster"})
	g.RefillSlots()
}

// ForceAttacks gives the active player n more attacks they must make;
// deck makes them attacks on the monster deck ("must attack the monster
// deck 2 times this turn").
func (g *Game) ForceAttacks(n int, deck bool) {
	g.Turn.Attacks += n
	g.Turn.MustAttacks += n
	if deck {
		g.Turn.MustAttackDeck += n
	}
}

// AttackAtOnce marks the owed attack as due at once: "must make an
// additional attack" without "this turn" (S-DCR #78, Q-62).
func (g *Game) AttackAtOnce() { g.Turn.AttackNow = true }

// ForceAttackOn gives the active player one more attack they must make
// on one of ids ("must make an additional attack on it", "on one of
// them"; 19.241). The duty names the ids' cards, so a covered card that
// comes up later still counts (owner, 2026-11-24). Only those the active
// player can attack now count (owedTargets); once none is left, the
// owed attack ends and the extra attack stays as a free one. A new duty
// does not replace an old one: each stays owed, and the attacker picks
// the order (S-OFF Attacking, S-DCR #119; Q-82, 19.298).
func (g *Game) ForceAttackOn(ids ...ObjectID) {
	g.Turn.Attacks++
	var duty []CardRef
	for _, id := range ids {
		if card := g.Object(id).Card; !slices.Contains(duty, card) {
			duty = append(duty, card)
		}
	}
	if len(duty) > 0 {
		g.Turn.setCardDuties(append(g.Turn.cardDuties(), duty))
	}
}

// OweAttack makes the active player attack id this turn if able
// (Krampus, The Harbingers: "must attack this once each turn"). A second
// such duty does not replace the first; each stays owed (Q-82, 19.298).
func (g *Game) OweAttack(id ObjectID) {
	g.Turn.MustAttack, g.Turn.MustAttackMore = oweObject(g.Turn.MustAttack, g.Turn.MustAttackMore, id)
}

// OweManualAttack makes the active player attack id this turn if able,
// before any other forced attack (Monster Manual, Q-76). A second use
// adds its monster; both stay owed (Q-82, 19.298).
func (g *Game) OweManualAttack(id ObjectID) {
	g.Turn.ManualAttack, g.Turn.ManualMore = oweObject(g.Turn.ManualAttack, g.Turn.ManualMore, id)
}

// oweObject adds id to the duties first and more, once.
func oweObject(first ObjectID, more []ObjectID, id ObjectID) (ObjectID, []ObjectID) {
	switch {
	case id == first || contains(more, id):
		return first, more
	case first == 0:
		return id, more
	default:
		return first, append(more, id)
	}
}

// meetObject drops id from the duties first and more: an attack on it is
// made, which meets every "must attack it" duty on it.
func meetObject(first ObjectID, more []ObjectID, id ObjectID) (ObjectID, []ObjectID) {
	all := slices.DeleteFunc(append([]ObjectID{first}, more...), func(x ObjectID) bool { return x == 0 || x == id })
	if len(all) == 0 {
		return 0, nil
	}
	if len(all) == 1 {
		return all[0], nil
	}
	return all[0], all[1:]
}

// objectDuties lists the duties first and more, without zeros.
func objectDuties(first ObjectID, more []ObjectID) []ObjectID {
	if first == 0 {
		return more
	}
	return append([]ObjectID{first}, more...)
}

// cardDuties lists the turn's "additional attack on one of these"
// duties, oldest first (19.241, 19.298).
func (t *Turn) cardDuties() [][]CardRef {
	var out [][]CardRef
	if len(t.MustAttackOneOfCards) > 0 {
		out = append(out, t.MustAttackOneOfCards)
	}
	return append(out, t.MustAttackMoreOf...)
}

// setCardDuties stores ds: the first in MustAttackOneOfCards, the rest
// in MustAttackMoreOf.
func (t *Turn) setCardDuties(ds [][]CardRef) {
	t.MustAttackOneOfCards, t.MustAttackMoreOf = nil, nil
	if len(ds) > 0 {
		t.MustAttackOneOfCards = ds[0]
	}
	if len(ds) > 1 {
		t.MustAttackMoreOf = ds[1:]
	}
}

// owedCards lists every card a duty of the turn names, once.
func (t *Turn) owedCards() []CardRef {
	var out []CardRef
	for _, d := range t.cardDuties() {
		for _, c := range d {
			if !slices.Contains(out, c) {
				out = append(out, c)
			}
		}
	}
	return out
}

// meetCardDuty: an attack on card meets one duty that names it. With
// several, the one with the fewest cards: the others keep the most
// choice (R-ATK-03).
func (t *Turn) meetCardDuty(card CardRef) {
	ds := t.cardDuties()
	best := -1
	for i, d := range ds {
		if slices.Contains(d, card) && (best < 0 || len(d) < len(ds[best])) {
			best = i
		}
	}
	if best >= 0 {
		t.setCardDuties(slices.Delete(ds, best, best+1))
	}
}

// TakeFromDeck takes a card out of a deck and puts it into play as an
// item of p ("search the treasure deck for …, gain it").
func (g *Game) TakeFromDeck(d DeckKind, id ObjectID, p PlayerID) {
	g.Decks[d] = remove(g.Decks[d], id)
	nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
	g.enterAsItem(p, nid)
	g.emit(Event{Kind: EvGainedTreasure, Player: p, Object: nid, Card: g.Object(nid).Card, Text: "searched"})
	g.emit(Event{Kind: EvGainedItem, Player: p, Object: nid, Card: g.Object(nid).Card})
	g.emit(Event{Kind: EvEnteredPlay, Player: p, Object: nid, Card: g.Object(nid).Card})
}

// HealPlayer removes up to n damage from a living player (R-MECH-40).
func (g *Game) HealPlayer(p PlayerID, n int) {
	pl := &g.Players[p]
	if pl.Dead || n <= 0 {
		return
	}
	h := min(n, pl.Damage)
	pl.Damage -= h
	g.emit(Event{Kind: EvHealed, Player: p, Amount: h})
}

// HealObject removes up to n damage from a monster or object.
func (g *Game) HealObject(id ObjectID, n int) {
	o := g.Object(id)
	h := min(n, o.Damage())
	if h > 0 {
		o.Extra().Damage -= h
	}
	g.emit(Event{Kind: EvHealed, Player: NoPlayer, Object: id, Card: o.Card, Amount: h})
}

// AddDeckAttack lets the active player attack the monster deck one more
// time this turn ("may attack the monster deck an additional time").
func (g *Game) AddDeckAttack() {
	g.Turn.Attacks++
	g.Turn.DeckAttacks++
}

// PutIntoDeck puts a card that is outside the game or in a slot into a
// deck, below the top n cards (0: on top).
func (g *Game) PutIntoDeck(d DeckKind, id ObjectID, n int) {
	if z := g.Object(id).Zone; z.Kind == ZoneDiscard {
		g.Discards[z.Deck] = remove(g.Discards[z.Deck], id) // an event already in discard (Q-78)
	}
	if g.Object(id).Zone.Kind == ZoneInPlay {
		if g.Held(id) {
			return // a final boss or minion stays (R-CHAL-04, R-CHAL-10)
		}
		g.removeFromSlot(id) // a monster or shop card in its slot
	}
	nid := g.move(id, DeckZone(d), NoPlayer)
	deck := g.Decks[d]
	at := max(len(deck)-n, 0)
	g.Decks[d] = append(deck[:at:at], append([]ObjectID{nid}, deck[at:]...)...)
	g.emit(Event{Kind: EvMovedToDeck, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Amount: n, Text: DeckText(d, "")})
}

// PlaceFromDeck takes a card out of the monster deck and puts it on
// top of monster slot i ("put it in a monster slot"); it returns the
// card's new object (R-ZONE-01).
func (g *Game) PlaceFromDeck(id ObjectID, i int) ObjectID {
	g.Decks[MonsterDeck] = remove(g.Decks[MonsterDeck], id)
	nid := g.coverMonsterSlot(id, i)
	g.enterMonsterSlot(nid)
	return nid
}

// PlaceRoomFromDeck takes a card out of the room deck and puts it on
// top of room slot i, covering the room there (Red Key).
func (g *Game) PlaceRoomFromDeck(id ObjectID, i int) {
	if i < 0 || i >= len(g.Rooms) {
		return
	}
	g.Decks[RoomDeck] = remove(g.Decks[RoomDeck], id)
	if top, ok := g.Rooms[i].TopOf(); ok {
		o := g.Object(top)
		o.Zone, o.Role = Zone{Kind: ZoneCovered, Slot: RoomSlot, Index: i}, RoleNone
	}
	g.putInSlot(id, RoomSlot, i)
}

// checkBonusSouls gives each active bonus soul to the first player, in
// turn order from the active player, who meets its condition (R-ZONE-14).
func (g *Game) checkBonusSouls() bool {
	gained := false
	for _, id := range append([]ObjectID(nil), g.BonusSouls...) {
		cond := g.def(id).BonusSoul
		if cond == nil || g.Object(id).Zone.Kind != ZoneOutside {
			continue
		}
		for _, p := range g.turnOrderFrom(g.Turn.Active) {
			if cond(g, p) && g.CanGainSouls(p) {
				g.BonusSouls = remove(g.BonusSouls, id)
				nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
				g.Object(nid).Role = RoleSoul
				g.Players[p].InPlay = append(g.Players[p].InPlay, nid)
				g.emit(Event{Kind: EvGainedSoul, Player: p, Object: nid, Card: g.Object(nid).Card, Text: "bonus soul"})
				gained = true
				break
			}
		}
	}
	return gained
}

// SoulFromDiscard takes the latest card named card from a discard pile
// and gives it to p as a soul. Only tests use it: a card's "This becomes
// a soul" takes its own object (GainThisSoul, 19.256).
func (g *Game) SoulFromDiscard(d DeckKind, card CardRef, p PlayerID) {
	pile := g.Discards[d]
	for i := len(pile) - 1; i >= 0; i-- {
		if g.Object(pile[i]).Card == card {
			g.gainSoulFromDiscard(pile[i], d, p)
			return
		}
	}
}

// ThisInDiscard follows the card of src into a discard pile: "this" of
// an ability whose card was destroyed or resolved. A copied ability's
// source is the copier, so it finds the copier, never another card of
// the same name (S-DCR #27, Q-61, 19.256). It reports false when the
// card is anywhere else.
func (g *Game) ThisInDiscard(src ObjectID) (ObjectID, DeckKind, bool) {
	id := g.Follow(src)
	z := g.Object(id).Zone
	if z.Kind != ZoneDiscard || !contains(g.Discards[z.Deck], id) {
		return 0, 0, false
	}
	return id, z.Deck, true
}

// gainSoulFromDiscard moves id from discard pile d into p's play area
// as a soul; "Gain it" is gaining, so Curse of the Soulless stops it.
// The event's Prev is the discarded object, where the client flies it
// from.
func (g *Game) gainSoulFromDiscard(id ObjectID, d DeckKind, p PlayerID) {
	if !g.CanGainSouls(p) {
		return
	}
	g.Discards[d] = remove(g.Discards[d], id)
	nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
	g.Object(nid).Role = RoleSoul
	g.Players[p].InPlay = append(g.Players[p].InPlay, nid)
	g.emit(Event{Kind: EvGainedSoul, Player: p, Object: nid, Card: g.Object(nid).Card, Prev: id})
}

// GiveCurseFromDeck takes a curse out of the monster deck and gives it to
// p (Black Candle).
func (g *Game) GiveCurseFromDeck(curse ObjectID, p PlayerID) {
	g.Decks[MonsterDeck] = remove(g.Decks[MonsterDeck], curse)
	nid := g.move(curse, Zone{Kind: ZoneInPlay}, p)
	g.Object(nid).Role = RoleCurse
	g.Players[p].InPlay = append(g.Players[p].InPlay, nid)
	g.emit(Event{Kind: EvCursed, Player: p, Object: nid, Card: g.Object(nid).Card})
}

// CanGainSouls reports whether p may gain souls (Curse of the
// Soulless). Being given or stealing a soul is not gaining (R-MECH-35).
func (g *Game) CanGainSouls(p PlayerID) bool { return g.bonus(StatNoSouls, p, 0) == 0 }

// GainSoul makes a card outside the game (a dead monster) a soul of p.
// It reports false if p can't gain souls. Its gained_soul names the
// moved object as Prev, so the client flies it from where it died (19.73).
func (g *Game) GainSoul(id ObjectID, p PlayerID) bool {
	if !g.CanGainSouls(p) {
		return false
	}
	nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
	g.Object(nid).Role = RoleSoul
	g.Players[p].InPlay = append(g.Players[p].InPlay, nid)
	g.emit(Event{Kind: EvGainedSoul, Player: p, Object: nid, Card: g.Object(nid).Card, Prev: id})
	return true
}

// PassCurse queues "give this curse to another player" for its holder,
// who chooses (Curse of the Soulless).
func (g *Game) PassCurse(curse ObjectID) {
	g.enqueue(Action{Kind: ActPassCurse, Player: g.Object(curse).Controller, Object: curse})
}

func (g *Game) askPassCurse(p PlayerID, curse ObjectID) {
	if o := g.Object(curse); o.Zone.Kind != ZoneInPlay || o.Controller != p {
		return
	}
	others := g.choosablePlayers(g.turnOrderFrom(p)[1:])
	labels := make([]Msg, len(others))
	slots := make([]int, len(others))
	for i, q := range others {
		labels[i] = PlayerOption(q)
		slots[i] = int(q)
	}
	g.ask(Choice{Purpose: ChoosePassCurse, Player: p, Rule: "R-ABIL-20", Objects: []ObjectID{curse}, Slots: slots, Question: promptPassCurse.Msg()}, labels)
}

// passCurse moves a curse from its holder to p; the event's By names
// the old holder (19.193).
func (g *Game) passCurse(curse ObjectID, p PlayerID) {
	o := g.Object(curse)
	from := o.Controller
	g.Players[from].InPlay = remove(g.Players[from].InPlay, curse)
	o.Controller = p
	g.Players[p].InPlay = append(g.Players[p].InPlay, curse)
	g.emit(Event{Kind: EvCursed, Player: p, Object: curse, Card: o.Card, By: int(from) + 1}) // 19.193
}

// GainBonusSoul gives an active bonus soul to p ("the active player
// gains this soul"); it reports false if p can't gain souls.
func (g *Game) GainBonusSoul(id ObjectID, p PlayerID) bool {
	if !contains(g.BonusSouls, id) || g.Object(id).Zone.Kind != ZoneOutside || !g.CanGainSouls(p) {
		return false
	}
	g.BonusSouls = remove(g.BonusSouls, id)
	nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
	g.Object(nid).Role = RoleSoul
	g.Players[p].InPlay = append(g.Players[p].InPlay, nid)
	g.emit(Event{Kind: EvGainedSoul, Player: p, Object: nid, Card: g.Object(nid).Card, Text: "bonus soul"})
	return true
}
