package rulesengine

import (
	"fmt"
	"slices"
)

// Target is what a stack item aims at.
type Target struct {
	Object ObjectID `json:"object,omitempty"`
	Player PlayerID `json:"player"`
	// IsPlayer is true when the target is Player, otherwise Object.
	IsPlayer bool `json:"is_player,omitempty"`
}

// AttackState tracks the attack in progress (R-ATK).
type AttackState struct {
	// LastRoll is the latest attack roll's result.
	LastRoll int      `json:"last_roll,omitempty"`
	On       bool     `json:"on,omitempty"`      // an attack was declared
	Started  bool     `json:"started,omitempty"` // a target was chosen
	Target   ObjectID `json:"target,omitempty"`
	// Revealed is the monster-deck card waiting for a slot (R-ATK-08).
	Revealed ObjectID `json:"revealed,omitempty"`
	// Deck: the attack was declared on the monster deck; it is not an
	// attack declared on a monster even when a monster is revealed (R-ATK-05).
	Deck bool `json:"deck,omitempty"`
	// Helpers make an attack roll after each attack roll of the active
	// player, in turn order (R-ATK-21); Queue holds those still to roll
	// this round. Share also gain the rewards if the target dies this
	// attack (Sibling Rivalry).
	// Rolls counts the attack rolls made against the target this attack
	// ("every other attack roll made against it": Null).
	Rolls int `json:"rolls,omitempty"`
	// StopAfter ends the attack once the current roll's combat damage has
	// resolved (Turdlings).
	StopAfter bool       `json:"stop_after,omitempty"`
	Helpers   []PlayerID `json:"helpers,omitempty"`
	Queue     []PlayerID `json:"queue,omitempty"`
	Share     []PlayerID `json:"share,omitempty"`
}

// Events about combat and death.
const (
	EvAttackDeclared EventKind = "attack_declared"
	EvAttackTarget   EventKind = "attack_target"
	EvAttackEnded    EventKind = "attack_ended"
	EvDamaged        EventKind = "damaged"
	EvDied           EventKind = "died"
	// EvObjectDied: an attackable item or room died (R-MECH-05); Text is
	// "item" or "room". Monster-death triggers don't see it.
	EvObjectDied     EventKind = "object_died"
	EvGainedSoul     EventKind = "gained_soul"
	EvGainedTreasure EventKind = "gained_treasure"
	// EvGainedItem: Player gained the item Object: from the treasure deck,
	// bought, searched for, or a trinket; never stolen or given
	// (R-MECH-35). "When you gain or purchase this" looks at it.
	EvGainedItem  EventKind = "gained_item"
	EvDestroyed   EventKind = "destroyed"
	EvDeactivated EventKind = "deactivated"
)

// def is the definition of the card an object acts as; read it, never
// write it (the index is shared, EV-45).
func (g *Game) def(id ObjectID) *CardDef {
	d, _ := g.cards.find(g.CardOf(id)) //nolint:errcheck // every object's card has a definition (checked at setup)
	return d
}

// CardOf is the card an object acts as: the card it copies, if any, or
// its own (Diplopia, Modeling Clay). Where it goes when it leaves play
// still follows its own card.
func (g *Game) CardOf(id ObjectID) CardRef {
	o := g.Object(id)
	if o.CopyOf() != "" {
		return o.CopyOf()
	}
	if o.Flipped {
		if d, ok := g.cards.find(o.Card); ok && d.Back != "" {
			return d.Back
		}
	}
	return o.Card
}

// EvFlipped means Object turned to its other face; Card is the face now up.
const EvFlipped EventKind = "flipped"

// Flip turns an object to its other face, if its card has one
// (R-MECH-33): an object in play, or a challenge's rule card outside
// the game, whose face up then has the abilities (R-TRICK-11, Q-43).
// It reports whether it flipped.
func (g *Game) Flip(id ObjectID) bool {
	o := g.Object(id)
	d, ok := g.cards.find(o.Card)
	ruleCard := g.Challenge != nil && g.Challenge.Card == id
	if !ok || d.Back == "" || (o.Zone.Kind != ZoneInPlay && !ruleCard) {
		return false
	}
	o.Flipped = !o.Flipped
	g.emit(Event{Kind: EvFlipped, Player: o.Controller, Object: id, Card: g.CardOf(id)})
	return true
}

// FlipThis flips the ability's own object: "flip this" (Anima Sola; the
// Trick/Treat card, R-TRICK-11). A "you may" flip wraps it in a yes/no
// ask (cardkit.May).
func FlipThis() Effect {
	return EffectFunc(func(c *Ctx) { c.G.Flip(c.Source) })
}

// WhenFlippedToThisSide triggers when this object is flipped to the face
// that has the trigger.
func WhenFlippedToThisSide() Trigger {
	return Trigger{On: EvFlipped, Match: func(_ *Game, self ObjectID, e Event) bool { return e.Object == self }}
}

// PlaceFromOutside puts a card of the game's sets that is outside the
// game on top of monster slot i ("put a card named The Harbingers from
// outside the game into a monster slot"). It does nothing if no copy is
// outside the game (R-ZONE-15) and returns the new object, or 0.
func (g *Game) PlaceFromOutside(card CardRef, i int) ObjectID {
	if _, ok := g.cards.find(card); !ok || i < 0 || i >= len(g.Monsters) {
		return 0
	}
	for _, o := range g.Objects {
		if o.Card == card && o.Zone.Kind != ZoneGone && o.Zone.Kind != ZoneOutside {
			return 0 // the one copy is in the game already
		}
	}
	id := g.newObject(card, Zone{Kind: ZoneOutside}, NoPlayer)
	nid := g.coverMonsterSlotFrom(id, i, 0, TextOutside)
	g.enterMonsterSlot(nid)
	return nid
}

// Eternal reports whether an object is eternal: printed or gained
// (R-ABIL-18). A card that lost all abilities lost Eternal too (Q-23).
func (g *Game) Eternal(id ObjectID) bool {
	o := g.Object(id)
	// Eternal from an effect (Eden, a starting item) is the object's own:
	// a copy loses it while it copies (R-MECH-08, S-DCR #34, Q-77).
	kept := !o.NoAbilities && ((g.def(id).Eternal && !o.LostEternal) || (o.Eternal && o.CopyOf() == ""))
	return kept || g.boosted(StatEternal, id)
}

// Guppy reports whether an object has the -Guppy- tag: printed, copied
// or gained (R-ABIL-22, R-ABIL-38: Golden Trinket, Glitch; S-DCR #58).
// A card that lost all abilities lost the tag too, as Eternal (Q-23).
func (g *Game) Guppy(id ObjectID) bool {
	if g.Object(id).NoAbilities {
		return false
	}
	found := false
	g.eachFace(id, func(c CardRef) {
		if d, ok := g.cards.find(c); ok && d.Guppy {
			found = true
		}
	})
	return found
}

