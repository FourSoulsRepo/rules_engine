package rulesengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

// SituationStack is one item already on the stack (12.5). Kind is empty
// for a dice roll (the first form, `{"dice_roll": 4, "owner": 1}`),
// "play" for a loot card, "activate" for an activated ability,
// "trigger" for a triggered ability and "attack_roll" for an attack roll.
// Card and Ability pick the card as in an action; Choices are the mode
// and targets chosen when it went on the stack, by option label.
// FromDeck and Slot are for an attack_roll only: its monster Card was
// revealed by an attack on the monster deck and covers the card in
// monster slot Slot, from 1 (R-ATK-08, 24.33).
//
// An item is as it is once played: costs are paid and the setup shows
// what they left (a stacked loot is not in hand, a tapped item is in
// "deactivated"). Nothing is paid again and nothing triggers on its
// way onto the stack.
type SituationStack struct {
	Kind     string   `json:"kind,omitempty"`
	DiceRoll int      `json:"dice_roll"`
	Owner    int      `json:"owner"`
	Card     CardRef  `json:"card,omitempty"`
	Ability  int      `json:"ability,omitempty"`
	Choices  []string `json:"choices,omitempty"`
	FromDeck bool     `json:"from_deck,omitempty"`
	Slot     int      `json:"slot,omitempty"`
}

// UnmarshalJSON rejects unknown fields, so a misspelt item is an error,
// not a dice roll of 0.
func (s *SituationStack) UnmarshalJSON(data []byte) error {
	type plain SituationStack
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var p plain
	if err := dec.Decode(&p); err != nil {
		return fmt.Errorf("stack item: %w", err)
	}
	*s = SituationStack(p)
	return nil
}

// stackUp puts the setup's items on the stack, bottom first, and returns
// who gets priority: the top item's owner, or holder for an empty stack.
func (g *Game) stackUp(items []SituationStack, holder PlayerID) (PlayerID, error) {
	for i, st := range items {
		it, err := g.stackedItem(st)
		if err != nil {
			return 0, fmt.Errorf("situation: stack item %d: %w", i+1, err)
		}
		g.StackSeq++
		it.ID = g.StackSeq
		g.Stack = append(g.Stack, it)
		holder = it.Controller
	}
	return holder, nil
}

// stackedItem builds one item with the constructors normal play uses.
func (g *Game) stackedItem(st SituationStack) (StackItem, error) {
	if st.Owner < 0 || st.Owner >= len(g.Players) {
		return StackItem{}, fmt.Errorf("owner %d is not a seat", st.Owner)
	}
	p := PlayerID(st.Owner)
	rolls := st.Kind == "" || st.Kind == "attack_roll"
	switch {
	case rolls && (st.DiceRoll < 1 || st.DiceRoll > 6):
		return StackItem{}, fmt.Errorf("dice_roll %d is not 1 to 6", st.DiceRoll)
	case !rolls && st.DiceRoll != 0:
		return StackItem{}, fmt.Errorf("kind %q has no dice_roll", st.Kind)
	case st.Kind != "activate" && st.Kind != "trigger" && st.Ability != 0:
		return StackItem{}, fmt.Errorf("kind %q has no ability", st.Kind)
	case st.Kind == "" && (st.Card != "" || len(st.Choices) > 0):
		return StackItem{}, errors.New(`a dice roll has no card or choices; set "kind"`)
	case (st.Kind == "attack_roll" || st.Kind == "trigger") && len(st.Choices) > 0:
		return StackItem{}, fmt.Errorf("kind %q has no choices", st.Kind)
	case st.Kind != "attack_roll" && (st.FromDeck || st.Slot != 0):
		return StackItem{}, fmt.Errorf("kind %q has no from_deck or slot; they are for an attack_roll", st.Kind)
	case st.FromDeck && st.Slot == 0:
		return StackItem{}, fmt.Errorf("from_deck needs slot: the monster slot %q covers, from 1 (R-ATK-08)", st.Card)
	case !st.FromDeck && st.Slot != 0:
		return StackItem{}, errors.New(`slot is the monster slot a card revealed from the monster deck covers; set "from_deck": true, or leave slot out`)
	}
	if st.Kind != "" {
		if _, ok := g.cards.find(st.Card); !ok {
			return StackItem{}, fmt.Errorf("unknown card %q", st.Card)
		}
	}
	switch st.Kind {
	case "":
		return StackItem{Kind: StackRoll, Controller: p, Roll: st.DiceRoll, Label: eventRoll.Msg()}, nil
	case "play":
		return g.stackedLoot(p, st)
	case "activate":
		return g.stackedAbility(p, st)
	case "trigger":
		return g.stackedTrigger(p, st)
	case "attack_roll":
		return g.stackedAttackRoll(p, st)
	default:
		return StackItem{}, fmt.Errorf("unknown kind %q (play, activate, trigger, attack_roll, or none for a dice roll)", st.Kind)
	}
}

