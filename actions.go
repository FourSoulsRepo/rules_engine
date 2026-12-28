package rulesengine

import (
	"fmt"
	"strconv"
)

// ActionKind is a change to the game that cards may rewrite (A-05).
type ActionKind int

// The action kinds; more come with combat and effect blocks.
const (
	ActGainCents         ActionKind = iota // R-MECH-36
	ActLoseCents                           // R-MECH-42
	ActLoot                                // R-CARD-06
	ActGainTreasure                        // R-CARD-02
	ActBecomeSoul                          // a dead monster becomes a soul (R-DEATH-08)
	ActDiscardObject                       // put an object into its discard (R-ZONE-06)
	ActRefillSlots                         // R-SHOP-06
	ActPenaltyItem                         // death penalty: destroy an item (R-DEATH-14)
	ActPenaltyLoot                         // death penalty: discard a loot card
	ActDeactivateTaps                      // death penalty: deactivate ↷ objects
	ActAsk                                 // an Ask effect asks its questions (R-ABIL-05)
	ActStealCents                          // Player steals Amount¢ From a player (R-MECH-38)
	_                                      // was a start-of-game choice; its number stays unused (ADR 049)
	ActPenaltyDone                         // the death penalty is paid
	ActAddCounters                         // put Amount level counters on Object: Bum-bo levels up (R-MECH-41)
	ActGiveCurse                           // the active player gives the curse Object to a player
	ActFinishEvent                         // an event whose ability resolved goes to discard
	ActRewardsDone                         // a dead monster's rewards are given (R-DEATH-07)
	ActChooseDie                           // the chooser of ManyDice picks the result of the roll Amount
	ActPlayLootFree                        // Player plays the loot card Object without using a loot play
	ActPushLingering                       // put lingering ability From of Object on the stack; EventPlayer Player, EventAmount Amount
	ActThrow                               // Player throws the die of the roll Amount (15.59)
	ActPassCurse                           // Player gives the curse Object to another player of their choice
	ActChooseFirstPlayer                   // after the start-of-game choices: Cain, or the first-player roll (19.142)
	ActTurnTriggers                        // after the step's "as" abilities: its triggers trigger, priority passes (R-ABIL-41)
)

// Action is a pending change. It sits in the queue, may be rewritten by
// replacement effects, and only then happens (R-ABIL-29).
type Action struct {
	Kind   ActionKind `json:"kind"`
	Player PlayerID   `json:"player"`
	Object ObjectID   `json:"object,omitempty"`
	Amount int        `json:"amount"`
	From   PlayerID   `json:"from,omitempty"` // the other player, e.g. of a steal
	Ask    *Asking    `json:"ask,omitempty"`
	// Reroll marks a throw that rolls a roll again (ActThrow).
	Reroll bool `json:"reroll,omitempty"`
	// Penalty marks the death penalty's loss of ¢ (Soulbond).
	Penalty bool `json:"penalty,omitempty"`
	// Reward marks a dead monster's reward: ¢, loot or treasure gained
	// in the rewards step, rolled ones too (R-DEATH-06, R-KRAMPUS-07).
	Reward bool `json:"reward,omitempty"`
	// Purchase marks treasure gained by buying the top of the deck; the
	// first card gained is the purchase (Damocles still adds one).
	Purchase bool `json:"purchase,omitempty"`
	// Applied lists replacements already applied; each applies once
	// (R-ABIL-32).
	Applied []ReplacementRef `json:"applied,omitempty"`
}

// ReplacementRef names one replacement of one object in play.
type ReplacementRef struct {
	Object ObjectID `json:"object"`
	Index  int      `json:"index"`
}

