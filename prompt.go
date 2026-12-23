package rulesengine

import (
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
)

// PromptKind is what the engine waits for.
type PromptKind int

// The prompt kinds; more come with later steps (ADR 005).
const (
	PromptNone     PromptKind = iota
	PromptPriority            // the player may act or pass (R-PRIO-01)
	PromptDiscard             // the player discards Count loot cards
	PromptGameOver            // nothing more to do
	// PromptChoose asks the player to pick one of Options; Purpose says
	// what for (see Choice).
	PromptChoose
	// PromptOrder asks the player to put Count cards in order, top
	// first, with one IntentOrder (19.16).
	PromptOrder
	// PromptThrow asks the player to throw the die of a roll with
	// IntentThrow; Text names the roll (15.59).
	PromptThrow
)

// Prompt names who must answer and what kind of answer is expected.
type Prompt struct {
	Kind    PromptKind    `json:"kind"`
	Player  PlayerID      `json:"player"`
	Count   int           `json:"count,omitempty"`
	Options []Msg         `json:"options,omitempty"`
	Purpose ChoicePurpose `json:"purpose,omitempty"`
	Text    Msg           `json:"text,omitzero"` // the question, if any
	// Look, if set, is the deck whose top cards the prompt's player looks
	// at while it waits, and how many (20.18). Everyone sees it; only
	// the chooser sees the cards.
	Look *DeckLook `json:"look,omitempty"`
	// Players, on start-of-game choices, are all who may answer now, in
	// seat order: their choices are open at the same time (20.22). Each
	// of them sees their own choice as Player; the rest see the first.
	Players []PlayerID `json:"players,omitempty"`
	// Roller, if set, is whose dice roll the prompt's dice options are
	// for: everyone sees them in that player's dice look (19.301, V-19).
	// Only the view sets it (promptRoller); the state never holds it.
	Roller *PlayerID `json:"roller,omitempty"`
}

// Who lists every player who may answer the prompt now: Players, or
// else Player alone.
func (w Prompt) Who() []PlayerID {
	if len(w.Players) > 0 {
		return w.Players
	}
	return []PlayerID{w.Player}
}

// DeckLook is a look at a deck's top cards: which deck, and how many.
// A saved game keeps it, so both fields may be left out (N-20); the
// treasure deck, 0, is.
type DeckLook struct {
	Deck  DeckKind `json:"deck,omitempty"`
	Count int      `json:"count,omitempty"`
}

// IntentKind is what a player wants to do.
type IntentKind int

// The intents so far.
const (
	IntentPass     IntentKind = iota // pass priority (R-PRIO-05)
	IntentEndTurn                    // declare the end of the turn (R-TURN-06)
	IntentDiscard                    // discard the chosen loot cards
	IntentPlayLoot                   // play the loot card in Objects[0] (R-CARD-08)
	IntentChoose                     // pick option Choice of the prompt
	IntentAttack                     // declare an attack (R-ATK-01)
	IntentPurchase                   // declare a purchase (R-SHOP-01)
	IntentActivate                   // use ability Choice of Objects[0] (R-ABIL-08)
	IntentOrder                      // the cards of an order prompt in Objects, top first
	IntentThrow                      // throw the die of a throw prompt (R-DICE-02)
	// IntentGive offers Amount¢ to the player in Choice, a seat
	// (R-BARTER-05, ADR 041); they accept or decline (ChooseGift).
	IntentGive
)

// Intent is one player's request. The engine checks it against the
// current prompt; nothing changes if it is not allowed.
type Intent struct {
	Player  PlayerID   `json:"player"`
	Kind    IntentKind `json:"kind"`
	Objects []ObjectID `json:"objects,omitempty"`
	Choice  int        `json:"choice,omitempty"`
	// Amount is the ¢ an IntentGive offers (ADR 041, item 2.2).
	Amount int `json:"amount,omitempty"`
}

