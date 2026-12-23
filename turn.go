package rulesengine

import "slices"

// Step is where the turn is (R-TURN).
type Step int

// The turn steps, in order.
const (
	StepRecharge      Step = iota // R-TURN-02, nobody has priority
	StepStartTriggers             // R-TURN-03
	StepLoot                      // R-TURN-04
	StepLootWindow                // priority after the loot (R-TURN-04)
	StepAction                    // R-TURN-05 to R-TURN-09
	StepEndTriggers               // R-TURN-10
	StepHandSize                  // R-TURN-11, nobody has priority
	StepCleanup                   // R-TURN-13
	// StepRoom comes between StepHandSize and StepCleanup; it is listed
	// last so the older steps keep their numbers (R-TURN-12).
	StepRoom
)

// Turn is the state of the current turn.
type Turn struct {
	Active      PlayerID `json:"active"`
	Number      int      `json:"number"`
	Step        Step     `json:"step"`
	LootPlays   int      `json:"loot_plays"`
	Attacks     int      `json:"attacks"`
	Purchases   int      `json:"purchases"`
	AttackRolls int      `json:"attack_rolls,omitempty"` // attack rolls resolved this turn
	// Bonus*Used count loot plays, attacks and purchases taken from
	// static bonuses ("you may attack an additional time on your turn").
	BonusLootUsed      int `json:"bonus_loot_used,omitempty"`
	BonusAttacksUsed   int `json:"bonus_attacks_used,omitempty"`
	BonusPurchasesUsed int `json:"bonus_purchases_used,omitempty"`
	// MustAttack is a monster the active player must attack this turn if
	// able (Krampus, The Harbingers: "must attack this once each turn").
	MustAttack ObjectID `json:"must_attack,omitempty"`
	// MustAttackMore are more such monsters. A second duty does not
	// replace the first: each stays owed, and the attacker picks the
	// order (S-OFF Attacking, S-DCR #119; Q-82, 19.298). An attack on
	// one meets its duty; the next one moves up into MustAttack.
	MustAttackMore []ObjectID `json:"must_attack_more,omitempty"`
	// ManualAttack is Monster Manual's monster: it comes before every
	// other forced attack, and Mom's Eye Shadow can't move it (S-DCR
	// #119, #152, #110; Q-76).
	ManualAttack ObjectID `json:"manual_attack,omitempty"`
	// ManualMore are the monsters of later Monster Manual uses this
	// turn: each stays owed, as MustAttackMore (Q-82, 19.298).
	ManualMore []ObjectID `json:"manual_more,omitempty"`
	// MustAttacks is how many more attacks the active player must make;
	// MustAttackDeck of them on the monster deck.
	MustAttacks    int `json:"must_attacks,omitempty"`
	MustAttackDeck int `json:"must_attack_deck,omitempty"`
	// MustAttackOneOfCards are the cards the active player must make an
	// additional attack on one of this turn (Boss Rush!, Friendly Ball,
	// Lust for Blood!; 19.241). They name cards, not objects: a boss
	// that comes up uncovered is a new object (R-ZONE-01) and still one
	// of them (owner, 2026-11-24). Only a card the active player can
	// attack now counts (owedTargets): a covered one (R-ZONE-10), or one
	// in a discard, a deck or souls, is none; with none left, the duty
	// ends. An attack on one meets it. It replaced must_attack_one_of
	// (object IDs), which only older records' views hold (ADR 031).
	MustAttackOneOfCards []CardRef `json:"must_attack_one_of_cards,omitempty"`
	// MustAttackMoreOf are the later such duties this turn, each its own
	// list of cards. A new duty does not replace the old one: each stays
	// owed, and the attacker picks the order (S-OFF Attacking, S-DCR
	// #119; Q-82, 19.298). An attack meets one duty that names its card;
	// the next one moves up into MustAttackOneOfCards.
	MustAttackMoreOf [][]CardRef `json:"must_attack_more_of,omitempty"`
	// RandomAttackMade: an attack this turn went to one of the monsters
	// a MustAttackRandom card lists; the duty is met (Q-31).
	RandomAttackMade bool `json:"random_attack_made,omitempty"`
	// DeckAttacks are extra attacks only on the monster deck.
	DeckAttacks int `json:"deck_attacks,omitempty"`
	// AttackNow: an additional attack is owed at once ("must make an
	// additional attack", without "this turn"); no purchase comes first
	// (S-DCR #78, Q-62). Declaring an attack ends it.
	AttackNow bool `json:"attack_now,omitempty"`
	// DeckAttacksMade counts the attacks on the monster deck this turn:
	// Ambush! asks for 2 in total (S-DCR #114, Q-64).
	DeckAttacksMade int `json:"deck_attacks_made,omitempty"`
	// ShopBought counts shop items purchased this turn; FreeShopItem makes
	// the first one cost 0¢ (Credit Card).
	ShopBought   int  `json:"shop_bought,omitempty"`
	FreeShopItem bool `json:"free_shop_item,omitempty"`
	EndDeclared  bool `json:"end_declared,omitempty"`
	DeathEnd     bool `json:"death_end,omitempty"` // the active player died (R-DEATH-16)
	// NextHelpers help the active player's next attack this turn;
	// NextShare also gain its rewards (Sibling Rivalry).
	NextHelpers []PlayerID `json:"next_helpers,omitempty"`
	NextShare   []PlayerID `json:"next_share,omitempty"`
	// MonsterDied: a monster died this turn, so the active player may
	// replace a room (R-TURN-12). RoomReplaced opens a priority window
	// for the new room's abilities.
	MonsterDied  bool `json:"monster_died,omitempty"`
	RoomReplaced bool `json:"room_replaced,omitempty"`
	// LateRooms entered in the end phase: their ↷ and $ abilities wait
	// for the next turn (R-TURN-18).
	LateRooms []ObjectID `json:"late_rooms,omitempty"`
	// entered is true once the current step's automatic work is done.
	Entered bool `json:"entered,omitempty"`
}