// DestroyableSouls are the souls p controls that can be destroyed: the
// options of "destroy a soul you control" (Q-23).
func (g *Game) DestroyableSouls(p PlayerID) []ObjectID {
	var out []ObjectID
	for _, id := range g.Players[p].InPlay {
		if g.Object(id).Role == RoleSoul && !g.Eternal(id) {
			out = append(out, id)
		}
	}
	return out
}

// boosted reports whether the object has a till-end-of-turn boost of stat.
func (g *Game) boosted(stat Stat, id ObjectID) bool {
	for _, b := range g.Boosts {
		if b.Stat == stat && b.Object == id {
			return true
		}
	}
	return false
}

// HP is an object's remaining health; an attacked player's character
// stands for the player (R-ATK-20).
func (g *Game) HP(id ObjectID) int {
	if p, ok := g.characterOf(id); ok {
		return g.PlayerHP(p)
	}
	return max(g.objectMaxHP(id)-g.Object(id).Damage(), 0)
}

// objectMaxHP is the max HP of an object that is not a player's
// character: its card's HP and a monster's bonuses.
func (g *Game) objectMaxHP(id ObjectID) int {
	return g.def(id).HP + g.monsterBonus(StatMonsterHP, id)
}

// characterOf: id is a player's character; p is that player.
func (g *Game) characterOf(id ObjectID) (PlayerID, bool) {
	o := g.Object(id)
	if o.Role != RoleCharacter || o.Controller == NoPlayer || g.Players[o.Controller].Character != id {
		return NoPlayer, false
	}
	return o.Controller, true
}

// monsterBonus is bonus for a monster stat; items and rooms that can be
// attacked are not monsters (R-MECH-04).
func (g *Game) monsterBonus(stat Stat, id ObjectID) int {
	if g.Object(id).Role != RoleMonster {
		return 0
	}
	return g.bonus(stat, NoPlayer, id)
}

// AttackedPlayer is the player being attacked, if the attack is on a
// player (R-ATK-20).
func (g *Game) AttackedPlayer() (PlayerID, bool) {
	if !g.Attack.Started {
		return NoPlayer, false
	}
	return g.characterOf(g.Attack.Target)
}

// PlayerAttackDC is the evasion of player p for the active player's
// attack, and whether p may be attacked at all: the newest effect that
// allows it sets it (R-MECH-06).
func (g *Game) PlayerAttackDC(p PlayerID) (int, bool) {
	pt, ok := g.playerAttackDCPart(p)
	return pt.Amount, ok
}

// playerAttackDCPart is the effect PlayerAttackDC uses, with its source,
// so the view shows the one that counts (ADR 037).
func (g *Game) playerAttackDCPart(p PlayerID) (Part, bool) {
	if g.Players[p].Dead {
		return Part{}, false
	}
	for i := len(g.Boosts) - 1; i >= 0; i-- {
		if b := g.Boosts[i]; b.Stat == StatPlayerAttackDC && b.Object == 0 && b.Player == p {
			// An effect of this turn is the newest. It may name the active
			// player: Lust for Blood! on yourself (S-DCR #111, Q-73).
			return Part{Stat: StatPlayerAttackDC, Source: b.Source, Amount: b.Amount, Lasts: LastsTurn}, true
		}
	}
	if p == g.Turn.Active {
		return Part{}, false // "attack other players" (statics)
	}
	pt, newest := Part{Stat: StatPlayerAttackDC}, ObjectID(-1)
	g.eachInPlay(func(id ObjectID) {
		d, ok := g.cards.find(g.CardOf(id))
		if !ok {
			return
		}
		for _, s := range d.Statics {
			if s.Stat == StatPlayerAttackDC && s.Applies(g, id, p, 0) && id > newest {
				pt.Source, pt.Amount, pt.When, newest = id, s.amount(g, id), s.When, id
			}
		}
	})
	return pt, newest >= 0
}

// PlayerHP is a player's remaining health (R-CARD-25, R-MECH-19).
func (g *Game) PlayerHP(p PlayerID) int {
	return max(g.playerMaxHP(p)-g.Players[p].Damage, 0)
}

// playerMaxHP is a player's max HP: the character's HP and its bonuses.
func (g *Game) playerMaxHP(p PlayerID) int {
	return g.def(g.Players[p].Character).HP + g.bonus(StatPlayerHP, p, 0)
}

// hpKey names a player (id 0) or an object with HP for checkMaxHP.
type hpKey struct {
	p  PlayerID
	id ObjectID
}

// checkMaxHP applies R-MECH-21: max HP that went down since the last
// check also removes that much marked damage; this is not healing. A
// player or monster left at 0 HP this way gets its death on the stack
// (R-DEATH-01). The last max HP is not saved: between Apply calls it is
// always the current max HP.
//
// It runs before every automatic step, so it is kept cheap (23.10): the
// cards in play and their HP statics are listed once per check, into
// buffers on the stack (EV-49), not once per player and monster, and
// the last max HP is updated in place.
//
// It reports whether it changed anything: a last max HP, marked damage,
// the stack. When it did not, the state is as it was, so a check right
// after it finds the same; run skips that one (EV-49).
func (g *Game) checkMaxHP() (changed bool) {
	if g.maxHP == nil {
		g.maxHP = make(map[hpKey]int, len(g.Players)+4)
	}
	var inBuf [64]ObjectID
	in := inBuf[:0]
	g.eachInPlay(func(id ObjectID) { in = append(in, id) })
	var buf [8]hpStatic
	hs := g.hpStatics(in, buf[:0])
	for i := range g.Players {
		p, pl := PlayerID(i), &g.Players[i]
		k, m := hpKey{p: p}, g.def(pl.Character).HP+g.hpBonus(hs, StatPlayerHP, p, 0)
		was, ok := g.maxHP[k]
		if ok && was == m {
			continue
		}
		g.maxHP[k], changed = m, true
		if ok && m < was {
			alive := !pl.Dead && was > pl.Damage
			g.logHPFell(k, pl.Damage, max(pl.Damage-(was-m), 0))
			pl.Damage = max(pl.Damage-(was-m), 0)
			if alive && g.PlayerHP(p) == 0 {
				g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Player: p, IsPlayer: true}})
			}
		}
	}
	var seenBuf [64]ObjectID
	seen := seenBuf[:0]
	for _, id := range in {
		if _, ok := g.characterOf(id); ok || g.def(id).HP == 0 {
			continue
		}
		seen = append(seen, id)
		o := g.Object(id)
		m := g.def(id).HP
		if o.Role == RoleMonster {
			m += g.hpBonus(hs, StatMonsterHP, NoPlayer, id)
		}
		k := hpKey{id: id}
		was, ok := g.maxHP[k]
		if ok && was == m {
			continue
		}
		g.maxHP[k], changed = m, true
		if ok && m < was {
			alive := was > o.Damage()
			g.logHPFell(k, o.Damage(), max(o.Damage()-(was-m), 0))
			if x := o.ObjectExtra; x != nil {
				x.Damage = max(x.Damage-(was-m), 0)
			}
			if alive && g.HP(id) == 0 && !g.Eternal(id) {
				g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Object: id}})
			}
		}
	}
	// Objects no longer checked are forgotten, as a new map would. The
	// checked ones are sorted for the lookup: no scan per entry (EV-49).
	if len(g.maxHP) > len(g.Players)+len(seen) {
		slices.Sort(seen)
		for k := range g.maxHP {
			if _, found := slices.BinarySearch(seen, k.id); k.id != 0 && !found {
				delete(g.maxHP, k)
				changed = true
			}
		}
	}
	return changed
}

