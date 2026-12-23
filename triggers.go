package rulesengine

import "slices"

// AbilityRef names one ability of one card.
type AbilityRef struct {
	Card  CardRef `json:"card"`
	Index int     `json:"index"`
	// Lingering: Index is into the card's Lingering abilities.
	Lingering bool `json:"lingering,omitempty"`
}

// Lingering is a card's ability that lasts till end of turn after an
// effect started it: "Till end of turn, each time …" (Linger).
type Lingering struct {
	Ability    AbilityRef `json:"ability"`
	Source     ObjectID   `json:"source"`
	Controller PlayerID   `json:"controller"`
}

// Trigger says when a triggered ability triggers (R-ABIL-13).
type Trigger struct {
	On    EventKind
	Match func(g *Game, self ObjectID, e Event) bool
	// Numbers are the printed numbers Match reads with g.Num: the 6 of
	// "each time you roll a 6" (ADR 046).
	Numbers []Number
}

// Events used by triggers.
const (
	EvStartOfTurn        EventKind = "start_of_turn"        // start-of-turn triggers (R-TURN-03)
	EvEndOfTurn          EventKind = "end_of_turn"          // end-of-turn triggers (R-TURN-10)
	EvRollResolved       EventKind = "roll_resolved"        // a roll became final (R-DICE-06)
	EvRollRepeated       EventKind = "roll_repeated"        // a player rolled the same result twice in a row (R-DICE-08)
	EvAttackRollRepeated EventKind = "attack_roll_repeated" // two attack rolls in a row with one result (R-DICE-09)
	EvAbilityFizzle      EventKind = "fizzled"              // R-ABIL-06
)

// AtStartOfYourTurn triggers at the start of the controller's turn.
func AtStartOfYourTurn() Trigger {
	return Trigger{On: EvStartOfTurn, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player == g.Object(self).Controller
	}}
}

// AtEndOfYourTurn triggers at the end of the controller's turn.
func AtEndOfYourTurn() Trigger {
	return Trigger{On: EvEndOfTurn, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player == g.Object(self).Controller
	}}
}

// WhenAMonsterDies triggers when any monster dies (R-DEATH-05).
func WhenAMonsterDies() Trigger {
	return Trigger{On: EvDied, Match: func(_ *Game, _ ObjectID, e Event) bool {
		return e.Player == NoPlayer
	}}
}

// OnRollOf triggers when any roll resolves as n (circled number, R-ABIL-16).
func OnRollOf(n int) Trigger {
	return Trigger{On: EvRollResolved, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Amount == g.Num(self, NumRoll, n)
	}, Numbers: []Number{{Kind: NumRoll, Value: n}}}
}

// WhenThisIsDestroyed triggers when this object is destroyed.
func WhenThisIsDestroyed() Trigger {
	return Trigger{On: EvDestroyed, Match: func(_ *Game, self ObjectID, e Event) bool {
		return e.Prev == self
	}}
}

// WhenYouDie triggers when the controller dies, before the penalty
// (R-DEATH-13).
func WhenYouDie() Trigger {
	return Trigger{On: EvDied, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player != NoPlayer && e.Player == g.Object(self).Controller
	}}
}

// WhenThisDies triggers when this monster dies; "when this dies"
// triggers resolve before its rewards (R-DEATH-05). c.Source is the
// monster as it was; c.EventObject is the dead card, until it becomes a
// soul or goes to discard.
func WhenThisDies() Trigger {
	return Trigger{On: EvDied, Match: func(_ *Game, self ObjectID, e Event) bool { return e.Prev == self }}
}

// AfterThisRewards triggers after the active player gained this dead
// monster's rewards (R-DEATH-07).
func AfterThisRewards() Trigger {
	return Trigger{On: EvRewardsGained, Match: func(_ *Game, self ObjectID, e Event) bool {
		return e.Object == self
	}}
}