// Priority is an open priority window (R-PRIO).
type Priority struct {
	Open   bool     `json:"open"`
	Holder PlayerID `json:"holder"`
	Passes int      `json:"passes"` // passes in a row
	// Deferred: priority goes to Holder once the action queue is empty.
	Deferred bool `json:"deferred,omitempty"`
}

// next returns the player after p in turn order (R-TURN-01).
func (g *Game) next(p PlayerID) PlayerID {
	return PlayerID((int(p) + 1) % len(g.Players))
}

// openWindow gives priority to start (R-PRIO-02, R-PRIO-03).
func (g *Game) openWindow(start PlayerID) {
	if len(g.PendingTriggers) > 0 || len(g.Queue) > 0 {
		// Triggers go on the stack and queued steps happen before anyone
		// gets priority (R-ABIL-14, R-DEATH-10).
		g.Priority = Priority{Deferred: true, Holder: start}
		g.Waiting = Prompt{}
		return
	}
	g.Priority = Priority{Open: true, Holder: start}
	g.Waiting = Prompt{Kind: PromptPriority, Player: start}
}

// openWindowAfter opens a window where p has already passed, e.g. after
// declaring the end of the turn.
func (g *Game) openWindowAfter(p PlayerID) {
	g.openWindow(g.next(p))
	g.Priority.Passes = 1
	g.closeIfAllPassed()
}

// pass moves priority on; when everyone passed in a row the window closes
// (R-PRIO-05).
func (g *Game) pass() {
	g.Priority.Passes++
	if g.closeIfAllPassed() {
		return
	}
	g.Priority.Holder = g.next(g.Priority.Holder)
	g.Waiting = Prompt{Kind: PromptPriority, Player: g.Priority.Holder}
}

func (g *Game) closeIfAllPassed() bool {
	if g.Priority.Passes < len(g.Players) {
		return false
	}
	g.Priority = Priority{}
	g.Waiting = Prompt{}
	if len(g.Stack) > 0 {
		g.resolveTop() // R-STACK-03
		return true
	}
	g.windowClosed()
	return true
}