// Replacement is a replacement effect created by a card (R-ABIL-29 to
// R-ABIL-31). When says whether it applies to an action; Do returns what
// happens instead: nothing (prevent), the same action changed, or others.
//
// May, if set, makes it optional ("you may instead …"): the affected
// player is asked the question it returns, yes or no, before it
// applies. A no counts as applied, so it is not asked again.
//
// Answers, if set, names May's two answers: take it, then decline it
// (19.303). Without it they are Yes and No. Their order stays: answer
// 0 takes the replacement, answer 1 declines it.
type Replacement struct {
	Text    string
	When    func(g *Game, self ObjectID, a Action) bool
	Do      func(g *Game, self ObjectID, a Action) []Action
	May     func(g *Game, self ObjectID, a Action) Msg
	Answers func(g *Game, self ObjectID, a Action) (take, decline Msg)
}

// Events about actions.
const (
	EvReplaced  EventKind = "replaced"
	EvLostCents EventKind = "lost_cents"
)

// enqueue adds actions to the end of the queue.
func (g *Game) enqueue(as ...Action) {
	g.Queue = append(g.Queue, as...)
}

// replacementsFor lists replacements of objects in play that apply to a
// and have not been applied to it yet. Order: by object ID, which is
// stable; the affected player chooses the real order (R-ABIL-33).
func (g *Game) replacementsFor(a Action) []ReplacementRef {
	var out []ReplacementRef
	for _, id := range g.inPlay() {
		o := g.Object(id)
		def, ok := g.cards.find(g.CardOf(id))
		if !ok {
			continue
		}
		for j, r := range def.Replacements {
			ref := ReplacementRef{Object: o.ID, Index: j}
			if !appliedAlready(a, ref) && r.When(g, o.ID, a) {
				out = append(out, ref)
			}
		}
	}
	return out
}

func appliedAlready(a Action, ref ReplacementRef) bool {
	for _, x := range a.Applied {
		if x == ref {
			return true
		}
	}
	return false
}

func (g *Game) replacement(ref ReplacementRef) Replacement {
	def, ok := g.cards.find(g.CardOf(ref.Object))
	if !ok || ref.Index >= len(def.Replacements) {
		panic(fmt.Sprintf("rulesengine: no replacement %+v", ref))
	}
	return def.Replacements[ref.Index]
}

// affected is the player who orders replacements for a (R-ABIL-33).
func (g *Game) affected(a Action) PlayerID {
	if a.Player == NoPlayer {
		return g.Turn.Active
	}
	return a.Player
}

// processQueue handles the first queued action: it asks for the order of
// several replacements, applies a single one, or performs the action.
func (g *Game) processQueue() {
	a := g.Queue[0]
	refs := g.replacementsFor(a)
	switch {
	case len(refs) > 1:
		// Each option is the card, with what that order gives (19.17).
		opts := make([]Msg, len(refs))
		previews := make([]ReplacementPreview, len(refs))
		for i, r := range refs {
			opts[i] = CardOption(g.CardOf(r.Object))
			previews[i] = g.previewReplacement(r, refs)
		}
		g.ask(Choice{
			Purpose: ChooseReplacement, Player: g.affected(a), Rule: "R-ABIL-33", Replacements: refs,
			Previews: previews, Question: replacementQuestion(a),
		}, opts)
	case len(refs) == 1:
		g.takeReplacement(refs[0])
	default:
		g.Queue = g.Queue[1:]
		g.perform(a)
	}
}

// ReplacementPreview is what the queued action becomes when one
// replacement applies first (19.17). Actions are what then happens.
// Unused are the other replacements that no longer apply. Again means
// the rest still need an order, so the player chooses again.
type ReplacementPreview struct {
	Actions []Action         `json:"actions,omitempty"`
	Unused  []ReplacementRef `json:"unused,omitempty"`
	Again   bool             `json:"again,omitempty"`
	// Damage is the damage then taken, for a damage order (19.286).
	Damage *int `json:"damage,omitempty"`
}