// WhenAPlayerDies triggers when any player dies, before the penalty
// (R-DEATH-13).
func WhenAPlayerDies() Trigger {
	return Trigger{On: EvDied, Match: func(_ *Game, _ ObjectID, e Event) bool { return e.Player != NoPlayer }}
}

// AfterYourDeathPenalty triggers when the controller has paid the death
// penalty: "each time you die, after paying penalties".
func AfterYourDeathPenalty() Trigger {
	return Trigger{On: EvPenaltyPaid, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player == g.Object(self).Controller
	}}
}

// WhenYouWouldTakeDamage triggers when damage aimed at the controller
// goes on the stack; it resolves before the damage.
func WhenYouWouldTakeDamage() Trigger {
	return Trigger{On: EvDamagePending, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player != NoPlayer && e.Player == g.Object(self).Controller
	}}
}

// WhenYouWouldDie triggers when the controller's death goes on the
// stack; it resolves before the death.
func WhenYouWouldDie() Trigger {
	return Trigger{On: EvDeathPending, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player != NoPlayer && e.Player == g.Object(self).Controller
	}}
}

// WhenARollWouldBe triggers when a player's roll would resolve as n
// (R-DICE-05): "each time a player would roll a 1". c.EventStack is the
// roll; changing it makes it try again. It is for effects that change
// the roll: it may trigger more than once per roll, so a reward uses
// "when you roll" (R-DICE-06), which triggers once.
func WhenARollWouldBe(n int) Trigger {
	return Trigger{On: EvRollWouldResolve, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Amount == g.Num(self, NumRoll, n) && e.Player != NoPlayer
	}, Numbers: []Number{{Kind: NumRoll, Value: n}}}
}

// EvAttackStart means the attack on the monster Object starts, before
// its first roll (AtStartOfAttackOnMonster, Q-53).
const EvAttackStart EventKind = "attack_start"

// AtStartOfAttackOnMonster triggers at the start of each attack against
// a monster, once it has its target and before the first attack roll;
// for a deck attack once the revealed monster is in its slot. An event
// revealed, or an attack on a player or an item, starts none (Q-53).
// c.EventObject is the monster. These triggers go on the stack before
// the others of that moment, so the target's own ("when an attack is
// declared on this") resolve first; the first roll waits for all
// (R-ATK-25).
func AtStartOfAttackOnMonster() Trigger {
	return Trigger{On: EvAttackStart, Match: func(*Game, ObjectID, Event) bool { return true }}
}

// WhenAPlayerTakesDamage triggers each time any player takes damage,
// once per instance, whatever its amount; prevented damage is none
// (R-MECH-51, Q-50). c.EventPlayer is the player, c.EventAmount the
// damage.
func WhenAPlayerTakesDamage() Trigger {
	return Trigger{On: EvDamaged, Match: func(_ *Game, _ ObjectID, e Event) bool {
		return e.Player != NoPlayer && e.Object == 0
	}}
}

// AtStartOfEachTurn triggers as every turn starts, whoever's it is
// (R-TURN-03).
func AtStartOfEachTurn() Trigger {
	return Trigger{On: EvStartOfTurn, Match: func(*Game, ObjectID, Event) bool { return true }}
}

// WhenThisEntersPlay triggers when this object enters play.
func WhenThisEntersPlay() Trigger {
	return Trigger{On: EvEnteredPlay, Match: func(_ *Game, self ObjectID, e Event) bool { return e.Object == self }}
}

// WhenYouTakeDamage triggers each time the controller takes damage.
func WhenYouTakeDamage() Trigger {
	return Trigger{On: EvDamaged, Match: func(g *Game, self ObjectID, e Event) bool {
		return e.Player != NoPlayer && e.Object == 0 && e.Player == g.Object(self).Controller
	}}
}