// windowClosed moves the game on once all players passed with an empty
// stack (R-STACK-07). The stack itself comes in step 4.4.
func (g *Game) windowClosed() {
	switch g.Turn.Step { //nolint:exhaustive // other steps never open a window
	case StepStartTriggers, StepLootWindow:
		switch {
		case g.Turn.DeathEnd:
			// Dead before the action phase: straight to the end phase,
			// the loot step skipped (R-DEATH-16, S-DCR #57).
			g.goTo(StepEndTriggers)
		case g.Turn.Step == StepStartTriggers:
			g.goTo(StepLoot)
		default:
			g.goTo(StepAction)
		}
	case StepAction:
		switch {
		case g.Turn.DeathEnd, g.Turn.EndDeclared:
			// After an active player's death the turn goes to its end phase
			// once the stack has resolved (R-DEATH-16).
			g.goTo(StepEndTriggers)
		case g.Purchase.On:
			g.askPurchase() // R-SHOP-02
		case g.Attack.On && !g.Attack.Started:
			g.askAttackTarget() // R-ATK-02
		case g.Attack.Started:
			g.continueAttack() // R-ATK-11
		default:
			// The action phase only ends when the active player ends it (R-TURN-09).
			g.openWindow(g.Turn.Active)
		}
	case StepEndTriggers:
		g.goTo(StepHandSize)
	case StepRoom:
		g.goTo(StepCleanup)
	}
}

func (g *Game) goTo(s Step) {
	g.Turn.Step = s
	g.Turn.Entered = false
}

// inOpenActionPhase is true when the active player may attack, purchase or
// end the turn: action phase, empty stack (R-TURN-06).
func (g *Game) inOpenActionPhase() bool {
	return g.Turn.Step == StepAction && !g.Turn.EndDeclared && !g.Turn.DeathEnd &&
		!g.Attack.On && !g.Purchase.On && len(g.Stack) == 0
}

// maxRunSteps stops a run loop that never settles; that is always a bug.
// The sims' longest loop was 32 iterations (3000 games and 1500
// challenges, 2026-12-23); the bound is the larger of 10,000 and ten
// times that (ADR 048, Decision 3). Apply recovers the panic.
const maxRunSteps = 10000

// run does automatic work until the engine needs input. When it stops
// on a prompt, the last max HP is brought up to date (R-MECH-21): a save
// leaves it out, so between Apply calls it must be the current max HP,
// or a loaded game would miss a drop the played one sees (EV-16).
func (g *Game) run() { g.runChecked(false) }

// runChecked is run. checked says a checkMaxHP just before it changed
// nothing: the state is as that check left it, so run's first check
// would find the same and is skipped (EV-49).
func (g *Game) runChecked(checked bool) {
	for steps := 0; !g.Over && g.Waiting.Kind == PromptNone; steps++ {
		if steps > maxRunSteps {
			panic("rulesengine: the game does not settle (bug)")
		}
		if !checked {
			g.checkMaxHP()
		}
		checked = false
		g.checkBonusSouls()
		if g.checkWin() {
			return
		}
		// A roll's throw waits for the triggers already waiting: they go on
		// the stack before the die is thrown (19.105).
		throwAfterTriggers := len(g.Queue) > 0 && g.Queue[0].Kind == ActThrow && len(g.PendingTriggers) > 0
		if len(g.Queue) > 0 && !throwAfterTriggers {
			// Start-of-game abilities (Eden) resolve before the roll (R-SETUP-09).
			g.processQueue()
			continue
		}
		if g.FirstRoll != nil {
			g.askFirstThrow()
			continue
		}
		if len(g.PendingTriggers) > 0 {
			g.placeNextTrigger()
			continue
		}
		if g.Priority.Deferred {
			g.openWindow(g.Priority.Holder)
			continue
		}
		if g.Turn.Entered {
			// The step finished its work without asking anything.
			g.advanceFrom(g.Turn.Step)
			continue
		}
		g.Turn.Entered = true
		g.enterStep()
	}
	if !g.Over && !checked {
		g.checkMaxHP()
	}
}