// previewReplacement applies ref first on a copy of the game, then any
// single replacement left, and reports the result. An optional one
// (Replacement.May) is taken; the view adds what declining it gives.
func (g *Game) previewReplacement(ref ReplacementRef, all []ReplacementRef) ReplacementPreview {
	return g.previewOrder(ref, all, false).ReplacementPreview
}

// orderPreview is a preview and what the view says besides (37.26).
type orderPreview struct {
	ReplacementPreview
	// offers are the optional replacements that were declined on the way.
	offers []OfferView
	// next orders the rest, when Again.
	next PlayerID
}

// previewOrder is previewReplacement; with decline, every optional
// replacement on the way is declined and listed in offers. A copy keeps
// the game untouched: a replacement may mark its card used (Poker Chip).
func (g *Game) previewOrder(ref ReplacementRef, all []ReplacementRef, decline bool) orderPreview {
	c := g.Snapshot() // a preview never saves (EV-53)
	c.Queue = c.Queue[:1]
	used := map[ReplacementRef]bool{}
	var p orderPreview
	apply := func(ref ReplacementRef) {
		used[ref] = true
		if !decline || c.replacement(ref).May == nil {
			c.applyReplacement(ref)
			return
		}
		a := c.Queue[0]
		p.offers = append(p.offers, OfferView{Player: c.affected(a), Take: c.mayAnswers(ref, a)[0]})
		c.declineReplacement(ref)
	}
	apply(ref)
	for len(c.Queue) > 0 {
		a := c.Queue[0]
		refs := c.replacementsFor(a)
		switch {
		case len(refs) > 1:
			p.ReplacementPreview, p.next = ReplacementPreview{Again: true}, c.affected(a)
			return p
		case len(refs) == 1:
			apply(refs[0])
		default:
			p.Actions = append(p.Actions, a)
			c.Queue = c.Queue[1:]
		}
	}
	for _, r := range all {
		if !used[r] {
			p.Unused = append(p.Unused, r)
		}
	}
	return p
}

// replacementQuestion asks for the order of replacements of a.
func replacementQuestion(a Action) Msg {
	if a.Kind == ActGainCents {
		return promptReplacementCents.Msg(N("n", a.Amount))
	}
	return promptReplacement.Msg()
}

// takeReplacement applies a replacement, or asks first whether to,
// when it is optional (Replacement.May).
func (g *Game) takeReplacement(ref ReplacementRef) {
	r := g.replacement(ref)
	if r.May == nil {
		g.applyReplacement(ref)
		return
	}
	a := g.Queue[0]
	g.ask(Choice{
		Purpose: ChooseMayReplace, Player: g.affected(a), Rule: "R-ABIL-29", Replacements: []ReplacementRef{ref},
		Objects: []ObjectID{ref.Object}, Question: r.May(g, ref.Object, a),
	}, g.mayAnswers(ref, a))
}

// mayAnswers are the two answers to an optional replacement of a: take
// it, then decline it.
func (g *Game) mayAnswers(ref ReplacementRef, a Action) []Msg {
	r := g.replacement(ref)
	if r.Answers == nil {
		return Options(AskYes, AskNo)
	}
	take, decline := r.Answers(g, ref.Object, a)
	return []Msg{take, decline}
}

// declineReplacement: the affected player said no to an optional
// replacement; it counts as applied to the queued action (R-ABIL-32).
func (g *Game) declineReplacement(ref ReplacementRef) {
	a := &g.Queue[0]
	a.Applied = append(a.Applied, ref)
}

// applyReplacement rewrites the first queued action with one replacement.
func (g *Game) applyReplacement(ref ReplacementRef) {
	a := g.Queue[0]
	r := g.replacement(ref)
	out := r.Do(g, ref.Object, a)
	for i := range out {
		out[i].Applied = append(append([]ReplacementRef(nil), a.Applied...), ref)
	}
	g.emit(Event{Kind: EvReplaced, Player: g.affected(a), Object: ref.Object, Card: g.Object(ref.Object).Card, Text: r.Text})
	g.Queue = append(out, g.Queue[1:]...)
}

