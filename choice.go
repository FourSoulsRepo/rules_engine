package rulesengine

// ChoicePurpose says what a choose prompt is for.
type ChoicePurpose int

// The choices the engine asks for. It never picks for a player, even
// when only one option exists (ADR 005).
const (
	ChooseReplacement  ChoicePurpose = iota // which replacement first (R-ABIL-33)
	ChooseAttackTarget                      // a monster or the monster deck (R-ATK-02)
	ChooseMonsterSlot                       // where a revealed monster goes (R-ATK-08)
	ChoosePenaltyItem                       // the death penalty item (R-DEATH-14)
	ChoosePenaltyLoot                       // the death penalty discard (R-DEATH-14)
	ChoosePurchase                          // a shop item or the treasure deck (R-SHOP-02)
	ChooseTarget                            // a target for an ability (R-ABIL-04)
	ChooseTriggerOrder                      // which trigger goes on the stack next (R-ABIL-15)
	ChooseMode                              // a "choose one-" option (R-ABIL-04)
	ChooseAnswer                            // a question while an ability resolves (R-ABIL-05)
	ChooseStartingItem                      // a start-of-game choice, e.g. Eden (R-SETUP-09)
	ChooseCursed                            // who gains a curse (R-ABIL-20)
	ChooseLowest                            // no longer asked: the bottom is random (Q-22); kept for the numbers
	ChooseRecharge                          // the one item to recharge (Curse of Fatigue)
	ChooseCopyAbility                       // the ↷ ability a loot card copies ("? Card")
	ChooseDie                               // which of several dice is the result (Mutant Spider)
	ChooseRedirect                          // which monster another player attacks (Mom\'s Eye Shadow)
	ChooseOrder                             // the order of cards put back on a deck (PromptOrder, 19.16)
	ChoosePassCurse                         // who gets a curse passed on (Curse of the Soulless)
	ChooseRoom                              // a room to put into discard, or keep (R-TURN-12)
	ChooseMayReplace                        // take or decline an optional replacement (Replacement.May, Answers)
	ChooseGift                              // decline or accept an offer of ¢ (R-BARTER-07, ADR 041)
	ChooseCounters                          // the kind of a counter a "remove N counters" cost takes (R-MECH-12, 19.270)
	ChooseDamageOrder                       // which damage replacement first (R-ABIL-33, 19.286)
)

// Choice is an open question to one player. Options are listed in the
// prompt; the answer is an index into them.
type Choice struct {
	Purpose      ChoicePurpose    `json:"purpose"`
	Player       PlayerID         `json:"player"`
	Rule         string           `json:"rule"`
	Replacements []ReplacementRef `json:"replacements,omitempty"`
	Objects      []ObjectID       `json:"objects,omitempty"`
	// Previews say what each order of Replacements gives (19.17), or of
	// Steps (19.286).
	Previews []ReplacementPreview `json:"previews,omitempty"`
	// Damage is the damage whose replacements Steps the player orders
	// (ChooseDamageOrder, 19.286).
	Damage *PendingDamage `json:"damage,omitempty"`
	Steps  []DamageStep   `json:"steps,omitempty"`
	// Deck adds the monster deck as the last option (attack targets).
	Deck bool `json:"deck,omitempty"`
	// Random adds, after the deck, the owed random attack (Q-31): the
	// game then picks its target at random (MustAttackRandom).
	Random bool `json:"random,omitempty"`
	// Slots are monster slot indexes (where a revealed card goes).
	Slots []int `json:"slots,omitempty"`
	// Targets are the target options of ChooseTarget; one more option
	// after them means "cancel".
	Targets []Chosen `json:"targets,omitempty"`
	// Indexes are pending-trigger indexes for ChooseTriggerOrder, or
	// mode indexes for ChooseMode (one more option means "cancel").
	Indexes []int `json:"indexes,omitempty"`
	// Abilities are the options of ChooseCopyAbility; Objects[0] is the
	// loot card. One more option means "cancel".
	Abilities []AbilityRef `json:"abilities,omitempty"`
	// Ask is the effect waiting for this answer (ChooseAnswer).
	Ask *Asking `json:"ask,omitempty"`
	// Question is the question, for display.
	Question Msg `json:"question,omitzero"`
	// Subject is the card the question is about; only the chooser sees
	// it (19.11).
	Subject ObjectID `json:"subject,omitempty"`
	// Look is the deck look the question shows, for everyone (20.18).
	Look *DeckLook `json:"look,omitempty"`
	// Owner is whose death penalty a penalty choice is for; To, if not
	// NoPlayer, gains the discarded loot card instead (Shadow).
	Owner PlayerID `json:"owner"`
	To    PlayerID `json:"to"`
	// Amount is the ¢ a ChooseGift offers; Owner is the giver. For
	// ChooseRecharge it is the picks left after this one (a marked
	// Curse of Fatigue, ADR 046).
	Amount int `json:"amount,omitempty"`
}

