package rulesengine

import "slices"

// Card hooks that guard monsters, force an attack at random, or take a
// dead monster's spoils away (ADR 028, Decision 6.4). Pilfering Krampus
// uses them (R-KRAMPUS-11, R-KRAMPUS-13, R-KRAMPUS-14); the engine
// knows no challenge by name.

// askAttackRandom is the option of an owed random attack (Q-31).
var askAttackRandom = NewKey("ask.attack_random")

// CanBeAttacked reports whether id may be an attack's target: it is
// neither "can't be attacked" (Unattackable, gained too: Q-47) nor
// guarded now (Guarded).
func (g *Game) CanBeAttacked(id ObjectID) bool {
	for _, face := range g.facesOf(id) {
		if d, ok := g.cards.find(face); ok && d.Unattackable {
			return false
		}
	}
	return !g.guarded(id)
}

// guarded: id is in play and its Guarded hook holds; it can't be
// attacked or take damage.
func (g *Game) guarded(id ObjectID) bool {
	f := g.def(id).Guarded
	return f != nil && g.Object(id).Zone.Kind == ZoneInPlay && f(g, id)
}

// noSpoils reports whether a card in play takes the rewards and the
// soul of the dying monster away (NoSpoils, R-KRAMPUS-14).
func (g *Game) noSpoils(dying ObjectID) bool {
	for _, id := range g.inPlay() {
		if f := g.def(id).NoSpoils; f != nil && f(g, id, dying) {
			return true
		}
	}
	return false
}

// owedTargets lists what the active player must attack now (R-ATK-03):
// each MustAttack card while it is in play (a covered card is not,
// R-ZONE-10) and can be attacked, and every attack target whose card
// one of the turn's duties names (19.241). Those are named by card, so
// a boss that comes up uncovered as a new object (R-ZONE-01) still
// counts; one in a discard, a deck or souls is no attack target. With
// several owed, the attacker picks (R-ATK-03), as with several duties
// (Q-82, 19.298).
func (g *Game) owedTargets() []ObjectID {
	if m := g.manualTargets(); len(m) > 0 {
		return m // Monster Manual first (Q-76)
	}
	var out []ObjectID
	for _, id := range objectDuties(g.Turn.MustAttack, g.Turn.MustAttackMore) {
		if !contains(out, id) && g.Object(id).Zone.Kind == ZoneInPlay && g.CanBeAttacked(id) {
			out = append(out, id)
		}
	}
	cards := g.Turn.owedCards()
	if len(cards) == 0 {
		return out
	}
	for _, id := range g.attackTargets() {
		if !contains(out, id) && slices.Contains(cards, g.Object(id).Card) {
			out = append(out, id)
		}
	}
	return out
}

// owedView is the owed attack every viewer sees, by the checks that
// refuse the end of the turn (check) and list the attack's targets
// (askAttackTarget). random: the random attack is due (Q-31).
func (g *Game) owedView(random bool) *OwedView {
	t := &g.Turn
	if t.MustAttack == 0 && t.ManualAttack == 0 && t.MustAttacks == 0 && t.MustAttackDeck == 0 &&
		len(t.MustAttackOneOfCards) == 0 && !random {
		return nil
	}
	out := &OwedView{}
	// An attack declared, its target not chosen yet, is the one owed: its
	// cost is paid already.
	aiming := g.Attack.On && !g.Attack.Started && !g.Attack.Deck
	if !aiming && (t.EndDeclared || t.DeathEnd || t.Step > StepAction || !g.canAttack(t.Active)) {
		return out // "if able" (R-ABIL-12)
	}
	out.Left = t.MustAttacks
	if m := g.manualTargets(); len(m) > 0 {
		out.Targets = m // Monster Manual first (Q-76)
		return out
	}
	out.Targets, out.Deck, out.Random = g.owedTargets(), t.MustAttackDeck > 0, random
	return out
}

// randomAttackTargets lists the monsters the active player must attack
// one of at random (MustAttackRandom) that can be attacked now; nil once
// the duty is met this turn (Q-31).
func (g *Game) randomAttackTargets() []ObjectID {
	if g.Turn.RandomAttackMade {
		return nil
	}
	var out []ObjectID
	for _, id := range g.inPlay() {
		f := g.def(id).MustAttackRandom
		if f == nil {
			continue
		}
		for _, t := range f(g, id) {
			if !contains(out, t) && g.Object(t).Zone.Kind == ZoneInPlay && g.CanBeAttacked(t) {
				out = append(out, t)
			}
		}
	}
	return out
}

// randomAttackDue: p is the active player, owes the random attack, and
// is able to attack something other than the monster deck (Q-31): the
// turn can't end.
func (g *Game) randomAttackDue(p PlayerID) bool {
	return p == g.Turn.Active && g.canAttack(p) && g.attacksLeft() > g.Turn.DeckAttacks && len(g.randomAttackTargets()) > 0
}

// attackRandom: the game picks the attack's target among ids at random
// (Q-31); the attacker picks nothing.
func (g *Game) attackRandom(ids []ObjectID) {
	if len(ids) == 0 {
		g.askAttackTarget() // none left to attack: the usual choice
		return
	}
	opts := make([]Msg, len(ids))
	for j, id := range ids {
		opts[j] = CardOption(g.Object(id).Card)
	}
	i := g.randomPick(opts)
	g.emit(Event{Kind: EvRandomPick, Player: g.Turn.Active, Amount: i, Label: opts[i], Object: ids[i]})
	g.attackChosen(ids[i])
}

// attackChosen starts the attack on id, unless another player may
// redirect it first (Mom's Eye Shadow).
func (g *Game) attackChosen(id ObjectID) {
	if q, ok := g.redirector(); ok && g.Object(id).Role == RoleMonster {
		if options := g.redirectOptions(id); len(options) > 1 {
			g.askRedirect(q, options)
			return
		}
	}
	g.startAttack(id)
}

// redirectOptions lists the monsters Mom's Eye Shadow may move the
// attack on declared to, declared first. It can't pick a monster the
// attacker can't attack (S-DCR #110): an owed attack stays among the
// owed targets (R-ATK-03, 19.287), Monster Manual's attack among its
// monsters (Q-76; one use: it stays put), and a random one stays put
// (Q-31). A one-item list: no choice.
func (g *Game) redirectOptions(declared ObjectID) []ObjectID {
	options := []ObjectID{declared}
	if contains(g.randomAttackTargets(), declared) {
		return options
	}
	pool := g.MonstersInPlay()
	if owed := g.owedTargets(); contains(owed, declared) {
		pool = owed
	}
	for _, id := range pool {
		if id != declared && g.Object(id).Role == RoleMonster && g.CanBeAttacked(id) {
			options = append(options, id)
		}
	}
	return options
}

// btoi is 1 for true, 0 for false.
func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// manualTargets are Monster Manual's monsters while the active player
// must still attack them and can (Q-76), or none.
func (g *Game) manualTargets() []ObjectID {
	var out []ObjectID
	for _, id := range objectDuties(g.Turn.ManualAttack, g.Turn.ManualMore) {
		if !contains(out, id) && g.Object(id).Zone.Kind == ZoneInPlay && g.CanBeAttacked(id) {
			out = append(out, id)
		}
	}
	return out
}