// staleMaxHP reports a last max HP that is not the current one. Between
// Apply calls the last max HP is always current (run brings it up to
// date), so a save, which leaves it out, loses nothing (EV-16). A game
// that never checked yet (just loaded) or is over has nothing to compare.
func (g *Game) staleMaxHP() error {
	if g.maxHP == nil || g.Over {
		return nil
	}
	in := g.inPlay()
	var buf [8]hpStatic
	hs := g.hpStatics(in, buf[:0])
	n := 0
	same := func(k hpKey, m int) error {
		n++
		if was, ok := g.maxHP[k]; !ok || was != m {
			return fmt.Errorf("the last max HP of %+v is %d (kept %v), the current %d (EV-16)", k, was, ok, m)
		}
		return nil
	}
	for i := range g.Players {
		p := PlayerID(i)
		if err := same(hpKey{p: p}, g.def(g.Players[i].Character).HP+g.hpBonus(hs, StatPlayerHP, p, 0)); err != nil {
			return err
		}
	}
	for _, id := range in {
		if _, ok := g.characterOf(id); ok || g.def(id).HP == 0 {
			continue
		}
		m := g.def(id).HP
		if g.Object(id).Role == RoleMonster {
			m += g.hpBonus(hs, StatMonsterHP, NoPlayer, id)
		}
		if err := same(hpKey{id: id}, m); err != nil {
			return err
		}
	}
	if len(g.maxHP) != n {
		return fmt.Errorf("the last max HP keeps %d entries, %d have HP now (EV-16)", len(g.maxHP), n)
	}
	return nil
}

// hpStatic is a static in play and its object: checkMaxHP lists the
// ones that change a max HP (hpStatics), a view all (staticsInPlay).
type hpStatic struct {
	src ObjectID
	s   *Static
}

// hpStatics appends to buf the HP statics of the cards in play, in,
// in the order eachPart visits them.
func (g *Game) hpStatics(in []ObjectID, buf []hpStatic) []hpStatic {
	for _, id := range in {
		g.eachFace(id, func(face CardRef) {
			d, ok := g.cards.find(face)
			if !ok {
				return
			}
			for i := range d.Statics {
				if st := d.Statics[i].Stat; st == StatPlayerHP || st == StatMonsterHP {
					buf = append(buf, hpStatic{src: id, s: &d.Statics[i]})
				}
			}
		})
	}
	return buf
}

// hpBonus is bonus(stat, p, subject) for an HP stat, from the statics
// hs listed by hpStatics: the same boosts and statics, in one pass.
func (g *Game) hpBonus(hs []hpStatic, stat Stat, p PlayerID, subject ObjectID) int {
	total := 0
	for _, b := range g.Boosts {
		if b.Stat == stat && ((b.Object != 0 && b.Object == subject) || (b.Object == 0 && subject == 0 && b.Player == p)) {
			total += b.Amount
		}
	}
	for _, h := range hs {
		if h.s.Stat == stat && h.s.Applies(g, h.src, p, subject) {
			total += h.s.amount(g, h.src)
		}
	}
	return total
}

// Evasion is the dice check to hit a monster, between 1 and 6 (R-ATK-18).
func (g *Game) Evasion(id ObjectID) int {
	if p, ok := g.characterOf(id); ok {
		dc, _ := g.PlayerAttackDC(p)
		return min(max(dc, 1), 6)
	}
	dc := g.def(id).DC + g.monsterBonus(StatMonsterDC, id)
	if g.Attack.On && g.Attack.Target == id {
		dc += g.bonus(StatAttackedDC, g.Turn.Active, 0) // "monsters you attack have -1 DC"
	}
	return min(max(dc, 1), 6)
}

// PlayerATK is a player's attack (R-CARD-25).
func (g *Game) PlayerATK(p PlayerID) int {
	return max(g.def(g.Players[p].Character).ATK+g.bonus(StatPlayerATK, p, 0), 0)
}

// MonsterATK is a monster's attack.
func (g *Game) MonsterATK(id ObjectID) int {
	if p, ok := g.characterOf(id); ok {
		return g.PlayerATK(p)
	}
	if set := g.Object(id).ATKSet(); set > 0 {
		return set - 1
	}
	return max(g.def(id).ATK+g.monsterBonus(StatMonsterATK, id), 0)
}

// declareAttack: priority passes before a target is chosen (R-ATK-02).
func (g *Game) declareAttack(p PlayerID) {
	g.Turn.AttackNow = false // the attack owed at once is made (Q-62)
	g.spendAttack()
	if tax := g.bonus(StatAttackTax, p, 0); tax > 0 {
		for _, q := range g.turnOrderFrom(p)[1:] {
			g.GiveCents(p, q, tax) // Tax for the Mighty
		}
	}
	g.Attack = AttackState{On: true}
	g.emit(Event{Kind: EvAttackDeclared, Player: p})
	g.openWindow(p)
}

// DuringAttack reports whether an attack is going on: declared, and its
// target chosen, a monster deck attack's too (R-ATK-02, R-ATK-08). The
// window after the declaration, before the target, comes before the
// attack begins, so it is not "during an attack" (S-YUG 2023-03-27;
// Q-98, 19.300). The attack still exists there: "cancel an attack" may
// act on it (AttackFor, R-ATK-04).
func (g *Game) DuringAttack() bool {
	return g.Attack.On && (g.Attack.Started || g.Attack.Deck)
}

// spendAttack uses one of the turn's attacks on a declaration (R-TURN-07):
// a regular one first, then a bonus one.
func (g *Game) spendAttack() {
	if g.Turn.MustAttacks > 0 {
		g.Turn.MustAttacks--
	}
	if g.Turn.DeckAttacks > 0 && g.attacksLeft() <= g.Turn.DeckAttacks {
		// Only deck attacks are left: this one is on the monster deck.
		g.Turn.DeckAttacks--
		g.Turn.MustAttackDeck++
	}
	if g.Turn.Attacks > 0 {
		g.Turn.Attacks--
	} else {
		g.Turn.BonusAttacksUsed++
	}
}