func (g *Game) advanceFrom(s Step) {
	switch s { //nolint:exhaustive // steps with windows advance in windowClosed
	case StepRecharge:
		g.goTo(StepStartTriggers)
	case StepLoot:
		g.goTo(StepLootWindow)
	case StepHandSize:
		g.goTo(StepRoom)
	case StepRoom:
		if g.coopRooms() {
			g.Turn.RoomReplaced = true // the new room's window follows its refill
			return
		}
		if g.Turn.RoomReplaced {
			g.Turn.RoomReplaced = false
			// Only the new room's "enters play" triggers get a window
			// (R-TURN-17, R-TURN-18); with none, nobody has priority
			// (R-TURN-11, 19.268).
			if len(g.Stack) > 0 || len(g.PendingTriggers) > 0 {
				g.openWindow(g.Turn.Active)
				return
			}
		}
		g.goTo(StepCleanup)
	case StepCleanup:
		g.startNextTurn()
	case StepStartTriggers, StepLootWindow, StepAction, StepEndTriggers:
		// These steps move on when their priority window closes; without
		// an open window, give priority again instead of spinning.
		g.openWindow(g.Turn.Active)
	}
}

func (g *Game) enterStep() {
	p := g.Turn.Active
	switch g.Turn.Step {
	case StepRecharge:
		g.endCopiesTillYourTurn(p)
		g.recharge(p)
	case StepStartTriggers:
		g.turnMoment(p) // R-TURN-03
	case StepLoot:
		g.enqueue(Action{Kind: ActLoot, Player: p, Amount: 1 + g.bonus(StatLootStep, p, 0)}) // R-TURN-04
	case StepLootWindow:
		g.openWindow(p)
	case StepAction:
		// The phase adds its one of each (R-TURN-05, R-TURN-07); what an
		// effect gave "this turn" before it stays (19.288).
		g.Turn.LootPlays++
		g.Turn.Attacks++
		g.Turn.Purchases++
		g.openWindow(p)
	case StepEndTriggers:
		g.turnMoment(p) // R-TURN-10
	case StepHandSize:
		if extra := len(g.Players[p].Hand) - g.maxHand(p); extra > 0 {
			g.Waiting = Prompt{Kind: PromptDiscard, Player: p, Count: extra}
		}
	case StepRoom:
		g.askRoomStep(p)
	case StepCleanup:
		g.healAll()
		g.emit(Event{Kind: EvTurnEnded, Player: p})
	}
}

// turnMoment starts the turn's start or end triggers (R-TURN-03,
// R-TURN-10). Its "as" abilities happen first, at once, off the stack;
// their questions are asked before the triggers trigger (R-ABIL-41,
// S-DCR #52, #55). What they gain is there for those triggers (Q-66).
func (g *Game) turnMoment(p PlayerID) {
	if g.doAsAbilities(g.turnEvent(p)) {
		g.enqueue(Action{Kind: ActTurnTriggers, Player: p})
		return
	}
	g.turnTriggers()
}

// turnEvent is the event of the step's turn moment.
func (g *Game) turnEvent(p PlayerID) Event {
	if g.Turn.Step == StepEndTriggers {
		return Event{Kind: EvEndOfTurn, Player: p}
	}
	return Event{Kind: EvStartOfTurn, Player: p}
}

// turnTriggers: the step's triggers trigger and priority passes,
// starting with the active player (R-TURN-03, R-TURN-10).
func (g *Game) turnTriggers() {
	p := g.Turn.Active
	g.emit(g.turnEvent(p))
	g.openWindow(p)
}