// intentFields are the fields each kind uses besides Player and Kind,
// from check and apply (ADR 048, Decision 1).
type intentFields struct{ objects, choice, amount bool }

var intentUses = map[IntentKind]intentFields{
	IntentDiscard:  {objects: true},
	IntentPlayLoot: {objects: true},
	IntentChoose:   {choice: true},
	IntentActivate: {objects: true, choice: true},
	IntentOrder:    {objects: true},
	IntentGive:     {choice: true, amount: true},
	// Pass, EndTurn, Attack, Purchase and Throw use none.
}

// canonical returns the intent with only the fields its kind uses:
// Player and Kind always, the rest zero (ADR 048, Decision 1). Objects
// is a copy, so the intent shares nothing with in.
func (in Intent) canonical() Intent {
	use := intentUses[in.Kind]
	out := Intent{Player: in.Player, Kind: in.Kind}
	if use.objects {
		out.Objects = slices.Clone(in.Objects)
	}
	if use.choice {
		out.Choice = in.Choice
	}
	if use.amount {
		out.Amount = in.Amount
	}
	return out
}

// RuleError explains why an intent is not allowed, citing a rule ID.
// Reason is for developers and logs, in English; Say, if set, is the
// same in a few words for the player (15.29, ADR 021). Reason is set on
// every refusal Apply and Step return; inside the engine it is written
// only when read (EV-48): Allowed and Blocked throw most refusals away.
type RuleError struct {
	Rule   string
	Reason string
	Say    Msg
	// format and args make Reason when it is first read (reason).
	format string
	args   []any
}

func (e *RuleError) Error() string { return e.reason() + " (" + e.Rule + ")" }

// reason is Reason, formatted now if it was not yet.
func (e *RuleError) reason() string {
	if e.Reason == "" && e.format != "" {
		return fmt.Sprintf(e.format, e.args...)
	}
	return e.Reason
}

// Msg is the refusal for the player: Say, or "Not usable now" when the
// rule has no words for players (ADR 021).
func (e *RuleError) Msg() Msg {
	if e.Say.IsZero() {
		return refuseNotUsable.Msg()
	}
	return e.Say
}

// refuse is a refusal citing rule; its text is formatted only when read
// (EV-48), so args must be values that do not change: numbers, strings,
// card refs.
func refuse(rule, format string, args ...any) error {
	return &RuleError{Rule: rule, format: format, args: args}
}

// deny is refuse with the words a player reads (15.29).
func deny(rule string, say Msg, format string, args ...any) error {
	return &RuleError{Rule: rule, Say: say, format: format, args: args}
}

// withReason sets Reason of a refusal that leaves the engine: callers
// read the field (EV-48).
func withReason(err error) error {
	var re *RuleError
	if errors.As(err, &re) {
		re.Reason = re.reason()
	}
	return err
}

// Prompt returns what the engine waits for.
func (g *Game) Prompt() Prompt { return g.Waiting }

// PromptFor returns the prompt p answers now: p's own start-of-game
// choice while several are open (20.22), else Prompt.
func (g *Game) PromptFor(p PlayerID) Prompt {
	if i := g.startIndex(p); i >= 0 {
		return g.startPrompt(i)
	}
	return g.Waiting
}