// askAttackTarget offers the monsters in play and the monster deck.
// While a random attack is owed (MustAttackRandom, Q-31), the attack
// goes to one of its monsters at random; with another forced attack the
// attacker picks which comes first, the random one as the last option.
func (g *Game) askAttackTarget() {
	if m := g.manualTargets(); len(m) > 0 {
		// Monster Manual comes before every other forced attack (Q-76).
		g.ask(Choice{Purpose: ChooseAttackTarget, Player: g.Turn.Active, Rule: "R-ATK-03", Objects: m}, g.targetLabels(m))
		return
	}
	random := g.randomAttackTargets()
	if g.Turn.MustAttackDeck > 0 {
		g.Turn.MustAttackDeck--
		c := Choice{Purpose: ChooseAttackTarget, Player: g.Turn.Active, Rule: "R-ATK-02", Deck: true}
		labels := []Msg{DeckOption(MonsterDeck)}
		if len(random) > 0 {
			c.Random, labels = true, append(labels, askAttackRandom.Msg())
		}
		g.ask(c, labels)
		return
	}
	if owed := g.owedTargets(); len(owed) > 0 {
		c := Choice{Purpose: ChooseAttackTarget, Player: g.Turn.Active, Rule: "R-ATK-02", Objects: owed}
		labels := g.targetLabels(owed)
		if len(random) > 0 && !slices.ContainsFunc(owed, func(id ObjectID) bool { return contains(random, id) }) {
			c.Random, labels = true, append(labels, askAttackRandom.Msg())
		}
		g.ask(c, labels)
		return
	}
	if len(random) > 0 {
		g.attackRandom(random) // no deck attack while it is owed (Q-31)
		return
	}
	targets := g.attackTargets()
	labels := append(g.targetLabels(targets), DeckOption(MonsterDeck))
	g.ask(Choice{Purpose: ChooseAttackTarget, Player: g.Turn.Active, Rule: "R-ATK-02", Objects: targets, Deck: true}, labels)
}

// attackTargets lists what the active player may attack besides the
// monster deck: monsters, attackable items and rooms (R-MECH-04), and
// players an effect lets them attack (R-ATK-20).
func (g *Game) attackTargets() []ObjectID {
	var out []ObjectID
	for _, id := range g.MonstersInPlay() { // final bosses and minions too (R-CHAL-03, R-CHAL-07)
		if g.CanBeAttacked(id) {
			out = append(out, id)
		}
	}
	for _, pl := range g.Players {
		for _, id := range pl.InPlay {
			if g.Object(id).Role == RoleItem && g.def(id).Attackable {
				out = append(out, id)
			}
		}
	}
	for _, s := range g.Rooms {
		// Only a room card is attackable as a room; "this item can be
		// attacked" is no room's (S-DCR #169, 19.274).
		if top, ok := s.TopOf(); ok && g.def(top).Attackable && g.def(top).Kind == RoomCard {
			out = append(out, top)
		}
	}
	for _, p := range g.turnOrderFrom(g.Turn.Active)[1:] {
		if _, ok := g.PlayerAttackDC(p); ok {
			out = append(out, g.Players[p].Character)
		}
	}
	// The active player attacks themselves only when a duty names them:
	// Lust for Blood! may choose yourself (S-DCR #111, Q-73).
	me := g.Players[g.Turn.Active].Character
	if _, ok := g.PlayerAttackDC(g.Turn.Active); ok && slices.Contains(g.Turn.owedCards(), g.Object(me).Card) {
		out = append(out, me)
	}
	return out
}

// targetLabels names attack targets: a card, or a player.
func (g *Game) targetLabels(ids []ObjectID) []Msg {
	out := g.Labels(ids)
	for i, id := range ids {
		if p, ok := g.characterOf(id); ok {
			out[i] = PlayerOption(p)
		}
	}
	return out
}

// attackDeck reveals the top monster card; the attacker picks its slot
// (R-ATK-08).
func (g *Game) attackDeck() {
	g.Turn.DeckAttacksMade++
	id, ok := g.drawTop(MonsterDeck)
	if !ok {
		g.endAttack()
		return
	}
	g.Attack.Revealed, g.Attack.Deck = g.move(id, Zone{Kind: ZoneOutside}, NoPlayer), true
	g.emit(Event{Kind: EvCardRevealed, Player: g.Turn.Active, Object: g.Attack.Revealed, Card: g.Object(g.Attack.Revealed).Card})
	slots := make([]int, len(g.Monsters))
	labels := make([]Msg, len(g.Monsters))
	for i, s := range g.Monsters {
		slots[i] = i
		var card CardRef
		if top, ok := s.TopOf(); ok {
			card = g.Object(top).Card
		}
		labels[i] = SlotOption(i+1, card)
	}
	g.ask(Choice{Purpose: ChooseMonsterSlot, Player: g.Turn.Active, Rule: "R-ATK-08", Slots: slots}, labels)
}

// placeRevealed covers a monster slot with the revealed card (R-ATK-08).
func (g *Game) placeRevealed(slot int) {
	revealed := g.Attack.Revealed
	g.Attack.Revealed = 0
	id := g.coverMonsterSlot(revealed, slot)
	if g.Object(id).Role == RoleEvent {
		// The event's abilities trigger; the attack is over (R-ATK-09).
		g.endAttack()
		g.enterMonsterSlot(id)
		return
	}
	if g.def(id).Unattackable {
		// It stays in the slot; the attack is cancelled (R-ATK-10).
		g.endAttack()
		g.openWindow(g.Turn.Active)
		return
	}
	g.startAttack(id)
}

// startAttack begins attack rolls against a target (R-ATK-11).
func (g *Game) startAttack(target ObjectID) {
	g.Attack.Started, g.Attack.Target = true, target
	// Sibling Rivalry may answer the declaration: its helpers join once
	// the target is chosen (S-YUG).
	g.AddAttackHelpers(g.Turn.NextHelpers...)
	g.Attack.Share = append(g.Attack.Share, g.Turn.NextShare...)
	g.Turn.NextHelpers, g.Turn.NextShare = nil, nil
	// The forced attacks on it are made (Krampus; Monster Manual, Q-76);
	// the other duties stay owed (Q-82, 19.298).
	g.Turn.MustAttack, g.Turn.MustAttackMore = meetObject(g.Turn.MustAttack, g.Turn.MustAttackMore, target)
	g.Turn.ManualAttack, g.Turn.ManualMore = meetObject(g.Turn.ManualAttack, g.Turn.ManualMore, target)
	g.Turn.meetCardDuty(g.Object(target).Card) // one duty on one of them (Boss Rush!, 19.241)
	if contains(g.randomAttackTargets(), target) {
		g.Turn.RandomAttackMade = true // Q-31: an attack went to one of them
	}
	g.emit(Event{Kind: EvAttackTarget, Player: g.Turn.Active, Object: target, Card: g.Object(target).Card})
	if g.Object(target).Role == RoleMonster {
		// "At the start of each attack against a monster": a deck attack's
		// monster is in its slot by now; an event or an attack on a player
		// or item has none (Q-53). Its triggers go below the target's own.
		g.emit(Event{Kind: EvAttackStart, Player: g.Turn.Active, Object: target, Card: g.Object(target).Card})
	}
	if len(g.PendingTriggers) > 0 {
		// "When an attack is declared on this" (Pride) resolves first; the
		// first roll comes when the stack is empty again (R-ATK-25, 19.151).
		g.openWindow(g.Turn.Active)
		return
	}
	g.attackRoll()
}