// PendingTrigger waits to go on the stack (R-ABIL-14).
type PendingTrigger struct {
	Ability    AbilityRef `json:"ability"`
	Source     ObjectID   `json:"source"`
	Controller PlayerID   `json:"controller"`
	// On, EventPlayer and EventAmount describe the event that triggered it.
	On          EventKind `json:"on"`
	EventPlayer PlayerID  `json:"event_player"`
	EventAmount int       `json:"event_amount,omitempty"`
	EventStack  int       `json:"event_stack,omitempty"`
	EventObject ObjectID  `json:"event_object,omitempty"`
	// EventSource is what caused the event, e.g. the monster that dealt damage.
	EventSource ObjectID `json:"event_source,omitempty"`
	// EventBy is the player who dealt the damage, plus 1 (Event.By).
	EventBy int `json:"event_by,omitempty"`
	// RollResult, Mode and Targets: a Roll- ability's result trigger
	// (R-ABIL-24), ordered with the roll's other triggers (R-ABIL-15).
	RollResult int      `json:"roll_result,omitempty"`
	Mode       int      `json:"mode,omitempty"`
	Targets    []Chosen `json:"targets,omitempty"`
}

// collectTriggers finds triggered abilities that match an event. Objects
// in play are checked, plus the object the event moved away (e.Prev), so
// "when this is destroyed" still sees itself.
//
// Most events start nothing: a card is checked only when one of its
// abilities waits for this kind of event (EV-44, triggerKinds), and no
// object is visited when no card at all does.
func (g *Game) collectTriggers(e Event) {
	if g.cards.anyOn[e.Kind] {
		g.collectCardTriggers(e)
	}
	for _, l := range g.Lingering {
		a := g.ability(l.Ability)
		if a.Trigger.On == e.Kind && a.Trigger.Match != nil && a.Trigger.Match(g, l.Source, e) {
			g.PendingTriggers = append(g.PendingTriggers, PendingTrigger{
				Ability: l.Ability, Source: l.Source, Controller: l.Controller,
				On: e.Kind, EventPlayer: e.Player, EventAmount: e.Amount, EventStack: e.StackID, EventObject: e.Object, EventSource: e.Source, EventBy: e.By,
			})
		}
	}
}

// collectCardTriggers is collectTriggers for the cards' own abilities.
func (g *Game) collectCardTriggers(e Event) {
	check := func(id ObjectID) { g.PendingTriggers = g.appendMatches(g.PendingTriggers, id, Triggered, e) }
	g.eachWorking(check)
	if e.Prev != 0 && g.Object(e.Prev).Zone.Kind != ZoneInPlay {
		check(e.Prev)
	}
	if e.Kind == EvGainedSoul && e.Object != 0 && g.kindOf(e.Object) != BonusSoulCard {
		// "When a player gains this soul" (Mom's Heart). A gained bonus
		// soul's own abilities stop (R-CARD-23, 19.144).
		check(e.Object)
	}
	if e.Kind == EvEnteredPlay && e.Object != 0 && slices.Contains(g.ShopItems(), e.Object) {
		// A shop item's "enters play" abilities work in the shop
		// (R-CARD-05, S-YUG).
		check(e.Object)
	}
}

// appendMatches appends id's abilities of kind that e matches, as
// pending triggers, to dst. A face with no ability waiting for e's kind
// is skipped unread (EV-44).
func (g *Game) appendMatches(dst []PendingTrigger, id ObjectID, kind AbilityKind, e Event) []PendingTrigger {
	g.eachFace(id, func(face CardRef) {
		i, ok := g.cards.byRef[face]
		if !ok || !slices.Contains(g.cards.on[i], e.Kind) {
			return
		}
		for j := range g.cards.defs[i].Abilities {
			a := &g.cards.defs[i].Abilities[j]
			if a.Kind == kind && a.Trigger.On == e.Kind && a.Trigger.Match != nil && a.Trigger.Match(g, id, e) {
				dst = append(dst, PendingTrigger{
					Ability: AbilityRef{Card: face, Index: j}, Source: id, Controller: g.abilityController(id),
					On: e.Kind, EventPlayer: e.Player, EventAmount: e.Amount, EventStack: e.StackID, EventObject: e.Object, EventSource: e.Source, EventBy: e.By,
				})
			}
		}
	})
	return dst
}