// Apply checks an intent and, if allowed, runs the game until it needs
// input again. It returns what happened, in order. On error the state is
// unchanged. A panic inside is recovered as an *InternalError; the state
// is then as before, or the game is broken and every later call returns
// ErrBroken (ADR 048, Decision 2).
//
// It first clears the fields the intent's kind does not use (see
// canonical); the check, the save log and Step's record and chain all
// see only the clean intent (ADR 048, Decision 1). The caller's value is
// not changed.
func (g *Game) Apply(in Intent) (ev []Event, err error) {
	if g.broken {
		return nil, ErrBroken
	}
	in = in.canonical()
	// A panic is an engine bug: it costs this intent only (ADR 048,
	// Decision 2). The state goes back to before the step. A panic in
	// check changed nothing; the mark is taken after the save log's
	// origin is set or moved forward, so the restore replays to it.
	var before stepMark
	changed := false
	defer func() {
		if v := recover(); v != nil {
			ev, err = nil, g.recoverStep(in, v, debug.Stack(), before, changed)
		}
	}()
	if refused := g.check(in); refused != nil {
		return nil, withReason(refused)
	}
	g.beforeApply()
	before, changed = g.mark(), true
	g.events = nil
	g.checkMaxHP() // the last max HP, also after a load
	g.apply(in)
	g.runChecked(!g.checkMaxHP())
	// Bonus souls and the win are checked whenever the game stops too,
	// not only between automatic steps.
	if !g.Over && g.checkBonusSouls() {
		g.checkWin()
	}
	g.afterApply(in)
	return g.takeEvents(), nil
}

func (g *Game) check(in Intent) error {
	w := g.PromptFor(in.Player)
	if g.Over {
		return refuse("R-WIN-03", "the game is over")
	}
	if in.Kind == IntentGive {
		return g.checkGift(in, w) // its own words for "no priority" (R-BARTER-06)
	}
	if in.Player != w.Player {
		return refuse("R-PRIO-01", "player %d does not have priority; player %d does", in.Player, w.Player)
	}
	switch in.Kind {
	case IntentPass:
		if w.Kind != PromptPriority {
			return refuse("R-PRIO-01", "nothing to pass")
		}
		if g.inOpenActionPhase() && in.Player == g.Turn.Active {
			return refuse("R-TURN-09", "in the action phase the active player ends the turn instead of passing")
		}
	case IntentEndTurn:
		if w.Kind != PromptPriority || !g.inOpenActionPhase() || in.Player != g.Turn.Active {
			return refuse("R-TURN-06", "only the active player can end the turn, in the action phase, with an empty stack")
		}
		if owed := g.owedTargets(); len(owed) > 0 && g.canAttack(in.Player) {
			refs := make([]string, len(owed))
			for i, id := range owed {
				refs[i] = string(g.Object(id).Card)
			}
			return deny("R-ATK-03", refuseMustAttack.Msg(), "this turn you must attack %s first", strings.Join(refs, " or "))
		}
		if g.Turn.MustAttacks > 0 && g.canAttack(in.Player) {
			return deny("R-ATK-03", refuseMustAttack.Msg(), "you must make %d more attacks this turn", g.Turn.MustAttacks)
		}
		if g.randomAttackDue(in.Player) {
			return deny("R-KRAMPUS-13", refuseMustAttack.Msg(), "this turn you must make the random attack first (Q-31)")
		}
	case IntentDiscard:
		if w.Kind != PromptDiscard {
			return refuse("R-TURN-11", "no discard is asked for")
		}
		if len(in.Objects) != w.Count {
			return refuse("R-TURN-11", "discard exactly %d loot cards", w.Count)
		}
		if !g.allInHand(in.Player, in.Objects) {
			return refuse("R-MECH-25", "you can only discard different loot cards from your own hand")
		}
	case IntentPlayLoot:
		if w.Kind != PromptPriority {
			return refuse("R-CARD-08", "loot can only be played with priority")
		}
		if len(in.Objects) != 1 || !contains(g.Players[in.Player].Hand, in.Objects[0]) {
			return refuse("R-CARD-08", "play one loot card from your hand")
		}
		if g.lootPlaysFor(in.Player) < 1 {
			return deny("R-CARD-08", g.noLootSay(in.Player), "no loot play available")
		}
		if err := g.lootPlayable(in.Player, in.Objects[0]); err != nil {
			return err
		}
	case IntentActivate:
		if w.Kind != PromptPriority {
			return refuse("R-ABIL-08", "abilities are used with priority")
		}
		if len(in.Objects) != 1 {
			return refuse("R-ABIL-08", "activate one object's ability")
		}
		if err := g.activatable(in.Player, in.Objects[0], in.Choice); err != nil {
			return err
		}
		if g.locked(in.Player) && g.Object(in.Objects[0]).Role == RoleItem {
			return deny("R-ABIL-12", refuseItemsForbidden.Msg(), "the active player's card forbids activating items on their turn")
		}
	case IntentAttack:
		if w.Kind != PromptPriority || !g.inOpenActionPhase() || in.Player != g.Turn.Active {
			return refuse("R-ATK-01", "only the active player attacks, in the action phase, with an empty stack")
		}
		if g.attacksLeft() < 1 {
			return deny("R-TURN-07", refuseNoAttacks.Msg(), "no attack left this turn")
		}
		if tax := g.attackTax(in.Player); tax > g.Players[in.Player].Cents {
			return deny("R-ABIL-12", refuseAttackCost.Msg(N("n", tax)), "attacking costs %d¢", tax)
		}
	case IntentPurchase:
		if w.Kind != PromptPriority || !g.inOpenActionPhase() || in.Player != g.Turn.Active {
			return refuse("R-SHOP-01", "only the active player purchases, in the action phase, with an empty stack")
		}
		if g.purchasesLeft() < 1 {
			return deny("R-SHOP-05", refuseNoPurchases.Msg(), "no purchase left this turn")
		}
		if g.Turn.AttackNow && g.canAttack(in.Player) {
			return deny("R-ATK-03", refuseMustAttack.Msg(), "the additional attack comes at once, before a purchase (Q-62)")
		}
	case IntentChoose:
		if w.Kind != PromptChoose || g.Choice == nil {
			return refuse("R-PRIO-01", "no choice is asked for")
		}
		if in.Choice < 0 || in.Choice >= len(w.Options) {
			return refuse(g.Choice.Rule, "choose one of the %d options", len(w.Options))
		}
	case IntentOrder:
		if w.Kind != PromptOrder || g.Choice == nil {
			return refuse("R-PRIO-01", "no order is asked for")
		}
		if !samePermutation(in.Objects, g.Choice.Objects) {
			return refuse(g.Choice.Rule, "put all %d cards in order, each once", len(g.Choice.Objects))
		}
	case IntentThrow:
		if w.Kind != PromptThrow || g.Throw == nil {
			return refuse("R-DICE-02", "no throw is asked for")
		}
	case IntentGive: // checked above
	default:
		return refuse("R-PRIO-01", "unknown intent")
	}
	return nil
}

