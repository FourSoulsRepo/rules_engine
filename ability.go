package rulesengine

import "slices"

// AbilityKind is how an ability is used (R-ABIL).
type AbilityKind int

// The ability kinds.
const (
	Activated   AbilityKind = iota // ↷ or $ ability (R-ABIL-08)
	LootAbility                    // on a loot card, done when it resolves (R-ABIL-17)
	Triggered                      // goes on the stack when its trigger happens (R-ABIL-13)
	// AsAbility is "as your turn starts", "as each turn ends": a
	// replacement that happens at once, off the stack, with no priority
	// and no response. Its Trigger names the turn moment; the turn step
	// does it before that moment's triggers (R-ABIL-41, S-DCR #52, #55).
	AsAbility
)

// Ability is one ability of a card, built from blocks: costs, targets,
// effects and, for triggered abilities, a trigger. See the wiki page
// "Effect blocks" for every block with an example.
type Ability struct {
	Kind    AbilityKind
	Text    string // shown to players, e.g. "↷: Gain 3¢."
	Costs   []Cost
	Targets []TargetSpec
	Effects []Effect
	// Note reads the values the ability counts ("equal to the number
	// of …") as it goes on the stack; the effects find them in Ctx.Noted
	// (S-DCR #65, #155; Q-67).
	Note func(c *Ctx) []int
	// ChooseOnStack: the first effect is an Ask asked as the trigger goes
	// on the stack, not on resolution; its answers become the item's
	// targets, so the other players may respond to them (R-ABIL-05,
	// S-DCR #170, Q-75). On resolution that Ask is skipped.
	ChooseOnStack func(c *Ctx, answers []int) []Chosen
	// Trigger says when a Triggered ability triggers, and at which turn
	// moment an AsAbility happens (EvStartOfTurn or EvEndOfTurn only).
	Trigger Trigger
	// Modes are "choose one-" options, picked on activation before the
	// targets (R-ABIL-04). An ability with modes uses the targets and
	// effects of the chosen mode instead of its own.
	Modes []Mode
	// Takes: whom it may take from with no target naming them (15.85).
	Takes Takes
	// Attack: the attack in progress it acts on, if any ("Cancel an
	// attack."); with none it can't be played or used (R-ABIL-40).
	Attack AttackNeed
	// Needs are conditions for using it that are no cost (R-ABIL-07):
	// a limit the card states (OnlyIf) or a thing it acts on that no
	// TargetSpec names (ActsOn). See Need.
	Needs []Need
	// ShownOn, on a lingering ability, says which player's view shows
	// it while it lasts (ADR 037 items 3.17, 3.18); every is true for a
	// game-wide one. nil: no player's (Red Candle's die is on its card).
	ShownOn func(g *Game, l Lingering) (p PlayerID, every bool)
}

// ShownOnController shows a lingering ability on its controller: "they
// gain +1 treasure" (The Mirror).
func ShownOnController(_ *Game, l Lingering) (PlayerID, bool) { return l.Controller, false }

// ShownForEveryone shows a game-wide lingering ability on its controller,
// for every player: "each time a player rolls …" (Lemon Mishap).
func ShownForEveryone(_ *Game, l Lingering) (PlayerID, bool) { return l.Controller, true }

// AttackNeed says which attack in progress an ability acts on, when the
// attack is its target ("Cancel an attack.", R-ABIL-05). With no such
// attack it has no valid target (R-ABIL-40, Q-55, 19.237).
type AttackNeed int

// The attacks an ability may act on.
const (
	NoAttackNeeded           AttackNeed = iota
	NeedsAnAttack                       // "Cancel an attack."
	NeedsYourAttack                     // "Cancel your attack."
	NeedsAttackOnMonster                // "Cancel an attack on a monster."
	NeedsYourAttackOnMonster            // "Cancel your attack on a monster."
)

// AttackFor reports whether an attack in progress fits n for player p.
// An attack is in progress from its declaration (R-ATK-02, R-ATK-04)
// till it ends (R-ATK-14); it is on a monster once its target is a
// monster, a revealed one too (R-ATK-05, Q-24). Only the active player
// attacks (R-ATK-01), so "your attack" is on p's turn.
func (g *Game) AttackFor(n AttackNeed, p PlayerID) bool {
	a := g.Attack
	switch n {
	case NoAttackNeeded:
		return true
	case NeedsAnAttack:
		return a.On
	case NeedsYourAttack:
		return a.On && g.Turn.Active == p
	case NeedsAttackOnMonster:
		return a.On && a.Started && g.Object(a.Target).Role == RoleMonster
	case NeedsYourAttackOnMonster:
		return a.On && a.Started && g.Object(a.Target).Role == RoleMonster && g.Turn.Active == p
	}
	return false
}

// TargetsPlayer reports whether a stack item targets player p or
// something p controls: one of its chosen targets, or the attack it acts
// on. Cancelling an attack targets its attacker, the active player (S-DCR
// #166, R-ABIL-40): "Targets you" cards see it (Gnawed Leaf).
func (g *Game) TargetsPlayer(it StackItem, p PlayerID) bool {
	for _, t := range it.Targets {
		if t.Kind == TargetPlayer || t.Kind == TargetOtherPlayer {
			if t.Player == p {
				return true
			}
			continue
		}
		if t.StackID == 0 && t.Object != 0 && g.Object(t.Object).Controller == p {
			return true
		}
	}
	if it.Ability.Card == "" {
		return false
	}
	ab := g.ability(it.Ability)
	need := ab.Attack
	if len(ab.Modes) > 0 && it.Mode >= 0 && it.Mode < len(ab.Modes) {
		need = ab.Modes[it.Mode].Attack
	}
	return need != NoAttackNeeded && g.Attack.On && g.Turn.Active == p
}

// Takes says whom an ability may take loot cards, ¢, items or souls
// from, or make discard or destroy them, although no target names
// them: it picks the victim as it resolves (15.85). The server then
// asks a player who waits for their turn, so they can still answer.
type Takes int

// Whom an ability may take from.
const (
	TakesNobody      Takes = iota // its targets name every victim
	TakesOthers                   // any player but its controller
	TakesEventPlayer              // the player of the event that triggered it
)

// Need is a condition an ability needs to be used that is no cost: its
// text is not before the colon (R-ABIL-07, 19.242). OnlyIf is a limit
// the card states, refused by R-ABIL-08 ("unless stated"); ActsOn is a
// thing it acts on, a target with no TargetSpec (R-ABIL-05), refused by
// R-ABIL-40 ("no valid target"), so ? Card's copies are checked too.
type Need struct {
	rule string
	say  Key
	ok   func(g *Game, p PlayerID, self ObjectID) bool
}