// stackedLoot: the loot card is on the stack, not in any hand.
func (g *Game) stackedLoot(p PlayerID, st SituationStack) (StackItem, error) {
	d, _ := g.cards.find(st.Card)
	if d.Kind != LootCard {
		return StackItem{}, fmt.Errorf("%q is not a loot card", st.Card)
	}
	if d.CopiesTapOnPlay {
		return StackItem{}, fmt.Errorf("%q copies an ability when played; it can't start on the stack", st.Card)
	}
	src := g.newObject(st.Card, Zone{Kind: ZoneStack}, p)
	a := Activation{Player: p, Source: src, Loot: true}
	if i := lootIndex(d); i >= 0 {
		a.Ability = AbilityRef{Card: d.Ref, Index: i}
		var err error
		if a.Mode, a.Chosen, err = g.stackedChoices(a.Ability, p, src, st.Choices); err != nil {
			return StackItem{}, err
		}
	} else if len(st.Choices) > 0 {
		return StackItem{}, fmt.Errorf("%q has nothing to choose", st.Card)
	}
	return g.activationItem(a, src), nil
}

// stackSource finds card among what p controls, then on top of the
// slots of rows. A card in a slot has the active player as its "you"
// (R-CARD-36): only they use a room's abilities (R-CARD-33), so only
// they may own its ability.
func (g *Game) stackSource(p PlayerID, card CardRef, rows [][]Slot) (ObjectID, bool) {
	cards := g.controlled(p)
	for _, row := range rows {
		for _, s := range row {
			if top, ok := s.TopOf(); ok {
				cards = append(cards, top)
			}
		}
	}
	i := slices.IndexFunc(cards, func(id ObjectID) bool { return g.Object(id).Card == card })
	if i < 0 {
		return 0, false
	}
	return cards[i], true
}

// stackedAbility: an activated ability of a card the owner controls,
// or of a room in a room slot, whose owner is the active player (24.6).
func (g *Game) stackedAbility(p PlayerID, st SituationStack) (StackItem, error) {
	src, ok := g.stackSource(p, st.Card, [][]Slot{g.Rooms})
	switch {
	case !ok:
		return StackItem{}, fmt.Errorf("owner %d controls no %q, and no room slot holds it", st.Owner, st.Card)
	case g.abilityController(src) != p:
		return StackItem{}, fmt.Errorf("owner %d is not the active player; only they use a room's abilities (R-CARD-33)", st.Owner)
	}
	refs := g.AbilitiesOf(src)
	if st.Ability < 0 || st.Ability >= len(refs) || g.ability(refs[st.Ability]).Kind != Activated {
		return StackItem{}, fmt.Errorf("%q has no activated ability %d", st.Card, st.Ability)
	}
	a := Activation{Player: p, Source: src, Ability: refs[st.Ability]}
	var err error
	if a.Mode, a.Chosen, err = g.stackedChoices(a.Ability, p, src, st.Choices); err != nil {
		return StackItem{}, err
	}
	return g.activationItem(a, src), nil
}

// stackedTrigger: a triggered ability of a card the owner controls, or
// of a monster or room in a slot, whose "you" is the active player. Its
// event's player is the owner.
func (g *Game) stackedTrigger(p PlayerID, st SituationStack) (StackItem, error) {
	src, ok := g.stackSource(p, st.Card, append(g.MonsterRows(), g.Rooms))
	if !ok || g.abilityController(src) != p {
		return StackItem{}, fmt.Errorf("owner %d controls no %q", st.Owner, st.Card)
	}
	refs := g.AbilitiesOf(src)
	if st.Ability < 0 || st.Ability >= len(refs) || g.ability(refs[st.Ability]).Kind != Triggered {
		return StackItem{}, fmt.Errorf("%q has no triggered ability %d", st.Card, st.Ability)
	}
	return triggerItem(PendingTrigger{Ability: refs[st.Ability], Source: src, Controller: p, EventPlayer: p}), nil
}