func (g *Game) startNextTurn() {
	next := g.next(g.Turn.Active)
	regular := !g.ExtraTurn
	if g.ExtraTurn {
		next, g.ExtraTurn = g.Turn.Active, false
		if g.ExtraTurnsMore > 0 { // the next one waits (Q-59)
			g.ExtraTurnsMore--
			g.ExtraTurn = true
		} else {
			g.ExtraTurnSource = 0
		}
		g.emit(Event{Kind: EvExtraTurn, Player: next})
	}
	// In a challenge the timer ticks before the starting player's next
	// regular turn, skipped or not; an extra turn adds no tick (Q-34).
	if regular && g.roundEndsBefore(next) && g.tickTimer() {
		return
	}
	for range g.Players {
		if g.Players[next].SkipTurns == 0 {
			break
		}
		g.Players[next].SkipTurns--
		if pl := &g.Players[next]; len(pl.SkipSources) > pl.SkipTurns {
			pl.SkipSources = pl.SkipSources[1:] // the oldest skip is used
		}
		g.emit(Event{Kind: EvTurnSkipped, Player: next})
		if regular {
			g.turnTaken(next) // a skipped turn counts as taken (R-TURN-16)
		}
		next, regular = g.next(next), true
		if g.roundEndsBefore(next) && g.tickTimer() {
			return
		}
	}
	if regular {
		g.turnTaken(next)
	}
	g.Turn = Turn{Active: next, Number: g.Turn.Number + 1, Step: StepRecharge}
	g.emit(Event{Kind: EvTurnStarted, Player: g.Turn.Active, Amount: g.Turn.Number})
}

// recharge charges what the active player controls (R-TURN-02).
func (g *Game) recharge(p PlayerID) {
	pl := &g.Players[p]
	if g.bonus(StatNoCharRecharge, p, 0) == 0 {
		g.Object(pl.Character).Charged = true
	}
	if limit := g.rechargeLimit(p); limit > 0 {
		// "You can't recharge more than 1 item during your recharge step."
		var items []ObjectID
		for _, id := range pl.InPlay {
			if o := g.Object(id); o.Role == RoleItem && !o.Charged {
				items = append(items, id)
			}
		}
		if len(items) > limit {
			// The character's recharge has its event now; the item's
			// comes with the answer (19.175).
			g.emit(Event{Kind: EvRecharged, Player: p})
			g.askRecharge(p, items, limit)
			return
		}
		for _, id := range items {
			g.Object(id).Charged = true
		}
		g.emit(Event{Kind: EvRecharged, Player: p})
		return
	}
	for _, id := range pl.InPlay {
		if !g.def(id).OwnRechargeOnly {
			g.Object(id).Charged = true
		}
	}
	g.emit(Event{Kind: EvRecharged, Player: p})
}

// rechargeLimit is how many items p may recharge in their recharge
// step, or 0 for all: the smallest limit on them. A printed limit reads
// through markers (Curse of Fatigue's "1 item", ADR 046); "one item" in
// words is 1 (Heavy Is The Head).
func (g *Game) rechargeLimit(p PlayerID) int {
	limit := 0
	g.eachPart(StatRechargeLimit, p, 0, func(pt Part) {
		if pt.Amount > 0 && (limit == 0 || pt.Amount < limit) {
			limit = pt.Amount
		}
	})
	return limit
}

// askRecharge asks p which of the spent items to recharge, one at a
// time, n in all. Amount keeps the picks left after this one; it is 0
// for the printed limit of 1.
func (g *Game) askRecharge(p PlayerID, items []ObjectID, n int) {
	g.ask(Choice{Purpose: ChooseRecharge, Player: p, Rule: "R-TURN-02", Objects: items, Amount: n - 1}, g.Labels(items))
}

// answerRecharge recharges the picked item; with picks left, it asks
// again. The rest are always more than the picks left: recharge asks
// only when the spent items are more than the limit.
func (g *Game) answerRecharge(c Choice, i int) {
	g.Object(c.Objects[i]).Charged = true
	g.emit(Event{Kind: EvRecharged, Player: c.Player})
	if c.Amount <= 0 {
		return
	}
	g.askRecharge(c.Player, slices.Delete(slices.Clone(c.Objects), i, i+1), c.Amount)
}

// endCopiesTillYourTurn ends p's copies that last till the start of
// their next turn (Undefined).
func (g *Game) endCopiesTillYourTurn(p PlayerID) {
	for _, id := range g.Players[p].InPlay {
		o := g.Object(id)
		o.endCopies(CopyTillYourTurn)
		o.endGains(GainTillYourTurn)
	}
}