func (g *Game) attackRoll() { g.attackRollBy(g.Turn.Active) }

// attackRollBy pushes an attack roll of p against the attack's target;
// helpers roll too (R-ATK-21).
func (g *Game) attackRollBy(p PlayerID) {
	g.push(g.attackRollItem(p))
}

// attackRollItem is an attack roll of p against the attack's target, not
// thrown yet; situations stack it with a result (12.5).
func (g *Game) attackRollItem(p PlayerID) StackItem {
	return StackItem{
		Kind: StackRoll, Controller: p, Label: eventAttackRoll.Msg(), Attack: true,
		Target: Target{Object: g.Attack.Target},
	}
}

// resolveAttackRoll: hit or miss (R-ATK-12, R-ATK-13).
func (g *Game) resolveAttackRoll(it StackItem) {
	if !g.Attack.Started || it.Target.Object != g.Attack.Target {
		return
	}
	p := it.Controller
	if p == g.Turn.Active {
		g.Turn.AttackRolls++ // e.g. "your first attack roll each turn"
		g.Attack.Queue = g.helpersToRoll()
	}
	g.Attack.LastRoll = it.Roll
	g.Attack.Rolls++
	target := it.Target.Object
	tp, onPlayer := g.characterOf(target)
	// The attacked player's own cards change it below (R-ATK-24).
	mod := !onPlayer
	if it.Roll >= g.Evasion(target) {
		atk := g.PlayerATK(p)
		if mod {
			atk = g.combatMod(target, it.Roll, true, atk)
		}
		atk = g.attackerCombatMod(p, it.Roll, true, atk)
		dt := Target{Object: target}
		if onPlayer {
			atk = g.attackerCombatMod(tp, it.Roll, false, atk) // damage the attacked player takes
			dt = Target{Player: tp, IsPlayer: true}
		}
		if atk > 0 {
			g.push(StackItem{
				Kind: StackDamage, Controller: p, Source: g.Players[p].Character, Amount: atk, Label: eventCombatDamage.Msg(), Attack: true,
				Target: dt,
			})
		}
		return
	}
	// Nobody deals 0 damage (R-MECH-20).
	atk := g.MonsterATK(target)
	if mod {
		atk = g.combatMod(target, it.Roll, false, atk)
	}
	ctrl := NoPlayer
	if onPlayer {
		atk = g.attackerCombatMod(tp, it.Roll, true, atk) // damage the attacked player deals
		ctrl = tp
	}
	atk = g.attackerCombatMod(p, it.Roll, false, atk)
	if atk > 0 {
		g.push(StackItem{
			Kind: StackDamage, Controller: ctrl, Source: target, Amount: atk,
			Label: eventCombatDamage.Msg(), Attack: true, Target: Target{Player: p, IsPlayer: true},
		})
	}
}

// helpersToRoll lists the living helpers, in turn order from the active
// player, who roll after the active player's attack roll (R-ATK-21).
func (g *Game) helpersToRoll() []PlayerID {
	var out []PlayerID
	tp, _ := g.characterOf(g.Attack.Target)
	for _, p := range g.turnOrderFrom(g.Turn.Active)[1:] {
		if slices.Contains(g.Attack.Helpers, p) && !g.Players[p].Dead && p != tp {
			out = append(out, p)
		}
	}
	return out
}

// AddAttackHelpers makes players roll after each attack roll of the
// active player this attack (Team Up, R-ATK-21).
func (g *Game) AddAttackHelpers(ps ...PlayerID) {
	for _, p := range ps {
		if p != g.Turn.Active && !slices.Contains(g.Attack.Helpers, p) {
			g.Attack.Helpers = append(g.Attack.Helpers, p)
		}
	}
}

// HelpNextAttack makes p a helper of the active player's next attack
// this turn; with share p also gains the rewards if the target dies
// (Sibling Rivalry). source is the card that did it, for the view.
func (g *Game) HelpNextAttack(p PlayerID, share bool, source ObjectID) {
	if p == g.Turn.Active {
		return
	}
	g.Players[p].HelpSource = source
	g.Turn.NextHelpers = append(g.Turn.NextHelpers, p)
	if share {
		g.Turn.NextShare = append(g.Turn.NextShare, p)
	}
}

// continueAttack runs between attack rolls: the attack goes on until one
// side dies or has 0 HP (R-ATK-14).
func (g *Game) continueAttack() {
	t := g.Attack.Target
	if g.Attack.StopAfter || g.PlayerHP(g.Turn.Active) == 0 || g.Object(t).Zone.Kind != ZoneInPlay || g.HP(t) == 0 {
		g.endAttack()
		g.openWindow(g.Turn.Active)
		return
	}
	for len(g.Attack.Queue) > 0 {
		p := g.Attack.Queue[0]
		g.Attack.Queue = g.Attack.Queue[1:]
		if !g.Players[p].Dead && g.PlayerHP(p) > 0 { // R-ATK-16
			g.attackRollBy(p)
			return
		}
	}
	g.attackRoll()
}

// endAttack ends the attack and removes its unresolved rolls and combat
// damage from the stack (R-ATK-15).
func (g *Game) endAttack() {
	if !g.Attack.On {
		return
	}
	g.Attack = AttackState{}
	kept := g.Stack[:0]
	for _, it := range g.Stack {
		if !it.Attack {
			kept = append(kept, it)
		}
	}
	g.Stack = kept
	g.emit(Event{Kind: EvAttackEnded, Player: g.Turn.Active})
}

// resolveDamage applies the damage's replacements (damage_order.go),
// then marks what is left.
func (g *Game) resolveDamage(it StackItem) {
	g.replaceDamage(PendingDamage{Item: it})
}