// OnlyIf is a condition the card states for using the ability: "This
// can't be activated during an attack." (Red Key). say is why not, for
// the player: "Not during an attack". While ok is false, activating it
// is refused by R-ABIL-08, and ? Card does not copy it (19.243).
func OnlyIf(say Key, ok func(g *Game, p PlayerID, self ObjectID) bool) Need {
	return Need{rule: "R-ABIL-08", say: say, ok: ok}
}

// ActsOn is a thing the ability acts on that no TargetSpec names: "a
// monster from under this" (Friendly Ball). While ok is false it has
// no valid target (R-ABIL-40), as an attack it cancels (Attack).
func ActsOn(ok func(g *Game, p PlayerID, self ObjectID) bool) Need {
	return Need{rule: "R-ABIL-40", say: refuseNoTarget, ok: ok}
}

// unmet returns the refusal of a's first need with the rule that fails
// for p and self, or nil.
func (g *Game) unmet(a Ability, rule string, p PlayerID, self ObjectID) error {
	for _, n := range a.Needs {
		if n.rule == rule && !n.ok(g, p, self) {
			return deny(rule, n.say.Msg(), "%s", n.reason())
		}
	}
	return nil
}

// reason is the English reason of a failed need, for developers.
func (n Need) reason() string {
	if n.rule == "R-ABIL-40" {
		return "no valid target"
	}
	return "the card forbids it now (" + n.say.String() + ")"
}

// Mode is one "choose one-" option.
type Mode struct {
	Text    string
	Targets []TargetSpec
	Effects []Effect
	Attack  AttackNeed // as Ability.Attack
}

// Ctx is what an effect sees while it resolves.
type Ctx struct {
	G          *Game
	Controller PlayerID
	Source     ObjectID
	Targets    []Chosen
	// Noted are the values Ability.Note read as it went on the stack.
	Noted []int
	// EventPlayer and EventAmount describe the event that triggered a
	// triggered ability: who rolled, how much damage was taken.
	EventPlayer PlayerID
	EventAmount int
	// EventStack is the stack item the event was about: the roll a
	// "would roll" trigger may change.
	EventStack int
	// EventObject is the object the event was about (a dead monster).
	EventObject ObjectID
	// EventSource is what caused the event, e.g. the monster that dealt damage.
	EventSource ObjectID
	// EventBy is the player who dealt the damage, plus 1 (Event.By).
	EventBy int
	// Order is the answer of an Ask's order question, top first (19.16).
	Order []ObjectID

	// Where the effect is, so an Ask can find it again.
	ref    AbilityRef
	mode   int
	roll   int
	effect int
	// direct: the effect applied is the ability's own effect number
	// effect, not one inside it (19.177).
	direct bool
	// unprinted: an Unprinted or EqualToRoll effect is applying, so the
	// engine's blocks read no markers (num, 32.13).
	unprinted bool
}

// Chosen is one chosen target.
type Chosen struct {
	Kind    TargetKind `json:"kind"`
	Player  PlayerID   `json:"player"`
	Object  ObjectID   `json:"object,omitempty"`
	StackID int        `json:"stack_id,omitempty"`
	// Spent: a cost used this choice up (a discarded card, a given
	// item); it is not checked again on resolution.
	Spent bool `json:"spent,omitempty"`
}

// --- Costs (R-ABIL-07) ---

// Cost is paid when an ability is activated; it must be payable.
type Cost interface {
	canPay(g *Game, p PlayerID, self ObjectID) bool
	pay(g *Game, p PlayerID, self ObjectID)
	label() string
}

type tapCost struct{}

// Tap deactivates the object: the ↷ cost (R-ABIL-10).
func Tap() Cost { return tapCost{} }

func (tapCost) canPay(g *Game, _ PlayerID, self ObjectID) bool { return g.Object(self).Charged }
func (tapCost) pay(g *Game, _ PlayerID, self ObjectID)         { g.Object(self).Charged = false }
func (tapCost) label() string                                  { return "↷" }

type centsCost struct{ n int }

// PayCents pays n¢ to the game's pool (R-MECH-44).
func PayCents(n int) Cost { return centsCost{n} }

func (c centsCost) canPay(g *Game, p PlayerID, self ObjectID) bool {
	return g.Players[p].Cents >= c.amount(g, p, self)
}

func (c centsCost) pay(g *Game, p PlayerID, self ObjectID) {
	n := c.amount(g, p, self)
	g.Players[p].Cents -= n
	g.emit(Event{Kind: EvPaid, Player: p, Amount: n})
}

// amount is the price: "$ items you control cost 1¢ less to activate"
// (Trick Penny) lowers it for items.
func (c centsCost) amount(g *Game, p PlayerID, self ObjectID) int {
	n := g.Num(self, NumText, c.n)
	if g.Object(self).Role != RoleItem {
		return n
	}
	return max(n-g.bonus(StatPaidDiscount, p, 0), 0)
}
func (c centsCost) label() string  { return "pay ¢" }
func (c centsCost) number() Number { return Number{Kind: NumText, Value: c.n} }

type hpCost struct{ n int }

// PayHPCost pays n HP as a cost ("Pay 1{HP}:"); a player at 0 HP dies
// (R-MECH-44).
func PayHPCost(n int) Cost { return hpCost{n} }

func (c hpCost) canPay(g *Game, p PlayerID, self ObjectID) bool {
	return !g.Players[p].Dead && g.PlayerHP(p) >= g.Num(self, NumText, c.n)
}
func (c hpCost) pay(g *Game, p PlayerID, self ObjectID) { g.PayHP(p, g.Num(self, NumText, c.n)) }
func (c hpCost) label() string                          { return "pay HP" }
func (c hpCost) number() Number                         { return Number{Kind: NumText, Value: c.n} }

type destroySelfCost struct{}

// DestroySelf destroys the object as the cost.
func DestroySelf() Cost { return destroySelfCost{} }

func (destroySelfCost) canPay(g *Game, _ PlayerID, self ObjectID) bool { return !g.Eternal(self) }
func (destroySelfCost) pay(g *Game, p PlayerID, self ObjectID)         { g.destroyItem(p, self) }
func (destroySelfCost) label() string                                  { return "destroy this" }

type removeCountersCost struct {
	n         int
	unprinted bool // "Remove a counter": no number of the text
}

// RemoveCounters removes n counters of any kind from the object:
// "Remove 2 counters from this:" (R-MECH-12, S-DCR #74). With several
// kinds the player picks which as they activate (Activation.Counters).
func RemoveCounters(n int) Cost { return removeCountersCost{n: n} }