func (g *Game) allInHand(p PlayerID, ids []ObjectID) bool {
	seen := []ObjectID{}
	for _, id := range ids {
		if contains(seen, id) || !contains(g.Players[p].Hand, id) {
			return false
		}
		seen = append(seen, id)
	}
	return true
}

// samePermutation reports whether order holds each of cards exactly once.
func samePermutation(order, cards []ObjectID) bool {
	if len(order) != len(cards) {
		return false
	}
	seen := []ObjectID{}
	for _, id := range order {
		if contains(seen, id) || !contains(cards, id) {
			return false
		}
		seen = append(seen, id)
	}
	return true
}

func (g *Game) apply(in Intent) {
	switch in.Kind {
	case IntentPass:
		g.emit(Event{Kind: EvPassed, Player: in.Player})
		g.pass()
	case IntentEndTurn:
		// Declaring the end passes priority (R-TURN-08): the others may respond.
		g.Turn.EndDeclared = true
		g.openWindowAfter(in.Player)
	case IntentDiscard:
		for _, id := range in.Objects {
			g.discardFromHand(in.Player, id)
		}
		g.Waiting = Prompt{}
	case IntentPlayLoot:
		if g.def(in.Objects[0]).CopiesTapOnPlay {
			refs := g.copyableTapAbilities(in.Player, in.Objects[0])
			labels := make([]Msg, 0, len(refs)+1)
			for _, r := range refs {
				labels = append(labels, g.abilityOption(r))
			}
			g.ask(Choice{Purpose: ChooseCopyAbility, Player: in.Player, Rule: "R-ABIL-04", Objects: []ObjectID{in.Objects[0]}, Abilities: refs, Question: promptCopyAbility.Msg()}, append(labels, AskCancel.Msg()))
			return
		}
		if _, ok := g.lootAbility(in.Objects[0]); ok {
			d := g.def(in.Objects[0])
			g.startActivation(Activation{
				Player: in.Player, Source: in.Objects[0], Loot: true,
				Ability: AbilityRef{Card: d.Ref, Index: lootIndex(d)},
			})
		} else {
			g.playLoot(in.Player, in.Objects[0])
		}
	case IntentActivate:
		g.startActivation(Activation{
			Player: in.Player, Source: in.Objects[0],
			Ability: g.AbilitiesOf(in.Objects[0])[in.Choice],
		})
	case IntentChoose:
		if g.startIndex(in.Player) >= 0 {
			g.focusStart(in.Player) // one of several open at once (20.22)
		}
		g.answer(in.Choice)
	case IntentOrder:
		g.answerOrder(in.Objects)
	case IntentThrow:
		g.throw()
	case IntentGive:
		g.offerGift(in.Player, PlayerID(in.Choice), in.Amount)
	case IntentAttack:
		g.declareAttack(in.Player)
	case IntentPurchase:
		g.declarePurchase(in.Player)
	}
}