// markDamage marks damage; an object at 0 HP gets its death on the
// stack (R-MECH-15, R-MECH-16, R-DEATH-01).
func (g *Game) markDamage(it StackItem) {
	if it.Target.IsPlayer {
		p := it.Target.Player
		hp := g.PlayerHP(p)
		if hp == 0 || g.Players[p].Dead {
			// The player still takes the damage: nothing is marked and they
			// can't die again, but "when you take damage" triggers (R-MECH-51).
			g.Players[p].TimesDamaged++
			g.emit(Event{Kind: EvDamaged, Player: p, Amount: it.Amount, Source: it.Source})
			return
		}
		n := min(it.Amount, hp) // marked; the event has all of it (Q-70)
		g.Players[p].Damage += n
		g.Players[p].TimesDamaged++
		e := Event{Kind: EvDamaged, Player: p, Amount: it.Amount, Source: it.Source, By: int(it.Controller) + 1}
		if it.Attack {
			e.Text = "combat"
		}
		g.emit(e)
		if g.PlayerHP(p) == 0 {
			g.Players[p].KilledBy = int(it.Controller) + 1
			g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Player: p, IsPlayer: true}})
		}
		return
	}
	id := it.Target.Object
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || g.HP(id) == 0 {
		return
	}
	if g.guarded(id) {
		// "This can't take damage" (R-KRAMPUS-11).
		g.emit(Event{Kind: EvPrevented, Player: NoPlayer, Object: id, Amount: it.Amount, Source: id})
		return
	}
	taken := g.armored(id, it.Amount, it.Attack) // R-CHAL-05
	n := min(taken, g.HP(id))                    // marked; the event has all of it (Q-70)
	x := o.Extra()
	x.Damage += n
	x.HitsThisTurn++
	if g.HP(id) == 0 {
		x.KilledBy = int(it.Controller) + 1
		if it.Attack {
			x.KilledOn = g.Attack.LastRoll
		}
	}
	e := Event{Kind: EvDamaged, Player: NoPlayer, Object: id, Card: o.Card, Amount: taken, Source: it.Source, By: int(it.Controller) + 1}
	if it.Attack {
		e.Text = "combat" // dealt by the active player's attack
	}
	g.emit(e)
	if g.HP(id) == 0 && !g.Eternal(id) { // R-DEATH-03
		g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Object: id}})
	}
}

// shieldStops reports whether the shield that shield would use on n
// damage to t prevents all of it.
func (g *Game) shieldStops(t Target, n int) bool {
	for _, s := range g.Shields {
		st := s.Target
		if st.IsPlayer != t.IsPlayer || (t.IsPlayer && st.Player != t.Player) || (!t.IsPlayer && st.Object != t.Object) {
			continue
		}
		return s.Cap == 0 && (s.Amount == 0 || s.Amount >= n)
	}
	return false
}

// shield uses the first shield that protects t against n damage and
// returns the damage left (R-MECH-46).
func (g *Game) shield(t Target, n int) int {
	for i, s := range g.Shields {
		st := s.Target
		if st.IsPlayer != t.IsPlayer || (t.IsPlayer && st.Player != t.Player) || (!t.IsPlayer && st.Object != t.Object) {
			continue
		}
		g.Shields = append(g.Shields[:i:i], g.Shields[i+1:]...)
		prevented := n
		switch {
		case s.Cap > 0:
			prevented = max(n-s.Cap, 0)
		case s.Amount > 0:
			prevented = min(n, s.Amount)
			if s.Pool && s.Amount > prevented {
				// The rest waits for the next hit (Q-58).
				s.Amount -= prevented
				g.Shields = slices.Insert(g.Shields, i, s)
			}
		}
		g.emit(Event{Kind: EvPrevented, Player: t.Player, Object: t.Object, Amount: prevented, Source: s.Source})
		return n - prevented
	}
	return n
}

// resolveDeath: the object or player dies (R-DEATH-02).
func (g *Game) resolveDeath(it StackItem) {
	if it.Target.IsPlayer {
		if !g.Players[it.Target.Player].Dead {
			g.playerDeath(it.Target.Player)
		}
		return
	}
	if g.Object(it.Target.Object).Zone.Kind == ZoneInPlay {
		g.monsterDeath(it.Target.Object)
	}
}

// deathText marks the death event of an item or room that could be
// attacked; a monster's death has none (R-MECH-05).
func (g *Game) deathText(id ObjectID) string {
	switch g.kindOf(id) { //nolint:exhaustive // only these two can be attacked besides monsters
	case TreasureCard:
		return "item"
	case RoomCard:
		return "room"
	}
	return ""
}

// monsterDeath follows the monster death steps (R-DEATH-04 to R-DEATH-10).
// Steps after the first are queued actions: they do not use the stack.
func (g *Game) monsterDeath(id ObjectID) {
	o := g.Object(id)
	card, killedBy := o.Card, o.KilledBy()
	var share []PlayerID
	if g.Attack.Target == id {
		share = g.Attack.Share // Sibling Rivalry: died this attack
		g.endAttack()
	}
	text := g.deathText(id)
	noSpoils := g.noSpoils(id)
	inSlot := o.Zone.Slot == MonsterSlot || o.Zone.Slot == RoomSlot || o.Zone.Slot == FinalBossSlot || o.Zone.Slot == MinionSlot
	var z Zone
	if inSlot && o.Controller == NoPlayer {
		z = g.takeFromSlot(id)
	} else if o.Controller != NoPlayer {
		// An attackable item: it is destroyed (R-MECH-05).
		g.Players[o.Controller].InPlay = remove(g.Players[o.Controller].InPlay, id)
		inSlot = false
	}
	holding := g.move(id, Zone{Kind: ZoneOutside}, NoPlayer) // R-DEATH-04
	g.moveRewardChanges(id, holding)
	h := g.Object(holding)
	h.NoSpoils = noSpoils
	if killedBy != 0 || share != nil {
		x := h.Extra()
		x.KilledBy, x.ShareRewards = killedBy, share
	}
	before := len(g.PendingTriggers)
	kind := EvDied
	if text != "" {
		kind = EvObjectDied
	} else {
		g.Turn.MonsterDied = true // R-TURN-12
	}
	g.emit(Event{Kind: kind, Player: NoPlayer, Object: holding, Card: card, Prev: id, Text: text, By: killedBy})
	if text == "item" {
		g.emit(Event{Kind: EvDestroyed, Player: o.Controller, Object: holding, Card: card, Prev: id})
	}
	triggered := len(g.PendingTriggers) > before
	if inSlot {
		// The card below was covered when this died: it misses the death (R-ZONE-11).
		g.uncover(z)
	}
	if triggered {
		// "When this dies" triggers resolve before the rewards (R-DEATH-05).
		g.push(StackItem{Kind: StackDeathStep, Controller: NoPlayer, Label: eventRewards.Msg(), Target: Target{Object: holding}, Amount: stepRewards})
		return
	}
	g.rewardsStep(holding)
}

// The monster death steps that can wait under triggers on the stack.
const (
	stepRewards      = 1 // R-DEATH-06
	stepSoul         = 2 // R-DEATH-08, R-DEATH-09
	stepRewardsGiven = 3 // R-DEATH-07: every reward, roll rewards included, is given
)