// ask opens a choose prompt.
func (g *Game) ask(c Choice, labels []Msg) {
	g.Choice = &c
	g.Waiting = Prompt{Kind: PromptChoose, Player: c.Player, Options: labels, Purpose: c.Purpose, Text: c.Question, Look: c.Look}
}

// answer carries out the chosen option of the open choice.
func (g *Game) answer(i int) {
	c := *g.Choice
	g.Choice, g.Waiting = nil, Prompt{}
	switch c.Purpose {
	case ChooseReplacement:
		g.takeReplacement(c.Replacements[i])
	case ChooseGift:
		g.answerGift(c, i)
	case ChooseMayReplace:
		if i == 0 {
			g.applyReplacement(c.Replacements[0])
		} else {
			g.declineReplacement(c.Replacements[0])
		}
	case ChooseAttackTarget:
		if c.Random && i == len(c.Objects)+btoi(c.Deck) {
			if c.Deck {
				g.Turn.MustAttackDeck++ // the deck attack is still owed
			}
			g.attackRandom(g.randomAttackTargets())
			return
		}
		if c.Deck && i == len(c.Objects) {
			g.attackDeck()
			return
		}
		g.attackChosen(c.Objects[i])
	case ChooseMonsterSlot:
		g.placeRevealed(c.Slots[i])
	case ChoosePenaltyItem:
		if c.To != NoPlayer {
			g.GainControl(c.To, c.Objects[i]) // given, not destroyed (Lust for Blood)
			return
		}
		g.destroyItem(c.Owner, c.Objects[i])
	case ChoosePenaltyLoot:
		if c.To != NoPlayer {
			g.GiveHandCard(c.Owner, c.To, c.Objects[i])
		} else {
			g.discardFromHand(c.Owner, c.Objects[i])
		}
	case ChooseTarget:
		g.chooseTarget(c, i)
	case ChooseTriggerOrder:
		g.pushTrigger(c.Indexes[i])
	case ChooseMode:
		g.chooseMode(c, i)
	case ChooseCounters:
		g.chooseCounter(i)
	case ChooseDamageOrder:
		g.answerDamageOrder(c, i)
	case ChooseAnswer:
		g.answerAsk(c, i)
	case ChooseStartingItem:
		g.chooseStartingItem(c, i)
	case ChooseLowest:
		// Never asked: the bottom is random (Q-22).
	case ChooseCursed:
		g.giveCurse(c.Objects[0], PlayerID(c.Slots[i]))
	case ChooseDie:
		g.ManyDice = g.ManyDice[1:]
		if it, ok := g.StackItemByID(c.Indexes[0]); ok && it.Roll != c.Slots[i] {
			g.SetRoll(it.ID, c.Slots[i], 0) // many dice, no one card
		}
	case ChooseRedirect:
		g.startAttack(c.Objects[i])
	case ChooseCopyAbility:
		if i == len(c.Abilities) {
			g.FreeLoot = 0
			g.openWindow(c.Player)
			return
		}
		g.startActivation(Activation{Player: c.Player, Source: c.Objects[0], Loot: true, Ability: c.Abilities[i]})
	case ChoosePassCurse:
		g.passCurse(c.Objects[0], PlayerID(c.Slots[i]))
	case ChooseRoom:
		if i < len(c.Objects) {
			g.DiscardRoom(c.Objects[i])
			g.Turn.RoomReplaced = true
		}
	case ChooseOrder:
		// Answered with IntentOrder (answerOrder), never by index.
	case ChooseRecharge:
		g.answerRecharge(c, i)
	case ChoosePurchase:
		if c.Deck && i == len(c.Objects) {
			g.purchase(0, true)
		} else {
			g.purchase(c.Objects[i], false)
		}
		g.givePriority(g.Turn.Active)
	}
}

// Labels lists the cards of objects as prompt options.
func (g *Game) Labels(ids []ObjectID) []Msg {
	out := make([]Msg, len(ids))
	for i, id := range ids {
		out[i] = CardOption(g.Object(id).Card)
	}
	return out
}