// stackedAttackRoll: the active player attacks the monster card; the
// attack is declared and its target chosen, which used one attack. It
// needs the action phase (R-ATK-01) and an attack left (R-TURN-07). The
// attack is spent as a declaration spends it (spendAttack): a regular
// one first, then a bonus one (24.29). With FromDeck the attack was on
// the monster deck and revealed the card (stackedReveal). A setup has
// no deck-only attacks (Turn.DeckAttacks), so spendAttack takes a
// regular or bonus one for it too; duties are set after the stack.
func (g *Game) stackedAttackRoll(p PlayerID, st SituationStack) (StackItem, error) {
	if p != g.Turn.Active {
		return StackItem{}, fmt.Errorf("owner %d is not the active player; only they attack here", st.Owner)
	}
	if g.Turn.Step != StepAction {
		return StackItem{}, errors.New("an attack roll needs phase action: attacks are declared only in the action phase (R-ATK-01)")
	}
	if !g.Attack.Started && g.attacksLeft() < 1 {
		return StackItem{}, errors.New("an attack roll needs an attack left (R-TURN-07), and attacks is 0")
	}
	if st.FromDeck {
		if g.Attack.Started {
			return StackItem{}, fmt.Errorf("from_deck: an attack on the monster deck reveals one card, on the first attack roll (R-ATK-08); "+
				"a later roll of the attack names %q without from_deck and slot", g.Object(g.Attack.Target).Card)
		}
		target, err := g.stackedReveal(st)
		if err != nil {
			return StackItem{}, err
		}
		g.spendAttack()
		g.Attack = AttackState{On: true, Started: true, Target: target, Deck: true}
	}
	target, found := ObjectID(0), false
	for _, id := range g.MonstersInPlay() {
		if !found && g.Object(id).Card == st.Card {
			target, found = id, true
		}
	}
	if g.Attack.Started && g.Object(g.Attack.Target).Card == st.Card {
		target, found = g.Attack.Target, true // the attacked copy, e.g. a revealed one
	}
	switch {
	case !found:
		return StackItem{}, fmt.Errorf("%q is not a monster in play", st.Card)
	case g.Attack.Started && g.Attack.Target != target:
		return StackItem{}, errors.New("every attack roll must attack the same monster")
	case !g.Attack.Started:
		g.spendAttack()
		g.Attack = AttackState{On: true, Started: true, Target: target}
	}
	it := g.attackRollItem(p)
	it.Roll = st.DiceRoll
	return it, nil
}

// stackedReveal builds what an attack on the monster deck leaves once
// its card is revealed and its target chosen: the card covers monster
// slot st.Slot (R-ATK-08, R-ZONE-10), as placeRevealed puts it there,
// and it is the attack's target. Only a monster: an event ends the
// attack (R-ATK-09), a card that can't be attacked cancels it
// (R-ATK-10), so no attack roll waits on either. It counts as an attack
// on a monster (R-ATK-05, Q-24). What its entry triggered ("when an
// attack is declared on this", R-ATK-06) resolved before the first roll
// (R-ATK-25), so nothing triggers here, as for the other stack items.
func (g *Game) stackedReveal(st SituationStack) (ObjectID, error) {
	d, _ := g.cards.find(st.Card)
	if deck, ok := d.Kind.Deck(); !ok || deck != MonsterDeck {
		return 0, fmt.Errorf("from_deck: %q is no card of the monster deck, so no deck attack reveals it (R-ATK-08)", st.Card)
	}
	switch {
	case d.Kind == EventCard:
		return 0, fmt.Errorf("from_deck: %q is an event; revealed, it triggers and the attack is over (R-ATK-09), so no attack roll waits", st.Card)
	case d.Unattackable:
		return 0, fmt.Errorf("from_deck: %q can't be attacked; revealed, it stays and the attack is cancelled (R-ATK-10), so no attack roll waits", st.Card)
	case st.Slot < 1 || st.Slot > len(g.Monsters):
		return 0, fmt.Errorf("from_deck: slot %d is no monster slot, options 1 to %d (R-ATK-08)", st.Slot, len(g.Monsters))
	}
	before := len(g.PendingTriggers)
	id := g.coverMonsterSlot(g.newObject(st.Card, Zone{Kind: ZoneOutside}, NoPlayer), st.Slot-1)
	g.PendingTriggers = g.PendingTriggers[:before]
	return id, nil
}

// stackedChoices reads the mode and targets of an ability by option
// label, as the prompts of a normal play would offer them.
func (g *Game) stackedChoices(ref AbilityRef, p PlayerID, src ObjectID, labels []string) (int, []Chosen, error) {
	pick := func(what string, msgs []Msg) (int, error) {
		plains := make([]string, len(msgs))
		for i, m := range msgs {
			plains[i] = g.Plain(m)
		}
		if len(labels) == 0 {
			return 0, fmt.Errorf("needs a %s, options %v", what, plains)
		}
		i := slices.Index(plains, labels[0])
		if i < 0 {
			return 0, fmt.Errorf("%q is not a %s of %v", labels[0], what, plains)
		}
		labels = labels[1:]
		return i, nil
	}
	ab := g.ability(ref)
	mode := 0
	if len(ab.Modes) > 0 {
		modes := g.availableModes(ab, p, src)
		msgs := make([]Msg, len(modes))
		for i, m := range modes {
			msgs[i] = AskWords.Msg(Str("text", ab.Modes[m].Text))
		}
		i, err := pick("mode", msgs)
		if err != nil {
			return 0, nil, err
		}
		mode = modes[i]
	}
	var chosen []Chosen
	for _, spec := range g.targetSpecs(src, ref, mode) {
		opts, msgs := g.targetOptions(spec, p, src)
		i, err := pick("target", msgs)
		if err != nil {
			return 0, nil, err
		}
		chosen = append(chosen, opts[i])
	}
	if len(labels) > 0 {
		return 0, nil, fmt.Errorf("choices %v left over", labels)
	}
	return mode, chosen, nil
}