// rewardsStep gives the active player the rewards (R-DEATH-06); then
// "after rewards" triggers trigger (R-DEATH-07).
func (g *Game) rewardsStep(holding ObjectID) {
	if g.Object(holding).NoSpoils {
		g.soulStep(holding) // no rewards (R-KRAMPUS-14)
		return
	}
	active := g.receiver(holding)
	// Each doubling doubles again: two make ×4 (S-DCR #146, Q-63).
	doublings := g.bonus(StatDoubleRewards, NoPlayer, 0)
	if g.Object(holding).DoubleRewards {
		doublings++ // Dinga
	}
	times := 1 << min(max(doublings, 0), 8)
	// A roll reward waits for its throw on the stack. The steps after the
	// rewards wait under it, so no refill runs before the roll (19.104).
	rolls := false
	rewards := g.Rewards(holding) // this turn's changes too (Q-48)
	for _, r := range rewards {
		rolls = rolls || r.Roll
	}
	if rolls {
		g.push(StackItem{Kind: StackDeathStep, Controller: NoPlayer, Label: eventRewards.Msg(), Target: Target{Object: holding}, Amount: stepRewardsGiven})
	}
	for _, r := range rewards {
		if r.Roll {
			g.push(StackItem{Kind: StackRoll, Controller: active, Source: holding, Label: eventRewardRoll.Msg(), Reward: int(r.Kind) + 1, Amount: times})
			continue
		}
		g.enqueue(Action{Kind: r.action(), Player: active, Amount: r.Amount * times, Reward: true})
	}
	for _, p := range g.Object(holding).ShareRewards() {
		// Sibling Rivalry: the helper gains the rewards too.
		for _, r := range rewards {
			if !r.Roll {
				g.enqueue(Action{Kind: r.action(), Player: p, Amount: r.Amount * times, Reward: true})
			}
		}
	}
	if !rolls {
		g.enqueue(Action{Kind: ActRewardsDone, Player: active, Object: holding})
	}
}

// rewardsGiven runs once the rewards are all given: "after rewards"
// triggers trigger (R-DEATH-07); then the soul or discard step.
func (g *Game) rewardsGiven(p PlayerID, holding ObjectID) {
	before := len(g.PendingTriggers)
	g.emit(Event{Kind: EvRewardsGained, Player: p, Object: holding, Card: g.Object(holding).Card, Prev: holding})
	if len(g.PendingTriggers) > before {
		g.push(StackItem{Kind: StackDeathStep, Controller: NoPlayer, Label: eventSoul.Msg(), Target: Target{Object: holding}, Amount: stepSoul})
	} else {
		g.soulStep(holding)
	}
}

// receiver gets a dead card's rewards: the active player (R-CARD-13), or
// its killer for "The player who kills this gains its rewards" (Ultra
// Greed). The soul is not a reward: soulStep gives it to the active
// player (S-OFF Monster Death steps 3 and 5, S-DCR #177, Q-88, 19.299).
func (g *Game) receiver(holding ObjectID) PlayerID {
	if k := g.Object(holding).Killer(); g.def(holding).RewardsToKiller && k != NoPlayer {
		return k
	}
	return g.Turn.Active
}

// soulStep makes the dead monster a soul of the active player or puts it
// into discard, unless an effect moved it already; slots refill
// (R-DEATH-08, R-DEATH-09).
func (g *Game) soulStep(holding ObjectID) {
	if g.Object(holding).Zone.Kind == ZoneOutside {
		if g.def(holding).Soul > 0 && !g.Object(holding).NoSpoils {
			// The active player, even when the killer gains the rewards
			// (R-DEATH-08, S-DCR #177, Q-88, 19.299).
			g.enqueue(Action{Kind: ActBecomeSoul, Player: g.Turn.Active, Object: holding})
		} else {
			g.enqueue(Action{Kind: ActDiscardObject, Player: NoPlayer, Object: holding})
		}
	}
	g.enqueue(Action{Kind: ActRefillSlots, Player: NoPlayer})
}

// playerDeath follows the player death steps (R-DEATH-12 to R-DEATH-16).
func (g *Game) playerDeath(p PlayerID) {
	g.Players[p].Dead = true // R-DEATH-17
	defer g.dropCurses(p)
	g.emit(Event{Kind: EvDied, Player: p, Object: g.Players[p].Character, Card: g.Object(g.Players[p].Character).Card, By: g.Players[p].KilledBy})
	if p == g.Turn.Active {
		g.endAttack() // R-DEATH-12
		// The declared purchase stops too: no item is chosen (R-DEATH-12,
		// S-DCR #138, 19.271).
		g.Purchase = PurchaseState{}
		g.Turn.DeathEnd = true
	}
	if tp, ok := g.AttackedPlayer(); ok && tp == p {
		g.endAttack() // killing the attacked player ends the attack (R-ATK-20)
	}
	if n := len(g.PendingTriggers); n > 0 && g.triggeredBy(EvDied, p) {
		// "When a player dies" triggers resolve first: the penalty waits
		// under them on the stack (R-DEATH-13).
		g.push(StackItem{Kind: StackPenalty, Controller: NoPlayer, Label: eventDeathPenalty.Msg(), Target: Target{Player: p, IsPlayer: true}})
		return
	}
	g.payPenalty(p)
}

// triggeredBy reports whether a waiting trigger came from this player's
// death event.
func (g *Game) triggeredBy(kind EventKind, p PlayerID) bool {
	for _, t := range g.PendingTriggers {
		if t.On == kind && t.EventPlayer == p {
			return true
		}
	}
	return false
}

// payPenalty queues the death penalty (R-DEATH-14); "after paying
// penalties" triggers look at the event that follows it.
func (g *Game) payPenalty(p PlayerID) {
	g.enqueue(
		Action{Kind: ActPenaltyItem, Player: p},
		Action{Kind: ActPenaltyLoot, Player: p},
		g.penaltyCents(p),
		Action{Kind: ActDeactivateTaps, Player: p},
		Action{Kind: ActPenaltyDone, Player: p},
	)
}

// removeFromSlot takes an object off the top of its slot; the card below,
// if any, enters play again as a new object (R-ZONE-11).
func (g *Game) removeFromSlot(id ObjectID) {
	g.uncover(g.takeFromSlot(id))
}

// takeFromSlot takes an object off the top of its slot and returns the
// slot's zone; the card below stays covered until uncover. A minion
// slot left empty is removed (R-CHAL-11); a final boss slot stays.
func (g *Game) takeFromSlot(id ObjectID) Zone {
	z := g.Object(id).Zone
	slot := g.slotAt(z)
	slot.Cards = remove(slot.Cards, id)
	if z.Slot == MinionSlot && len(slot.Cards) == 0 {
		g.dropMinionSlot(z.Index)
	}
	return z
}

// uncover puts the covered card on top of the slot at z into play; its
// card_revealed names the covered object as Prev (19.72). Final boss
// and minion slots cover nothing (R-CHAL-04, R-CHAL-11).
func (g *Game) uncover(z Zone) {
	if z.Slot == FinalBossSlot || z.Slot == MinionSlot {
		return
	}
	slot := g.slotAt(z)
	if below, ok := slot.TopOf(); ok && g.Object(below).Zone.Kind == ZoneCovered {
		slot.Cards = slot.Cards[:len(slot.Cards)-1]
		g.putInSlotFrom(below, z.Slot, z.Index, below, 0, "")
	}
}