// perform makes an action happen.
func (g *Game) perform(a Action) {
	switch a.Kind {
	case ActGainCents:
		g.Players[a.Player].Cents += a.Amount
		g.emit(Event{Kind: EvGainedCents, Player: a.Player, Amount: a.Amount})
	case ActLoseCents:
		if g.protectedFromLoss(a.Player) {
			g.emit(Event{Kind: EvPrevented, Player: a.Player, Text: "lose cents"})
			return
		}
		n := min(a.Amount, g.Players[a.Player].Cents) // R-MECH-42
		g.Players[a.Player].Cents -= n
		g.emit(Event{Kind: EvLostCents, Player: a.Player, Amount: n})
	case ActLoot:
		n := a.Amount
		if g.bonus(StatLootDouble, a.Player, 0) > 0 {
			n *= 2 // Two of Clubs; twice still only doubles (R-ABIL-36)
		}
		if g.Compost {
			g.Compost, g.CompostSource = false, 0
			g.lootFromDiscard(a.Player, n)
			return
		}
		g.loot(a.Player, n)
	case ActAddCounters:
		if o := g.Object(a.Object); o.Zone.Kind == ZoneInPlay {
			o.addCounters(LevelCounter, a.Amount)
			g.emit(Event{Kind: EvCounters, Player: o.Controller, Object: a.Object, Card: o.Card, Amount: a.Amount, Text: LevelCounter})
		}
	case ActGainTreasure:
		ids := g.gainTreasure(a.Player, a.Amount)
		if a.Purchase && len(ids) > 0 {
			g.emit(Event{Kind: EvPurchased, Player: a.Player, Object: ids[0], Card: g.Object(ids[0]).Card, Text: DeckText(TreasureDeck, "")})
		}
	case ActBecomeSoul:
		if g.Object(a.Object).Zone.Kind == ZoneGone {
			return // moved by an effect already
		}
		if !g.GainSoul(a.Object, a.Player) {
			g.perform(Action{Kind: ActDiscardObject, Player: NoPlayer, Object: a.Object}) // can't gain it
		}
	case ActDiscardObject:
		if g.Object(a.Object).Zone.Kind == ZoneGone {
			return
		}
		if deck, ok := g.kindOf(a.Object).Deck(); ok {
			// A dead card: Prev is its held object, so the client flies it
			// from where it died (19.73).
			nid := g.discard(a.Object, deck)
			g.emit(Event{Kind: EvDiscarded, Player: NoPlayer, Object: nid, Card: g.Object(nid).Card, Prev: a.Object, Text: g.discardText(nid)})
		}
	case ActRefillSlots:
		g.refillSlots()
	case ActPenaltyItem:
		var items []ObjectID
		for _, id := range g.Players[a.Player].InPlay {
			if g.Object(id).Role == RoleItem && !g.Eternal(id) {
				items = append(items, id)
			}
		}
		if len(items) > 0 {
			chooser := a.Player
			if s := g.shadowOf(a.Player); s != NoPlayer {
				chooser = s
			}
			g.ask(Choice{Purpose: ChoosePenaltyItem, Player: chooser, Owner: a.Player, To: g.penaltyItemTo(a.Player), Rule: "R-DEATH-14", Objects: items}, g.Labels(items))
		}
	case ActPenaltyLoot:
		if g.protectedFromLoss(a.Player) {
			return // Rib of Greed: nothing is lost, so a Shadow gains nothing
		}
		if hand := g.Players[a.Player].Hand; len(hand) > 0 {
			g.ask(Choice{Purpose: ChoosePenaltyLoot, Player: a.Player, Owner: a.Player, To: g.shadowOf(a.Player), Rule: "R-DEATH-14", Objects: append([]ObjectID(nil), hand...)}, g.Labels(hand))
		}
	case ActDeactivateTaps:
		pl := g.Players[a.Player]
		g.Object(pl.Character).Charged = false
		for _, id := range pl.InPlay {
			if g.Object(id).Role == RoleItem && g.HasTap(id) {
				g.Object(id).Charged = false
			}
		}
		g.emit(Event{Kind: EvDeactivated, Player: a.Player})
	case ActAsk:
		g.continueAsk(a.Ask)
	case ActStealCents:
		n := min(a.Amount, g.Players[a.From].Cents)
		if a.Penalty && n > 0 {
			// Shadow: the dead player loses the ¢ and Shadow's player
			// gains them, before the rest of the penalty (Q-74).
			g.Players[a.From].Cents -= n
			g.emit(Event{Kind: EvLostCents, Player: a.From, Amount: n})
			g.Queue = append([]Action{{Kind: ActGainCents, Player: a.Player, Amount: n}}, g.Queue...)
			return
		}
		g.Players[a.From].Cents -= n
		g.Players[a.Player].Cents += n
		g.emit(Event{Kind: EvStole, Player: a.Player, Amount: n, Text: strconv.Itoa(int(a.From))})
	case ActChooseFirstPlayer:
		g.chooseFirstPlayer()
	case ActTurnTriggers:
		g.turnTriggers()
	case ActGiveCurse:
		g.askCurseTarget(a.Object)
	case ActPlayLootFree:
		// "You must play that loot card if able. This doesn't use a loot play."
		if contains(g.Players[a.Player].Hand, a.Object) && g.lootPlayable(a.Player, a.Object) == nil {
			g.FreeLoot = a.Object
			g.apply(Intent{Player: a.Player, Kind: IntentPlayLoot, Objects: []ObjectID{a.Object}})
		}
	case ActChooseDie:
		md := g.ManyDice[0]
		labels := make([]Msg, len(md.Values))
		for i, v := range md.Values {
			labels[i] = DiceOption(v)
		}
		g.ask(Choice{Purpose: ChooseDie, Player: a.Player, Rule: "R-DICE-11", Slots: md.Values, Indexes: []int{md.StackID}, Question: promptWhichDie.Msg()}, labels)
	case ActPushLingering:
		// A replacement that rolls first (Poker Chip): its card's lingering
		// ability goes on the stack with the replaced amount. A copy
		// (Diplopia) uses the copied card's ability.
		ref := AbilityRef{Card: g.CardOf(a.Object), Index: int(a.From), Lingering: true}
		g.push(StackItem{
			Kind: StackTrigger, Controller: g.abilityController(a.Object), Source: a.Object, Card: ref.Card,
			Ability: ref, EventPlayer: a.Player, EventAmount: a.Amount,
		})
	case ActThrow:
		g.askThrow(a)
	case ActPassCurse:
		g.askPassCurse(a.Player, a.Object)
	case ActRewardsDone:
		g.rewardsGiven(a.Player, a.Object)
	case ActFinishEvent:
		g.finishEvent(a.Object)
	case ActPenaltyDone:
		g.emit(Event{Kind: EvPenaltyPaid, Player: a.Player})
	}
}

// gainTreasure puts the top n treasure cards into play under p
// (R-CARD-02) and returns the new items.
func (g *Game) gainTreasure(p PlayerID, n int) []ObjectID {
	var out []ObjectID
	for range n {
		id, ok := g.drawTop(TreasureDeck)
		if !ok {
			return out
		}
		nid := g.move(id, Zone{Kind: ZoneInPlay}, p)
		o := g.Object(nid)
		g.enterAsItem(p, nid)
		g.emit(Event{Kind: EvGainedTreasure, Player: p, Object: nid, Card: o.Card})
		g.emit(Event{Kind: EvGainedItem, Player: p, Object: nid, Card: o.Card})
		g.emit(Event{Kind: EvEnteredPlay, Player: p, Object: nid, Card: o.Card})
		out = append(out, nid)
	}
	return out
}