// RemoveACounter is "Remove a counter from this:", RemoveCounters(1)
// with its 1 in words: CardNumbers lists none, and markers leave it 1
// (ADR 046).
func RemoveACounter() Cost { return removeCountersCost{n: 1, unprinted: true} }

func (c removeCountersCost) canPay(g *Game, _ PlayerID, self ObjectID) bool {
	return g.Object(self).AnyCounters() >= c.amount(g, self)
}

// amount is how many counters it removes from self now (ADR 046).
func (c removeCountersCost) amount(g *Game, self ObjectID) int {
	if c.unprinted {
		return c.n
	}
	return g.Num(self, NumText, c.n)
}

func (c removeCountersCost) pay(g *Game, p PlayerID, self ObjectID) { c.payPicked(g, p, self, nil) }

// payPicked removes the picked kinds, then the rest that is forced.
func (c removeCountersCost) payPicked(g *Game, p PlayerID, self ObjectID, picks []string) {
	g.removeCounterKinds(self, p, counterTake(g.Object(self).CounterKinds(), c.amount(g, self), picks))
}
func (c removeCountersCost) label() string { return "remove counters" }
func (c removeCountersCost) number() Number {
	if c.unprinted {
		return Number{} // CardNumbers skips a 0
	}
	return Number{Kind: NumText, Value: c.n}
}

// --- Targets (R-ABIL-04 to R-ABIL-06, R-ABIL-40) ---

// TargetKind is what a target may be.
type TargetKind int

// The target kinds.
const (
	TargetPlayer          TargetKind = iota // a player, dead ones too (R-07 #4)
	TargetMonster                           // a monster in play
	TargetMonsterOrPlayer                   // either
	TargetItem                              // an item a player controls
	TargetDiceRoll                          // a dice roll on the stack
	TargetOtherPlayer                       // a player other than you
	TargetStackAbility                      // a ↷ or $ ability of an item, or a loot being played, on the stack
	TargetCurse                             // a curse a player has
	TargetYourItem                          // an item you control
	TargetYourHandCard                      // a loot card in your hand (for costs)
	TargetItemOrSoul                        // an item or a soul a player controls
	TargetStackTrigger                      // a triggered ability on the stack (Dead Weight)
)

// TargetSpec says what to choose; the engine always asks (ADR 005).
// Where, if set, narrows the options further; self is the ability's own
// object (the loot card, for a loot ability).
type TargetSpec struct {
	Kind  TargetKind
	Where func(g *Game, self ObjectID, c Chosen) bool
}

// Choose builds a target spec: Choose(TargetMonsterOrPlayer).
func Choose(k TargetKind) TargetSpec { return TargetSpec{Kind: k} }

// ChooseWhere builds a target spec with a filter: "the player with the
// most souls".
func ChooseWhere(k TargetKind, where func(g *Game, self ObjectID, c Chosen) bool) TargetSpec {
	return TargetSpec{Kind: k, Where: where}
}

// --- Effects ---

// Effect does one thing when an ability resolves, by queueing actions or
// putting things on the stack, so replacements and choices apply.
type Effect interface {
	apply(c *Ctx)
}

// EffectFunc is a custom effect for a card the blocks do not cover.
type EffectFunc func(c *Ctx)

func (f EffectFunc) apply(c *Ctx) { f(c) }

type lootEffect struct{ n int }

// Loot makes the controller loot n (R-CARD-06).
func Loot(n int) Effect { return lootEffect{n} }

func (e lootEffect) apply(c *Ctx) {
	c.G.enqueue(Action{Kind: ActLoot, Player: c.Controller, Amount: c.num(NumLoot, e.n)})
}
func (e lootEffect) numbers() []Number { return []Number{{Kind: NumLoot, Value: e.n}} }

type gainCentsEffect struct{ n int }

// GainCents gives the controller n¢ (R-MECH-36).
func GainCents(n int) Effect { return gainCentsEffect{n} }

func (e gainCentsEffect) apply(c *Ctx) {
	c.G.enqueue(Action{Kind: ActGainCents, Player: c.Controller, Amount: c.num(NumCents, e.n)})
}
func (e gainCentsEffect) numbers() []Number { return []Number{{Kind: NumCents, Value: e.n}} }

type loseCentsEffect struct{ n int }

// LoseCents takes n¢ from the controller (R-MECH-42).
func LoseCents(n int) Effect { return loseCentsEffect{n} }