func (g *Game) slotAt(z Zone) *Slot {
	switch z.Slot {
	case ShopSlot:
		return &g.Shop[z.Index]
	case MonsterSlot:
		return &g.Monsters[z.Index]
	case FinalBossSlot:
		return &g.Bosses[z.Index]
	case MinionSlot:
		return &g.Minions[z.Index]
	default:
		return &g.Rooms[z.Index]
	}
}

// destroyItem destroys an item a player controls (R-MECH-23). It goes to
// the discard of its own deck: a trinket is a loot card.
func (g *Game) destroyItem(p PlayerID, id ObjectID) { g.DestroyObject(p, id) }

// refillSlots fills empty slots from their decks (R-SHOP-06); events met
// while refilling monster slots are resolved until a monster sits there
// (R-SHOP-08).
func (g *Game) refillSlots() {
	for i := range g.Shop {
		if len(g.Shop[i].Cards) == 0 {
			if id, ok := g.drawTop(TreasureDeck); ok {
				g.putInSlot(id, ShopSlot, i)
			}
		}
	}
	for i := range g.Rooms {
		if len(g.Rooms[i].Cards) == 0 {
			if id, ok := g.drawTop(RoomDeck); ok {
				g.putInSlot(id, RoomSlot, i)
			}
		}
	}
	for i := range g.Monsters {
		for tries := 0; len(g.Monsters[i].Cards) == 0 && tries < 100; tries++ {
			id, ok := g.drawTop(MonsterDeck)
			if !ok {
				break
			}
			if g.def(id).Indomitable {
				g.putInSlot(id, MonsterSlot, g.newMonsterSlot()) // R-ABIL-23; slot i still needs a card
				continue
			}
			nid := g.putInSlot(id, MonsterSlot, i)
			if g.Object(nid).Role == RoleEvent {
				g.enterMonsterSlot(nid) // it stays until its abilities are done
				break
			}
		}
	}
}

// d6 draws a die's value when it is thrown; tests may force results.
func (g *Game) d6() int {
	if len(g.forcedRolls) > 0 {
		r := g.forcedRolls[0]
		g.forcedRolls = g.forcedRolls[1:]
		return r
	}
	return g.RNG.D6()
}

// attacksLeft is how many attacks the active player may still declare.
func (g *Game) attacksLeft() int {
	return g.Turn.Attacks + max(g.bonus(StatAttacks, g.Turn.Active, 0)-g.Turn.BonusAttacksUsed, 0)
}

// shadowOf is the first other player, in turn order from p, whose card
// takes p's death penalty (Shadow), or NoPlayer.
func (g *Game) shadowOf(p PlayerID) PlayerID {
	for _, q := range g.turnOrderFrom(p)[1:] {
		for _, id := range g.Players[q].InPlay {
			if g.Object(id).Role == RoleItem && g.def(id).TakesPenalties {
				return q
			}
		}
	}
	return NoPlayer
}

// penaltyCents is the penalty's 1¢: lost, or gained by a Shadow. The
// Shadow's player gains it, so "gain ¢" replacements apply (S-DCR #97,
// Q-74).
func (g *Game) penaltyCents(p PlayerID) Action {
	if s := g.shadowOf(p); s != NoPlayer && !g.protectedFromLoss(p) {
		return Action{Kind: ActStealCents, Player: s, From: p, Amount: 1, Penalty: true}
	}
	return Action{Kind: ActLoseCents, Player: p, Amount: 1, Penalty: true}
}

// Def returns the card definition an object acts as.
func (g *Game) Def(id ObjectID) CardDef { return *g.def(id) }

// attackerCombatMod applies the CombatMod of the attacker's character and
// items: "You take no combat damage on attack rolls of 1" (Infamy).
func (g *Game) attackerCombatMod(p PlayerID, roll int, hit bool, n int) int {
	ids := append([]ObjectID{g.Players[p].Character}, g.Players[p].InPlay...)
	for _, id := range ids {
		if o := g.Object(id); o.Role == RoleSoul {
			continue
		}
		n = g.combatMod(id, roll, hit, n)
	}
	return n
}

// combatMod applies the CombatMod of every face of id: its card's, then
// those of cards whose abilities it gained (R-ABIL-38, Q-47).
func (g *Game) combatMod(id ObjectID, roll int, hit bool, n int) int {
	for _, face := range g.facesOf(id) {
		if d, ok := g.cards.find(face); ok && d.CombatMod != nil {
			n = d.CombatMod(g, id, roll, hit, n)
		}
	}
	return n
}

// redirector is another player who may choose which monster the active
// player attacks (Mom's Eye Shadow), first in turn order.
func (g *Game) redirector() (PlayerID, bool) {
	for _, p := range g.turnOrderFrom(g.Turn.Active) {
		if p != g.Turn.Active && g.bonus(StatChooseAttack, p, 0) > 0 {
			return p, true
		}
	}
	return NoPlayer, false
}

// askRedirect lets q choose the monster the attack goes to among
// options (redirectOptions); the declared one is the first option.
// Only attacks on a monster, never the deck (S-YUG).
func (g *Game) askRedirect(q PlayerID, options []ObjectID) {
	g.ask(Choice{Purpose: ChooseRedirect, Player: q, Rule: "R-ATK-03", Objects: options, Question: promptRedirect.Msg()}, g.Labels(options))
}

// GivePenaltyItem makes p, if p dies this turn, give player to the item
// they would destroy for the death penalty instead ("they give the active player
// the item they would destroy": Lust for Blood). source is the card
// whose ability says so (ADR 037 item 1.6).
func (g *Game) GivePenaltyItem(p, to PlayerID, source ObjectID) {
	g.Boosts = append(g.Boosts, Boost{Stat: StatPenaltyItemTo, Player: p, Amount: int(to) + 1, Source: source})
}

// penaltyItemTo is who gets p's death-penalty item this turn, or NoPlayer.
func (g *Game) penaltyItemTo(p PlayerID) PlayerID {
	for _, b := range g.Boosts {
		if b.Stat == StatPenaltyItemTo && b.Object == 0 && b.Player == p {
			return PlayerID(b.Amount - 1)
		}
	}
	return NoPlayer
}

// CancelAttackAfterDamage cancels the attack after the current roll's
// combat damage: "after combat damage, cancel the attack" (Turdlings).
func (g *Game) CancelAttackAfterDamage() {
	if g.Attack.Started {
		g.Attack.StopAfter = true
	}
}

// attackTax is what p pays the other players to attack (Tax for the
// Mighty).
func (g *Game) attackTax(p PlayerID) int {
	return g.bonus(StatAttackTax, p, 0) * (len(g.Players) - 1)
}

// canAttack reports whether p could declare an attack now: "must attack
// if able" lets a player who can't attack end the turn (R-ABIL-12).
func (g *Game) canAttack(p PlayerID) bool {
	return g.attacksLeft() > 0 && g.attackTax(p) <= g.Players[p].Cents
}