func (g *Game) emit(e Event) {
	g.events = append(g.events, e)
	g.collectTriggers(e)
}

// lootPlayable returns why p cannot play the loot card id now, loot
// plays aside, or nil.
func (g *Game) lootPlayable(p PlayerID, id ObjectID) error {
	if g.bonus(StatOneLoot, p, 0) > 0 && g.Players[p].LootPlayed > 0 {
		return deny("R-ABIL-12", refuseOneLoot.Msg(), "only one loot card each turn")
	}
	if g.locked(p) {
		return deny("R-ABIL-12", refuseLootForbidden.Msg(), "the active player's card forbids playing loot on their turn")
	}
	if g.def(id).CopiesTapOnPlay {
		if err := g.nothingToCopy(p, id); err != nil {
			return err
		}
	}
	if ab, ok := g.lootAbility(id); ok {
		return g.targetsAvailable(ab, p, id)
	}
	return nil
}

// lootAbility returns the loot ability of a loot card, if it has one.
func (g *Game) lootAbility(id ObjectID) (Ability, bool) {
	d := g.def(id)
	if i := lootIndex(d); i >= 0 {
		return d.Abilities[i], true
	}
	return Ability{}, false
}

func lootIndex(d *CardDef) int {
	for i, a := range d.Abilities {
		if a.Kind == LootAbility {
			return i
		}
	}
	return -1
}

func (g *Game) takeEvents() []Event {
	out := g.events
	g.events = nil
	return out
}

func contains(list []ObjectID, id ObjectID) bool {
	for _, x := range list {
		if x == id {
			return true
		}
	}
	return false
}

func remove(list []ObjectID, id ObjectID) []ObjectID {
	for i, x := range list {
		if x == id {
			return append(list[:i:i], list[i+1:]...)
		}
	}
	return list
}

// locked: p is not the active player, whose card forbids others to play
// loot or activate items on their turn (Trinity Shield), or another
// player locked everyone else this turn.
func (g *Game) locked(p PlayerID) bool {
	if p != g.Turn.Active && g.bonus(StatLockOthers, g.Turn.Active, 0) > 0 {
		return true
	}
	for _, b := range g.Boosts {
		if b.Stat == StatLockTurn && b.Object == 0 && b.Player != p {
			return true // "Other players can't … till end of turn" (Get Out of Jail Card)
		}
	}
	return false
}