// triggerKinds indexes the cards' abilities by the event they wait for
// (EV-44): on[i] lists the kinds of defs[i]'s triggered and "as"
// abilities, each once; anyOn holds every kind of any card. Lingering
// abilities are not in it: collectTriggers reads them apart.
func triggerKinds(defs []CardDef) (on [][]EventKind, anyOn map[EventKind]bool) {
	on, anyOn = make([][]EventKind, len(defs)), map[EventKind]bool{}
	for i := range defs {
		for _, a := range defs[i].Abilities {
			if a.Trigger.Match != nil && !slices.Contains(on[i], a.Trigger.On) {
				on[i] = append(on[i], a.Trigger.On)
				anyOn[a.Trigger.On] = true
			}
		}
	}
	return on, anyOn
}

// eachWorking calls f for each object whose abilities work now: those
// in play, and the active bonus souls outside the game (R-ZONE-14).
func (g *Game) eachWorking(f func(ObjectID)) {
	g.eachInPlay(f)
	for _, id := range g.BonusSouls {
		if g.Object(id).Zone.Kind == ZoneOutside {
			f(id)
		}
	}
}

// doAsAbilities does the "as" abilities of the turn moment e at once:
// no stack, no priority, no response (R-ABIL-41, S-DCR #55). Their
// questions are queued; the game's go first, then each player's in
// turn order from the active player (as R-ABIL-15), without asking.
// It reports whether any happened.
func (g *Game) doAsAbilities(e Event) bool {
	if !g.cards.anyOn[e.Kind] {
		return false // no card has an ability for this moment (EV-44)
	}
	var found []PendingTrigger
	g.eachWorking(func(id ObjectID) { found = g.appendMatches(found, id, AsAbility, e) })
	if len(found) == 0 {
		return false
	}
	order := []PlayerID{NoPlayer}
	p := g.Turn.Active
	for range g.Players {
		order = append(order, p)
		p = g.next(p)
	}
	for _, c := range order {
		for _, t := range found {
			if t.Controller == c {
				g.doAs(t)
			}
		}
	}
	return true
}

// doAs applies an "as" ability's effects as if it resolved, without the
// stack; an Ask among them asks through the queue as usual.
func (g *Game) doAs(t PendingTrigger) {
	it := triggerItem(t)
	for i, e := range g.effectsOf(it.Source, it.Ability, 0, 0) {
		_, direct := e.(askEffect)
		e.apply(&Ctx{
			G: g, Controller: it.Controller, Source: it.Source,
			EventPlayer: it.EventPlayer, EventAmount: it.EventAmount, EventStack: it.EventStack, EventObject: it.EventObject, EventSource: it.EventSource, EventBy: it.EventBy,
			ref: it.Ability, effect: i, direct: direct,
		})
	}
}

// placeNextTrigger puts waiting triggers on the stack in rule order: the
// game's first (ordered by the active player), then each player's in turn
// order from the active player; a player with several orders them
// (R-ABIL-15). The engine asks whenever there is an order to choose.
func (g *Game) placeNextTrigger() {
	group := g.nextTriggerGroup()
	if len(group) == 1 {
		g.pushTrigger(group[0])
		return
	}
	chooser := g.PendingTriggers[group[0]].Controller
	if chooser == NoPlayer {
		chooser = g.Turn.Active
	}
	labels := make([]Msg, len(group))
	for i, gi := range group {
		labels[i] = g.abilityOption(g.PendingTriggers[gi].Ability)
	}
	g.ask(Choice{Purpose: ChooseTriggerOrder, Player: chooser, Rule: "R-ABIL-15", Indexes: group}, labels)
}