func (e loseCentsEffect) apply(c *Ctx) {
	c.G.enqueue(Action{Kind: ActLoseCents, Player: c.Controller, Amount: c.num(NumText, e.n)})
}
func (e loseCentsEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type gainTreasureEffect struct{ n int }

// GainTreasure gives the controller the top n treasure cards (R-CARD-02).
func GainTreasure(n int) Effect { return gainTreasureEffect{n} }

func (e gainTreasureEffect) apply(c *Ctx) {
	c.G.enqueue(Action{Kind: ActGainTreasure, Player: c.Controller, Amount: c.num(NumText, e.n)})
}
func (e gainTreasureEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type damageEffect struct{ n, target int }

// DealDamage puts n damage on the stack aimed at target number t
// (R-MECH-15). DealDamage(n, You) is "take n damage" (R-MECH-18).
func DealDamage(n, t int) Effect { return damageEffect{n, t} }

func (e damageEffect) apply(c *Ctx) {
	if e.n <= 0 {
		return // nobody deals or takes 0 damage (R-MECH-20)
	}
	t := c.target(e.target)
	tgt := Target{Object: t.Object}
	if t.Kind == TargetPlayer {
		tgt = Target{Player: t.Player, IsPlayer: true}
	}
	n := c.num(NumDamage, e.n)
	c.G.push(StackItem{Kind: StackDamage, Controller: c.Controller, Source: c.Source, Amount: n, Label: eventDamage.Msg(), Target: tgt})
}
func (e damageEffect) numbers() []Number { return []Number{{Kind: NumDamage, Value: e.n}} }

type extraLootEffect struct{ n int }

// AddLootPlays gives the controller n more loot plays this turn.
func AddLootPlays(n int) Effect { return extraLootEffect{n} }

func (e extraLootEffect) apply(c *Ctx) {
	n := c.num(NumText, e.n)
	if c.Controller == c.G.Turn.Active {
		c.G.Turn.LootPlays += n
	} else {
		c.G.Players[c.Controller].ExtraLootPlays += n
	}
}
func (e extraLootEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type rerollEffect struct{ target int }

// RerollRoll rerolls a dice roll on the stack: the same roll gets a new
// result (R-MECH-47).
func RerollRoll(t int) Effect { return rerollEffect{t} }

func (e rerollEffect) apply(c *Ctx) {
	c.G.Reroll(c.Targets[e.target].StackID)
}

// RollTable maps roll results to effects: index 0 is a roll of 1.
type RollTable [6][]Effect

type rollEffect struct{ table RollTable }

// Roll makes the controller roll; when the roll resolves, the effects for
// its result happen (R-ABIL-24).
func Roll(t RollTable) Effect { return rollEffect{t} }

func (e rollEffect) apply(c *Ctx) {
	c.G.push(StackItem{
		Kind: StackRoll, Controller: c.Controller, Source: c.Source, Label: eventRoll.Msg(),
		RollFor: c.ref, Mode: c.mode, Targets: c.Targets,
		EventPlayer: c.EventPlayer, EventAmount: c.EventAmount, EventStack: c.EventStack, EventObject: c.EventObject, EventSource: c.EventSource, EventBy: c.EventBy,
	})
}

type rollTimesEffect struct {
	n func(c *Ctx) int
	t RollTable
}

// RollTimes rolls n(c) times on one table: "roll 3x instead" (Bomb Bum).
func RollTimes(n func(c *Ctx) int, t RollTable) Effect { return rollTimesEffect{n, t} }

func (e rollTimesEffect) apply(c *Ctx) {
	for range e.n(c) {
		rollEffect{e.t}.apply(c)
	}
}

// Results fills a roll table: Results(1, 2, Loot(1)) for "1-2: Loot 1".
func (t RollTable) Results(from, to int, effects ...Effect) RollTable {
	for r := from; r <= to; r++ {
		t[r-1] = effects
	}
	return t
}

// --- More effects (step 5.3) ---

type rechargeSelfEffect struct{}

// RechargeSelf recharges the ability's own object (R-MECH-22).
func RechargeSelf() Effect { return rechargeSelfEffect{} }

func (rechargeSelfEffect) apply(c *Ctx) {
	o := c.G.Object(c.Source)
	if o.Zone.Kind != ZoneInPlay || o.Charged {
		return
	}
	o.Charged = true
	c.G.emit(Event{Kind: EvRecharged, Player: c.Controller, Object: c.Source, Card: o.Card})
}

type addCounterEffect struct{ n int }

// AddCounters puts n counters on the ability's own object.
func AddCounters(n int) Effect { return addCounterEffect{n} }

func (e addCounterEffect) apply(c *Ctx) {
	o := c.G.Object(c.Source)
	if o.Zone.Kind != ZoneInPlay {
		return
	}
	n := c.num(NumText, e.n)
	o.addCounters("", n)
	c.G.emit(Event{Kind: EvCounters, Player: c.Controller, Object: c.Source, Card: o.Card, Amount: n})
}
func (e addCounterEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type modifyRollEffect struct{ n, target int }

// ModifyRoll adds n (or subtracts, if negative) to a dice roll on the
// stack; a result stays between 1 and 6 (R-DICE-01, R-DICE-04).
func ModifyRoll(n, t int) Effect { return modifyRollEffect{n, t} }

func (e modifyRollEffect) apply(c *Ctx) {
	id, n := c.Targets[e.target].StackID, c.num(NumText, e.n)
	for i := range c.G.Stack {
		if it := &c.G.Stack[i]; it.ID == id {
			it.setRoll(it.Roll + n)
			c.G.emit(Event{Kind: EvRollChanged, Player: it.Controller, Amount: it.Roll, Source: c.Source, StackID: it.ID})
		}
	}
}

func (e modifyRollEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type becomeSoulEffect struct{}

// BecomeSoul turns the ability's own object into a soul of its
// controller; as a soul it has no abilities (R-CARD-18).
func BecomeSoul() Effect { return becomeSoulEffect{} }

func (becomeSoulEffect) apply(c *Ctx) {
	o := c.G.Object(c.Source)
	if id, d, ok := c.G.ThisInDiscard(c.Source); ok && d == MonsterDeck && c.G.kindOf(id) == EventCard {
		// An event is in discard while its abilities resolve: "This
		// becomes a soul. Gain it." takes it from there (Q-78).
		c.G.gainSoulFromDiscard(id, d, c.Controller)
		return
	}
	if o.Zone.Kind == ZoneInPlay && o.Role == RoleEvent && eventSlot(o.Zone) {
		// An event in a monster or minion slot: "This becomes a soul. Gain
		// it." (Holy Chest); its slot is refilled or removed.
		g := c.G
		if !g.CanGainSouls(c.Controller) {
			return // it goes to discard like any event
		}
		g.removeFromSlot(c.Source)
		nid := g.move(c.Source, Zone{Kind: ZoneInPlay}, c.Controller)
		g.Object(nid).Role = RoleSoul
		g.Players[c.Controller].InPlay = append(g.Players[c.Controller].InPlay, nid)
		g.emit(Event{Kind: EvGainedSoul, Player: c.Controller, Object: nid, Card: g.Object(nid).Card, Prev: c.Source})
		g.RefillSlots()
		return
	}
	// An item the player controls that "becomes a soul" was gained as an
	// item: that is no gaining a soul, so Curse of the Soulless doesn't
	// stop it (S-DCR #26, Q-60).
	if o.Zone.Kind != ZoneInPlay || o.Controller != c.Controller {
		return
	}
	o.Role, o.Charged, o.Counters, o.NoAbilities = RoleSoul, false, nil, true
	c.G.emit(Event{Kind: EvGainedSoul, Player: c.Controller, Object: c.Source, Card: o.Card, Text: TextBecameSoul})
}

type gainThisSoulEffect struct{}

// GainThisSoul is "This becomes a soul. Gain it." on a card its own
// ability destroyed (Pandora's Box, Experimental Treatment): the
// ability's source, followed into its discard, becomes a soul of the
// controller. A copy's source is the copier: the copier becomes the
// soul, worth its own soul value (S-DCR #27, Q-61, 19.256). As a soul
// it keeps its abilities (R-CARD-38).
func GainThisSoul() Effect { return gainThisSoulEffect{} }

func (gainThisSoulEffect) apply(c *Ctx) {
	if id, d, ok := c.G.ThisInDiscard(c.Source); ok {
		c.G.gainSoulFromDiscard(id, d, c.Controller)
	}
}

type stealCentsEffect struct{ n, target int }

// StealCents takes up to n¢ from the target player and gives them to
// the controller (R-MECH-38).
func StealCents(n, t int) Effect { return stealCentsEffect{n, t} }

func (e stealCentsEffect) apply(c *Ctx) {
	c.G.enqueue(Action{Kind: ActStealCents, Player: c.Controller, From: c.target(e.target).Player, Amount: c.num(NumText, e.n)})
}
func (e stealCentsEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type boostEffect struct {
	player, monster Stat // the stat for a player or a monster target
	n, target       int
}

// GainATKThisTurn gives a player or monster +n ATK till end of turn
// (R-TURN-13 ends it).
func GainATKThisTurn(n, t int) Effect { return boostEffect{StatPlayerATK, StatMonsterATK, n, t} }

// GainHPThisTurn gives a player or monster +n HP till end of turn.
func GainHPThisTurn(n, t int) Effect { return boostEffect{StatPlayerHP, StatMonsterHP, n, t} }

// GainRollBonusThisTurn gives a player +n to their dice rolls till end
// of turn; it applies as each roll resolves (R-DICE-06).
func GainRollBonusThisTurn(n, t int) Effect { return boostEffect{StatRoll, StatRoll, n, t} }

func (e boostEffect) apply(c *Ctx) {
	t, n := c.target(e.target), c.numberNow(e.number())
	b := Boost{Stat: e.monster, Player: NoPlayer, Object: t.Object, Amount: n, Source: c.Source}
	if t.Kind == TargetPlayer {
		b = Boost{Stat: e.player, Player: t.Player, Amount: n, Source: c.Source}
	}
	c.G.Boosts = append(c.G.Boosts, b)
	c.G.emit(Event{Kind: EvBoosted, Player: b.Player, Object: b.Object, Amount: n, Text: b.Stat.String()})
}

// number is the boost's printed amount, a stat number of its player
// stat whatever the target (ADR 046).
func (e boostEffect) number() Number    { return Number{Kind: NumStat, Value: e.n, Stat: e.player} }
func (e boostEffect) numbers() []Number { return []Number{e.number()} }

// IncreaseDamageTaken makes each instance of damage player p would take
// this turn n more: "Damage you would take is increased by 1 till end
// of turn" (Ghostly Trickery, R-TRICK-13). Several add up (Q-46).
// source is the object whose ability did it (V-41).
func (g *Game) IncreaseDamageTaken(p PlayerID, n int, source ObjectID) {
	g.Boosts = append(g.Boosts, Boost{Stat: StatDamageTaken, Player: p, Amount: n, Source: source})
	g.emit(Event{Kind: EvBoosted, Player: p, Amount: n, Text: StatDamageTaken.String(), Source: source})
}

type shieldEffect struct {
	n, target int
	pool      bool // "the next n damage", over several hits (Q-58)
}

// PreventNextDamage prevents the next instance of damage the target
// would take this turn (R-MECH-46).
func PreventNextDamage(t int) Effect { return shieldEffect{target: t} }

// PreventDamage prevents the next n damage the target would take this
// turn, over as many hits as it takes: "Prevent the next 2 damage"
// (S-DCR #6, Q-58).
func PreventDamage(n, t int) Effect { return shieldEffect{n: n, target: t, pool: true} }

// PreventOfThatDamage is "prevent n of that damage" in a "would take
// damage" trigger: it lowers the damage on the stack the trigger saw.
// Damage already gone, prevented or cancelled, takes nothing (Q-71).
func PreventOfThatDamage(n int) Effect {
	return Numbered(EffectFunc(func(c *Ctx) {
		g := c.G
		for i := range g.Stack {
			if it := &g.Stack[i]; it.ID == c.EventStack && it.Kind == StackDamage {
				prevented := min(c.num(NumText, n), it.Amount)
				it.Amount -= prevented
				g.emit(Event{Kind: EvPrevented, Player: it.Target.player(), Object: it.Target.Object, Amount: prevented, Source: c.Source})
				if it.Amount == 0 {
					g.CancelStackItem(it.ID)
				}
				return
			}
		}
	}), Number{Kind: NumText, Value: n})
}

// PreventInstance is "prevent the next instance of up to n damage": one
// hit, the rest of it is taken (Guppy's Paw, V. The Hierophant).
func PreventInstance(n, t int) Effect { return shieldEffect{n: n, target: t} }

func (e shieldEffect) apply(c *Ctx) {
	t, n := c.target(e.target), c.num(NumText, e.n)
	s := Shield{Target: Target{Object: t.Object}, Amount: n, Source: c.Source, Pool: e.pool}
	if t.Kind == TargetPlayer {
		s.Target = Target{Player: t.Player, IsPlayer: true}
	}
	c.G.Shields = append(c.G.Shields, s)
	c.G.emit(Event{Kind: EvShielded, Player: s.Target.Player, Object: s.Target.Object, Amount: n})
}
func (e shieldEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type rechargeEffect struct{ target int }

// RechargeTarget recharges the target item ("Recharge an item").
func RechargeTarget(t int) Effect { return rechargeEffect{t} }

func (e rechargeEffect) apply(c *Ctx) { c.G.Recharge(c.target(e.target).Object) }

type rechargeAllEffect struct{ target int }

// RechargeItemsOf recharges each item the target player controls.
func RechargeItemsOf(t int) Effect { return rechargeAllEffect{t} }

func (e rechargeAllEffect) apply(c *Ctx) {
	for _, id := range c.G.Players[c.target(e.target).Player].InPlay {
		if c.G.Object(id).Role == RoleItem {
			c.G.Recharge(id)
		}
	}
}

// Recharge turns an object in play upright (R-MECH-22).
func (g *Game) Recharge(id ObjectID) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || o.Charged || g.def(id).OwnRechargeOnly {
		return
	}
	o.Charged = true
	g.emit(Event{Kind: EvRecharged, Player: o.Controller, Object: id, Card: o.Card})
}

// Deactivate turns a charged object in play sideways, with its event:
// "deactivate a character or item" by a card effect (19.176).
func (g *Game) Deactivate(id ObjectID) {
	o := g.Object(id)
	if o.Zone.Kind != ZoneInPlay || !o.Charged {
		return
	}
	o.Charged = false
	g.emit(Event{Kind: EvDeactivated, Player: o.Controller, Object: id, Card: o.Card})
}

type killEffect struct{ target int }

// Kill kills the target player or monster: its death goes on the stack
// (R-MECH-23, R-DEATH-01).
func Kill(t int) Effect { return killEffect{t} }

func (e killEffect) apply(c *Ctx) {
	t := c.target(e.target)
	if t.Kind == TargetPlayer {
		c.G.KillPlayer(t.Player, c.Controller)
		return
	}
	c.G.killObject(t.Object, c.Controller, c.Source) // eternal: R-DEATH-03; boss armor: R-CHAL-05
}

// You is the target index that means the ability's controller, for text
// without a target: DealDamage(1, You) is "Take 1 damage". This means
// the ability's own object: PreventNextDamage(This).
const (
	You  = -1
	This = -2
)

// target returns chosen target t, or the controller for You.
func (c *Ctx) target(t int) Chosen {
	if t == You {
		return Chosen{Kind: TargetPlayer, Player: c.Controller}
	}
	if t == This {
		return Chosen{Kind: TargetMonster, Player: NoPlayer, Object: c.Source}
	}
	return c.Targets[t]
}

// effectsOf returns the effects that run for an ability: those of the
// chosen mode, or of a roll result.
func (g *Game) effectsOf(src ObjectID, ref AbilityRef, mode, roll int) []Effect {
	ab := g.ability(ref)
	effects := ab.Effects
	if len(ab.Modes) > 0 {
		effects = ab.Modes[mode].Effects
	}
	if roll > 0 {
		if r, ok := findRoll(effects); ok {
			return g.markedTable(src, r.table)[roll-1]
		}
		return nil
	}
	return effects
}

// findRoll finds the roll effect of an ability, also inside effects that
// wrap others (DestroyThis(Roll(…))).
func findRoll(effects []Effect) (rollEffect, bool) {
	for _, e := range effects {
		switch x := e.(type) {
		case rollEffect:
			return x, true
		case rollTimesEffect:
			return rollEffect{x.t}, true
		case destroySelfThen:
			if r, ok := findRoll(x.then); ok {
				return r, true
			}
		case eachPlayerEffect:
			if r, ok := findRoll(x.effects); ok {
				return r, true
			}
		case askEffect:
			if x.roll != nil {
				return rollEffect{*x.roll}, true
			}
		}
	}
	return rollEffect{}, false
}

type cancelEffect struct{ target int }

// CancelTarget cancels the target stack item: "Cancel the ↷ or $
// ability of an item or a loot being played".
func CancelTarget(t int) Effect { return cancelEffect{t} }

func (e cancelEffect) apply(c *Ctx) { c.G.CancelStackItem(c.target(e.target).StackID) }

type destroyEffect struct{ target int }

// DestroyTarget destroys the target item or curse (R-MECH-23).
func DestroyTarget(t int) Effect { return destroyEffect{t} }

func (e destroyEffect) apply(c *Ctx) {
	// The item may have changed hands since it was chosen (Decoy); it is
	// still the same target, destroyed under its current controller.
	t := c.target(e.target)
	c.G.DestroyObject(c.G.Object(t.Object).Controller, t.Object)
}

type eachPlayerEffect struct {
	effects []Effect
	others  bool
}

// EachPlayer runs the effects once for each player, in turn order from
// the controller, as if that player controlled them (R-MECH-27): "Each
// player gains 1¢" is EachPlayer(GainCents(1)). Damage to You goes on
// the stack in reverse order, so it resolves in turn order (R-MECH-28).
func EachPlayer(effects ...Effect) Effect { return eachPlayerEffect{effects: effects} }

func (e eachPlayerEffect) apply(c *Ctx) {
	order := c.G.turnOrderFrom(c.Controller)
	damage := false
	for _, x := range e.effects {
		if _, ok := x.(damageEffect); ok {
			damage = true
		}
	}
	if damage {
		slices.Reverse(order)
	}
	for _, p := range order {
		if e.others && p == c.Controller {
			continue
		}
		each := *c
		each.Controller = p
		each.Do(e.effects...)
	}
}

// EachMonsterTakesDamage puts n damage on the stack for each monster in
// play. The active player picks the order they resolve in, or keeps slot
// order (R-MECH-29): with death triggers, order matters.
func EachMonsterTakesDamage(n int) Effect {
	monsters := func(c *Ctx, _ []int) []ObjectID { return c.G.MonstersInPlay() }
	active := func(c *Ctx) PlayerID { return c.G.Turn.Active }
	return Numbered(Ask(func(c *Ctx, a []int) {
		order := Ordered(monsters(c, nil), a)
		// The first in the order resolves first: it goes on the stack last.
		for i := len(order) - 1; i >= 0; i-- {
			c.G.push(StackItem{Kind: StackDamage, Controller: c.Controller, Source: c.Source, Amount: c.num(NumDamage, n), Label: eventDamage.Msg(), Target: Target{Object: order[i]}})
		}
	}, OrderQuestions(promptDamageOrder, askRestInSlotOrder, 0, 8, active, monsters)...), Number{Kind: NumDamage, Value: n})
}

type addAttacksEffect struct{ n, target int }

// AddAttacks lets the target player attack n more times this turn, if
// it is their turn: "may attack an additional time this turn".
func AddAttacks(n, t int) Effect { return addAttacksEffect{n, t} }

func (e addAttacksEffect) apply(c *Ctx) {
	if c.target(e.target).Player == c.G.Turn.Active {
		c.G.Turn.Attacks += c.num(NumText, e.n)
	}
}
func (e addAttacksEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

type sunEffect struct{}

// ThisToLootBottomExtraTurn puts the loot card on the bottom of the loot
// deck; if it does and it is the controller's turn, they take an extra
// turn after this one (The Sun).
func ThisToLootBottomExtraTurn() Effect { return sunEffect{} }

func (sunEffect) apply(c *Ctx) {
	g := c.G
	if g.Object(c.Source).Zone.Kind != ZoneStack {
		return
	}
	// A copy resolving first (Blank Card) takes the card off the stack:
	// the loot's own item goes with it.
	for _, it := range g.Stack {
		if it.Kind == StackLoot && it.Source == c.Source {
			g.Stack = slices.DeleteFunc(g.Stack, func(x StackItem) bool { return x.ID == it.ID })
			break
		}
	}
	nid := g.move(c.Source, DeckZone(LootDeck), NoPlayer)
	g.Decks[LootDeck] = append([]ObjectID{nid}, g.Decks[LootDeck]...)
	g.emit(Event{Kind: EvMovedToDeck, Player: c.Controller, Object: nid, Card: g.Object(nid).Card, Text: DeckText(LootDeck, DeckTextBottom)})
	if c.Controller == g.Turn.Active {
		if g.ExtraTurn {
			g.ExtraTurnsMore++ // extra turns stack (Q-59)
		}
		g.ExtraTurn, g.ExtraTurnSource = true, c.Source
	}
}

type preventDeathEffect struct{ full bool }

// PreventYourDeath removes the controller's death from the stack and
// heals them to 1 HP (R-MECH-46): "Prevent death".
func PreventYourDeath() Effect { return preventDeathEffect{} }

// PreventYourDeathHealFull is PreventYourDeath that heals to full HP:
// "prevent death, heal to full HP". The heal is one event.
func PreventYourDeathHealFull() Effect { return preventDeathEffect{full: true} }

func (e preventDeathEffect) apply(c *Ctx) {
	g := c.G
	for _, it := range g.Stack {
		if it.Kind == StackDeath && it.Target.IsPlayer && it.Target.Player == c.Controller {
			g.CancelStackItem(it.ID)
			pl := &g.Players[c.Controller]
			left := 0
			if !e.full {
				maxHP := g.PlayerHP(c.Controller) + pl.Damage
				left = min(pl.Damage, max(maxHP-1, 0))
			}
			g.emit(Event{Kind: EvPrevented, Player: c.Controller, Text: "death"})
			// The HP given back shows as a heal (19.2).
			g.HealPlayer(c.Controller, pl.Damage-left)
			return
		}
	}
}

// NotThis is a target filter: anything but the ability's own object
// ("another item").
func NotThis(_ *Game, self ObjectID, c Chosen) bool { return c.Object != self }

// Rechargeable is the one rule for "recharge an item" pickers: a
// deactivated item with a ↷ ability. A passive or paid item has nothing
// to recharge (19.95, 19.146).
func Rechargeable(g *Game, id ObjectID) bool {
	o := g.Object(id)
	return o.Role == RoleItem && !o.Charged && g.HasTap(id)
}

// Deactivatable is the one rule for "deactivate an item" pickers: a
// charged item with a ↷ ability (Q-25, 19.146).
func Deactivatable(g *Game, id ObjectID) bool {
	o := g.Object(id)
	return o.Role == RoleItem && o.Charged && g.HasTap(id)
}

// HasTap is the one rule for "has a ↷ ability": its own card or any
// card whose abilities it has (Golden Trinket, Glitch; 19.150).
func (g *Game) HasTap(id ObjectID) bool {
	for _, face := range g.facesOf(id) {
		if d, ok := g.cards.find(face); ok && d.Tap {
			return true
		}
	}
	return false
}

// RechargeableItem is a target filter: a Rechargeable item.
func RechargeableItem(g *Game, _ ObjectID, c Chosen) bool { return Rechargeable(g, c.Object) }

// CapNextDamage reduces the next instance of damage the target takes
// this turn to at most n: "is reduced to 1".
func CapNextDamage(n, t int) Effect { return capEffect{n, t} }

type capEffect struct{ n, target int }

func (e capEffect) apply(c *Ctx) {
	t, n := c.target(e.target), c.num(NumText, e.n)
	s := Shield{Target: Target{Object: t.Object}, Cap: n, Source: c.Source}
	if t.Kind == TargetPlayer {
		s.Target = Target{Player: t.Player, IsPlayer: true}
	}
	c.G.Shields = append(c.G.Shields, s)
	c.G.emit(Event{Kind: EvShielded, Player: s.Target.Player, Object: s.Target.Object, Amount: n, Text: "cap"})
}
func (e capEffect) numbers() []Number { return []Number{{Kind: NumText, Value: e.n}} }

// EachOtherPlayer is EachPlayer without the controller.
func EachOtherPlayer(effects ...Effect) Effect {
	return eachPlayerEffect{effects: effects, others: true}
}

// DestroyThis destroys the ability's own object as an effect and runs
// then only if it was destroyed: "↷: Destroy this. If you do, …".
func DestroyThis(then ...Effect) Effect { return destroySelfThen{then} }

type destroySelfThen struct{ then []Effect }

func (e destroySelfThen) apply(c *Ctx) {
	if c.G.DestroyObject(c.Controller, c.Source) {
		c.Do(e.then...)
	}
}

type rerollItemEffect struct{ target int }

// RerollTarget rerolls the target item (R-MECH-48).
func RerollTarget(t int) Effect { return rerollItemEffect{t} }

func (e rerollItemEffect) apply(c *Ctx) { c.G.RerollItem(c.target(e.target).Object) }

// chosenCost is a cost paid with something chosen on activation, like a
// target (R-ABIL-07): "Discard a loot card:".
type chosenCost interface {
	payChosen(g *Game, p PlayerID, chosen []Chosen)
}

type discardChosenCost struct{ target int }

// DiscardChosen discards the hand card chosen as target t, as a cost:
// Targets: Choose(TargetYourHandCard), Costs: DiscardChosen(0).
func DiscardChosen(t int) Cost { return discardChosenCost{t} }

func (discardChosenCost) canPay(g *Game, p PlayerID, _ ObjectID) bool {
	return len(g.Players[p].Hand) > 0
}
func (discardChosenCost) pay(*Game, PlayerID, ObjectID) {}
func (discardChosenCost) label() string                 { return "discard a loot card" }
func (c discardChosenCost) payChosen(g *Game, p PlayerID, chosen []Chosen) {
	g.discardFromHand(p, chosen[c.target].Object) // a cost is paid by choice
	chosen[c.target].Spent = true
}

type giveChosenCost struct{ item, player int }

// GiveChosen gives the item chosen as target item to the player chosen
// as target player, as a cost: "Give an item you control to another
// player:".
func GiveChosen(item, player int) Cost { return giveChosenCost{item, player} }

func (giveChosenCost) canPay(*Game, PlayerID, ObjectID) bool { return true }
func (giveChosenCost) pay(*Game, PlayerID, ObjectID)         {}
func (giveChosenCost) label() string                         { return "give an item" }
func (c giveChosenCost) payChosen(g *Game, _ PlayerID, chosen []Chosen) {
	g.GainControl(chosen[c.player].Player, chosen[c.item].Object)
	chosen[c.item].Spent = true
}

type destroyChosenCost struct{ targets []int }

// DestroyChosen destroys the items chosen as the given targets, as a
// cost: "Destroy 2 items you control:".
func DestroyChosen(targets ...int) Cost { return destroyChosenCost{targets} }

func (destroyChosenCost) canPay(*Game, PlayerID, ObjectID) bool { return true }
func (destroyChosenCost) pay(*Game, PlayerID, ObjectID)         {}
func (destroyChosenCost) label() string                         { return "destroy items" }
func (c destroyChosenCost) payChosen(g *Game, p PlayerID, chosen []Chosen) {
	for _, t := range c.targets {
		g.DestroyObject(p, chosen[t].Object)
		chosen[t].Spent = true
	}
}

// pickCost is a cost paid with n things the player picks as the first
// targets, before the ability's own: "Destroy 2 items you control:",
// "Discard 2 loot cards:". n is printed and read through markers as
// the player activates (ADR 046), so the ability's own targets come
// after however many picks there are: its effects find the last ones
// from the end of Ctx.Targets.
type pickCost struct {
	n       int
	first   TargetSpec // the first pick; the rest are NotChosen
	discard bool       // discard the picks from hand, else destroy them
}

// DestroyItems is "Destroy n items you control:": the first n targets
// are the items (Contract From Below).
func DestroyItems(n int) Cost {
	return pickCost{n: n, first: ChooseWhere(TargetYourItem, NotChosen)}
}

// DiscardLoot is "Discard n loot cards:": the first n targets are the
// cards (IBS).
func DiscardLoot(n int) Cost {
	return pickCost{n: n, first: Choose(TargetYourHandCard), discard: true}
}

// picks are the target specs of the picks, as many as the number reads
// now on self.
func (c pickCost) picks(g *Game, self ObjectID) []TargetSpec {
	n := g.Num(self, NumText, c.n)
	out := make([]TargetSpec, 0, n)
	for i := range n {
		if i == 0 {
			out = append(out, c.first)
			continue
		}
		out = append(out, ChooseWhere(c.first.Kind, NotChosen))
	}
	return out
}

func (c pickCost) canPay(g *Game, p PlayerID, _ ObjectID) bool {
	return !c.discard || len(g.Players[p].Hand) > 0
}
func (pickCost) pay(*Game, PlayerID, ObjectID) {}
func (c pickCost) label() string {
	if c.discard {
		return "discard loot cards"
	}
	return "destroy items"
}
func (c pickCost) number() Number { return Number{Kind: NumText, Value: c.n} }

// payPicks pays with the n picks from chosen[at:]; it returns how many
// it took.
func (c pickCost) payPicks(g *Game, p PlayerID, self ObjectID, chosen []Chosen, at int) int {
	n := min(len(c.picks(g, self)), len(chosen)-at)
	for i := at; i < at+n; i++ {
		if c.discard {
			g.discardFromHand(p, chosen[i].Object) // a cost is paid by choice
		} else {
			g.DestroyObject(p, chosen[i].Object)
		}
		chosen[i].Spent = true
	}
	return n
}

// NotChosen is a target filter: not something already chosen for this
// activation ("2 items" means two different ones).
func NotChosen(g *Game, _ ObjectID, c Chosen) bool {
	if g.Activating == nil {
		return true
	}
	for _, x := range g.Activating.Chosen {
		if x.Object == c.Object && x.Kind == c.Kind {
			return false
		}
	}
	return true
}

// Ability returns the definition of an ability.
func (g *Game) Ability(ref AbilityRef) Ability { return g.ability(ref) }

// WardDeath is "Choose a player. The next time that player would die this
// turn, prevent it. If it's their turn, cancel everything that hasn't
// resolved and end it." (Holy Mantle, Holy Card).
//
// A death of that player already on the stack is the next one: the ward
// removes it at once. A death is stopped if it is prevented by the time it
// resolves (S-OFF Death, R-DEATH-02); "prevent death" removes it from the
// stack (S-OFF Prevent, R-MECH-46; Q-80, 19.297).
func WardDeath(t int) Effect {
	return EffectFunc(func(c *Ctx) {
		if t >= len(c.Targets) {
			return
		}
		p := c.Targets[t].Player
		c.G.Boosts = append(c.G.Boosts, Boost{Source: c.Source, Stat: StatDeathWard, Player: p, Amount: 1})
		c.G.wardPendingDeath(p)
	})
}

// CancelAttack is "Cancel an attack." It ends the attack in progress
// (R-ATK-14, R-ATK-15); then runs only if an attack was cancelled.
func CancelAttack(then ...Effect) Effect {
	return EffectFunc(func(c *Ctx) {
		if !c.G.Attack.On {
			return
		}
		c.G.endAttack()
		c.Do(then...)
	})
}

// ActivePlayerAttacksAgain is "That player may attack an additional time
// this turn", for the active player.
func ActivePlayerAttacksAgain() Effect {
	return EffectFunc(func(c *Ctx) { c.G.Turn.Attacks++ })
}

// Linger starts the source card's lingering ability i; it lasts till end
// of turn, even if the card leaves play: "Till end of turn, each time a
// player rolls a 1, …" (Lemon Mishap), "At the end of the turn, …" (Plan C).
func Linger(i int) Effect {
	return EffectFunc(func(c *Ctx) {
		c.G.Lingering = append(c.G.Lingering, Lingering{
			// The card whose ability is resolving: a copy (Placebo) starts the
			// copied card's lingering ability.
			Ability:    AbilityRef{Card: c.ref.Card, Index: i, Lingering: true},
			Source:     c.Source,
			Controller: c.Controller,
		})
	})
}

// NextAttackRoll is "the next attack roll this turn has -2" (anyone's,
// active false) or "the attacking player has -1 to their next attack roll
// this turn" (active true) (R-ATK-19).
func NextAttackRoll(n int, active bool) Effect {
	num := Number{Kind: NumStat, Value: n, Stat: StatNextAttackRoll}
	return Numbered(EffectFunc(func(c *Ctx) {
		p := NoPlayer
		if active {
			p = c.G.Turn.Active
		}
		c.G.Boosts = append(c.G.Boosts, Boost{Source: c.Source, Stat: StatNextAttackRoll, Player: p, Amount: c.numberNow(num)})
	}), num)
}

// Unprinted is an effect whose number the card writes in words, not as
// a number: "play an additional loot card" is AddLootPlays(1) with no 1
// printed. CardNumbers lists none of its numbers, and its blocks read
// no markers (ADR 046 item 15).
func Unprinted(e Effect) Effect {
	if a, ok := e.(askEffect); ok {
		a.unprinted = true
		return a
	}
	return unprintedEffect{e}
}

// PushLingering is a replacement's action that puts lingering ability i
// of the object self on the stack instead, with p and n as its event
// player and amount: "roll- 1-3: gain 1¢ instead" (Poker Chip).
func PushLingering(self ObjectID, i int, p PlayerID, n int) Action {
	return Action{Kind: ActPushLingering, Object: self, From: PlayerID(i), Player: p, Amount: n}
}

// PreventThisDeath prevents the death of this monster: "prevent death"
// (Headless Horseman). Prevention is not healing: the monster keeps its
// damage, so it stays at 0 HP until the card's own heal (owner, 2026-11-01).
func PreventThisDeath() Effect {
	return EffectFunc(func(c *Ctx) {
		g := c.G
		for _, it := range g.Stack {
			if it.Kind == StackDeath && !it.Target.IsPlayer && it.Target.Object == c.Source {
				g.CancelStackItem(it.ID)
				g.emit(Event{Kind: EvPrevented, Player: NoPlayer, Object: c.Source, Text: "death"})
				return
			}
		}
	})
}

// KillPlayer kills p: their HP goes to 0 and their death goes on the
// stack (R-MECH-23); by is the killer, or NoPlayer.
func (g *Game) KillPlayer(p, by PlayerID) {
	g.Players[p].Damage += g.PlayerHP(p)
	g.Players[p].KilledBy = int(by) + 1
	g.push(StackItem{Kind: StackDeath, Controller: NoPlayer, Label: eventDeath.Msg(), Target: Target{Player: p, IsPlayer: true}})
}