// loot draws n loot cards into a hand (R-CARD-06).
func (g *Game) loot(p PlayerID, n int) {
	drawn := 0
	for range n {
		id, ok := g.drawTop(LootDeck)
		if !ok {
			break
		}
		nid := g.move(id, Zone{Kind: ZoneHand}, p)
		g.Players[p].Hand = append(g.Players[p].Hand, nid)
		g.emit(Event{Kind: EvLooted, Player: p, Object: nid, Card: g.Object(nid).Card, Private: true})
		drawn++
	}
	if drawn > 0 && g.Turn.Number > 0 {
		g.emit(Event{Kind: EvLootDone, Player: p, Amount: drawn})
	}
}

// DiscardFromHand puts a loot card from p's hand into the loot discard
// (R-MECH-25). It is for effects: a player whom abilities can't make
// discard keeps the card (Rib of Greed). Costs use discardFromHand.
func (g *Game) DiscardFromHand(p PlayerID, id ObjectID) {
	if g.protectedFromLoss(p) {
		g.emit(Event{Kind: EvPrevented, Player: p, Text: "discard"})
		return
	}
	g.discardFromHand(p, id)
}

// protectedFromLoss: abilities and the death penalty can't make p discard
// loot cards or lose ¢ (Rib of Greed).
func (g *Game) protectedFromLoss(p PlayerID) bool {
	return p != NoPlayer && g.bonus(StatNoForcedLoss, p, 0) > 0
}

func (g *Game) discardFromHand(p PlayerID, id ObjectID) {
	g.Players[p].Hand = remove(g.Players[p].Hand, id)
	nid := g.discard(id, LootDeck)
	g.emit(Event{Kind: EvDiscarded, Player: p, Object: nid, Card: g.Object(nid).Card})
}

// healAll heals every object with HP, dead players too (R-TURN-13).
func (g *Game) healAll() {
	for i := range g.Players {
		g.Players[i].Damage = 0
		g.Players[i].Dead = false // alive again (R-DEATH-19)
		g.Players[i].ExtraLootPlays = 0
		g.Players[i].TimesDamaged = 0
		g.Players[i].Activations, g.Players[i].LootPlayed = 0, 0
		g.Players[i].Rolls, g.Players[i].LastRoll, g.Players[i].LastAttack, g.Players[i].KilledBy = 0, 0, 0, 0
		g.Players[i].GiftDeclines = 0 // the end step is over (R-BARTER-12)
	}
	for _, id := range g.inPlay() {
		if x := g.Object(id).ObjectExtra; x != nil {
			x.Damage, x.HitsThisTurn = 0, 0
		}
	}
	g.Boosts, g.Shields, g.Lingering, g.Markers = nil, nil, nil, nil // till end of turn effects end
	g.RewardChanges = nil
	for _, pl := range g.Players {
		for _, id := range append([]ObjectID{pl.Character}, pl.InPlay...) {
			o := g.Object(id)
			o.endCopies(CopyEndOfTurn)
			o.endGains(GainEndOfTurn)
		}
		g.Players[pl.ID].CopyNextLoot, g.Players[pl.ID].CopySource = false, 0
		g.Players[pl.ID].HelpSource = 0
	}
	for _, id := range g.MonstersInPlay() {
		g.Object(id).endGains(GainEndOfTurn) // a monster's gained abilities (Q-47)
	}
	g.emit(Event{Kind: EvHealed, Player: NoPlayer})
}

// SoulValue is a player's total soul value (R-CARD-21).
func (g *Game) SoulValue(p PlayerID) int {
	total := g.characterSouls(g.Players[p].Character)
	for _, id := range g.Players[p].InPlay {
		total += g.soulsOf(id)
	}
	return total
}

// soulsOf is the soul value of a soul card: its printed value, 0
// without a soul icon (R-CARD-18; a copier that became a soul, S-DCR
// #27). Other cards are no souls.
func (g *Game) soulsOf(id ObjectID) int {
	o := g.Object(id)
	if o.Role != RoleSoul {
		return 0
	}
	if d, ok := g.cards.find(o.Card); ok {
		return d.Soul
	}
	return 0
}