// nextTriggerGroup returns the indexes of the triggers that go next.
// Attack-start triggers go first, so they resolve after the target's
// own triggers of the same moment (Q-53).
func (g *Game) nextTriggerGroup() []int {
	order := []PlayerID{NoPlayer}
	p := g.Turn.Active
	for range g.Players {
		order = append(order, p)
		p = g.next(p)
	}
	for _, first := range []bool{true, false} {
		for _, c := range order {
			var group []int
			for i, t := range g.PendingTriggers {
				if t.Controller == c && (!first || t.On == EvAttackStart) {
					group = append(group, i)
				}
			}
			if len(group) > 0 {
				return group
			}
		}
	}
	return nil
}

func (g *Game) pushTrigger(i int) {
	t := g.PendingTriggers[i]
	g.PendingTriggers = append(g.PendingTriggers[:i:i], g.PendingTriggers[i+1:]...)
	if ab := g.ability(t.Ability); ab.ChooseOnStack != nil && len(ab.Effects) > 0 {
		if e, ok := ab.Effects[0].(askEffect); ok {
			g.askOnPush(e, triggerItem(t)) // targets first (R-ABIL-05, Q-75)
			return
		}
	}
	g.push(triggerItem(t))
}

// triggerItem is the stack item of a triggered ability; situations
// build their stacked triggers with it too (12.5).
func triggerItem(t PendingTrigger) StackItem {
	it := StackItem{
		Kind: StackTrigger, Controller: t.Controller, Source: t.Source, Card: t.Ability.Card,
		Ability:     t.Ability,
		EventPlayer: t.EventPlayer, EventAmount: t.EventAmount, EventStack: t.EventStack, EventObject: t.EventObject, EventSource: t.EventSource, EventBy: t.EventBy,
	}
	if t.On == EvRollWouldResolve {
		it.Checked = t.EventAmount + 1 // R-DICE-07
	}
	if t.RollResult != 0 {
		it.Mode, it.Targets, it.RollResult, it.Label = t.Mode, t.Targets, t.RollResult, eventRollResult.Msg()
	}
	return it
}

// rollStillIs reports whether the roll with stack ID id is on the stack
// with the result n.
func (g *Game) rollStillIs(id, n int) bool {
	for _, it := range g.Stack {
		if it.ID == id && it.Kind == StackRoll {
			return it.Roll == n
		}
	}
	return false
}

func (g *Game) ability(ref AbilityRef) Ability {
	d, ok := g.cards.find(ref.Card)
	if ok && ref.Lingering && ref.Index < len(d.Lingering) {
		return d.Lingering[ref.Index]
	}
	if !ok || ref.Lingering || ref.Index >= len(d.Abilities) {
		panic("rulesengine: unknown ability " + string(ref.Card))
	}
	return d.Abilities[ref.Index]
}

// abilityOption names an ability as an option: its card and words.
func (g *Game) abilityOption(ref AbilityRef) Msg {
	if t := g.ability(ref).Text; t != "" {
		return AskAbility.Msg(CardArg("card", ref.Card), Str("text", t))
	}
	return CardOption(ref.Card)
}

// stackOption names a stack item as an option: a loot card by its card,
// an ability by its card and words.
func (g *Game) stackOption(it StackItem) Msg {
	if it.Kind == StackLoot || it.Ability.Card == "" {
		return CardOption(it.Card)
	}
	return g.abilityOption(it.Ability)
}

// words is a stack item's label of an ability's own words (card data,
// not a key: they come from the card's text, ADR 021).
func words(text string) Msg {
	if text == "" {
		return Msg{}
	}
	return eventWords.Msg(Str("text", text))
}

// abilityController controls an object's triggered abilities: its
// controller, or the active player for monster and room cards ("you" on
// them is the active player, R-CARD-10, R-CARD-36), and for a
// challenge's rule card ("the active player's choice", R-KRAMPUS-10).
func (g *Game) abilityController(id ObjectID) PlayerID {
	o := g.Object(id)
	if o.Controller != NoPlayer {
		return o.Controller
	}
	if k := g.kindOf(id); k == MonsterCard || k == EventCard || k == RoomCard || k == ChallengeCard { // R-CARD-36
		return g.Turn.Active
	}
	return NoPlayer
}