// characterSouls is a character's soul value; it counts, though it is
// not a soul (R-CARD-35).
func (g *Game) characterSouls(id ObjectID) int {
	if d, ok := g.cards.find(g.CardOf(id)); ok {
		return d.Soul
	}
	return 0
}

// checkWin ends the game when players reach the soul target (R-WIN-01 to
// R-WIN-03). It runs between resolutions, without the stack (R-WIN-02).
// In a challenge only its goal wins (R-CHAL-14). In a 2 vs 2 game each
// winner's teammate wins too (R-WIN-07).
func (g *Game) checkWin() bool {
	if g.Challenge != nil {
		return false
	}
	var winners []PlayerID
	for _, pl := range g.Players {
		if g.SoulValue(pl.ID) >= g.WinSouls {
			winners = append(winners, pl.ID)
		}
	}
	if len(winners) == 0 {
		return false
	}
	winners = g.withTeammates(winners)
	g.Over, g.Winners = true, winners
	g.Waiting = Prompt{Kind: PromptGameOver, Player: NoPlayer}
	for _, w := range winners {
		g.emit(Event{Kind: EvGameWon, Player: w})
	}
	return true
}

// PlayerAfter is the player to p's left: next in turn order.
func (g *Game) PlayerAfter(p PlayerID) PlayerID { return g.next(p) }

// PlayerBefore is the player to p's right: previous in turn order.
func (g *Game) PlayerBefore(p PlayerID) PlayerID {
	return PlayerID((int(p) + len(g.Players) - 1) % len(g.Players))
}

// maxHand is p's max hand size: the game's, or a lower cap ("Your max
// hand size is 2", R-TURN-11).
func (g *Game) maxHand(p PlayerID) int {
	limit := g.MaxHand
	for _, id := range g.inPlay() {
		for _, face := range g.facesOf(id) {
			d, ok := g.cards.find(face)
			if !ok {
				continue
			}
			for _, s := range d.Statics {
				if s.Stat == StatHandCap && s.Applies(g, id, p, 0) {
					limit = min(limit, s.amount(g, id))
				}
			}
		}
	}
	return limit
}

// WinGame ends the game with p as the winner: "That player wins." (Mom's
// Heart). In a 2 vs 2 game p's teammate wins too (R-WIN-07). In a
// challenge it does nothing (R-CHAL-14).
func (g *Game) WinGame(p PlayerID) {
	if g.Over || g.Challenge != nil {
		return
	}
	g.Over, g.Winners = true, g.withTeammates([]PlayerID{p})
	g.Waiting = Prompt{Kind: PromptGameOver, Player: NoPlayer}
	for _, w := range g.Winners {
		g.emit(Event{Kind: EvGameWon, Player: w})
	}
}

// askRoomStep lets the active player put a room into discard if a
// monster died this turn (R-TURN-12). A room that put itself into
// discard doesn't count (R-TURN-17).
func (g *Game) askRoomStep(p PlayerID) {
	if !g.Turn.MonsterDied {
		return
	}
	var rooms []ObjectID
	var labels []Msg
	for _, s := range g.Rooms {
		if top, ok := s.TopOf(); ok && g.Object(top).Zone.Kind == ZoneInPlay {
			if stay := g.def(top).NoDiscard; stay != nil && stay(g, top) {
				continue
			}
			rooms = append(rooms, top)
			labels = append(labels, CardOption(g.Object(top).Card))
		}
	}
	if len(rooms) == 0 {
		return
	}
	g.ask(Choice{Purpose: ChooseRoom, Player: p, Rule: "R-TURN-12", Objects: rooms, Question: promptDiscardRoom.Msg()}, append(labels, AskKeep.Msg()))
}

// SkipNextTurn makes player p skip one more of their next turns: "skips
// their next turn" (Famine, Haunted!, Overflow!). source is the object
// whose ability did it, for the view (ADR 037 item 3.17).
func (g *Game) SkipNextTurn(p PlayerID, source ObjectID) {
	pl := &g.Players[p]
	pl.SkipTurns++
	pl.SkipSources = append(pl.SkipSources, source)
}
