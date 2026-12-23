package rulesengine

import (
	"fmt"
	"reflect"
)

// CheckInvariants reports the first broken invariant of the state, or nil.
// Fuzz tests call it after every step; Load and Resume call it on every
// saved state (ADR 048, Decision 5). It never panics, on any state: the
// seat and object ids it reads are checked first, and a panic in a
// card's code it calls (HP statics) is returned as an error.
func (g *Game) CheckInvariants() (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the state breaks the engine: %v", r)
		}
	}()
	if err := g.checkShape(); err != nil {
		return err
	}
	if err := g.checkRefs(reflect.ValueOf(g).Elem(), gamePlan); err != nil {
		return fmt.Errorf("state%w", err)
	}
	if err := g.checkTurn(); err != nil {
		return err
	}
	if err := g.checkWaiting(); err != nil {
		return err
	}
	if err := g.checkAsks(); err != nil {
		return err
	}
	if err := g.checkZones(); err != nil {
		return err
	}
	return g.staleMaxHP()
}

// checkZones: every object sits in the one list its zone names, and the
// numbers on players and monsters are not negative.
func (g *Game) checkZones() error {
	where := make([]int, len(g.Objects)) // how many lists hold each object
	mark := func(list []ObjectID, kind ZoneKind, what string) error {
		for _, id := range list {
			if id < 0 || int(id) >= len(g.Objects) {
				return fmt.Errorf("%s holds unknown object %d", what, id)
			}
			where[id]++
			if k := g.Objects[id].Zone.Kind; k != kind {
				return fmt.Errorf("%s holds object %d (%s) whose zone is %d, want %d", what, id, g.Objects[id].Card, k, kind)
			}
		}
		return nil
	}
	for d := range deckCount {
		if err := mark(g.Decks[d], ZoneDeck, "deck"); err != nil {
			return err
		}
		if err := mark(g.Discards[d], ZoneDiscard, "discard"); err != nil {
			return err
		}
		// A card only ever sits in its own deck or discard (R-ZONE-04).
		for _, id := range append(append([]ObjectID(nil), g.Decks[d]...), g.Discards[d]...) {
			if own, ok := g.kindOf(id).Deck(); !ok || own != d {
				return fmt.Errorf("%s is in the %s deck or discard", g.Objects[id].Card, d)
			}
		}
	}
	for _, s := range g.Shop {
		if top, ok := s.TopOf(); ok && g.kindOf(top) != TreasureCard {
			return fmt.Errorf("%s is in a shop slot", g.Objects[top].Card)
		}
	}
	for _, pl := range g.Players {
		if err := mark(pl.Hand, ZoneHand, fmt.Sprintf("player %d hand", pl.ID)); err != nil {
			return err
		}
		if err := mark(append([]ObjectID{pl.Character}, pl.InPlay...), ZoneInPlay, fmt.Sprintf("player %d", pl.ID)); err != nil {
			return err
		}
		if pl.Cents < 0 {
			return fmt.Errorf("player %d has %d cents", pl.ID, pl.Cents)
		}
		if pl.Damage < 0 || g.PlayerHP(pl.ID) < 0 {
			return fmt.Errorf("player %d has bad damage %d", pl.ID, pl.Damage)
		}
		for _, id := range pl.InPlay {
			if g.Objects[id].Controller != pl.ID {
				return fmt.Errorf("player %d holds object %d controlled by %d", pl.ID, id, g.Objects[id].Controller)
			}
		}
	}
	if err := g.checkSlots(mark); err != nil {
		return err
	}
	if err := mark(g.BonusSouls, ZoneOutside, "bonus souls"); err != nil {
		return err
	}
	if c := g.Challenge; c != nil {
		if err := mark([]ObjectID{c.Card}, ZoneOutside, "challenge card"); err != nil {
			return err
		}
		if c.Timer < 0 || (c.Timer == 0 && !g.Over) {
			return fmt.Errorf("challenge timer %d, game over %v", c.Timer, g.Over)
		}
		for _, p := range c.Presents {
			// A face-down present lies outside the game (R-KRAMPUS-06).
			if k := g.Objects[p.Object].Zone.Kind; !p.Destroyed && !p.Flipped && k != ZoneOutside {
				return fmt.Errorf("the %s present (%s) is in zone %d", p.Kind, g.Objects[p.Object].Card, k)
			}
		}
	}
	for _, it := range g.Stack {
		if it.Kind == StackLoot {
			if err := mark([]ObjectID{it.Source}, ZoneStack, "stack"); err != nil {
				return err
			}
		}
	}
	for id, n := range where {
		o := g.Objects[id]
		switch {
		case n > 1:
			return fmt.Errorf("object %d (%s) is in %d places", id, o.Card, n)
		case n == 0 && o.Zone.Kind != ZoneGone && o.Zone.Kind != ZoneOutside:
			return fmt.Errorf("object %d (%s) in zone %d is in no list", id, o.Card, o.Zone.Kind)
		}
		if o.Zone.Kind == ZoneInPlay && o.Role == RoleMonster && g.HP(o.ID) < 0 {
			return fmt.Errorf("monster %d has negative HP", id)
		}
	}
	if !g.Over && g.Waiting.Kind == PromptNone {
		return fmt.Errorf("the game waits for nothing")
	}
	if len(g.StartChoices) > 0 && (g.Waiting.Kind != PromptChoose || g.Waiting.Purpose != ChooseStartingItem || g.startIndex(g.Waiting.Player) < 0) {
		return fmt.Errorf("start-of-game choices open, but the game waits on %+v", g.Waiting)
	}
	return g.checkKeys()
}

// checkKeys: every line the state shows a player has a declared key
// (ADR 021): a key written as a bare string in a card is not one.
func (g *Game) checkKeys() error {
	msgs := append([]Msg{g.Waiting.Text}, g.Waiting.Options...)
	for _, it := range g.Stack {
		msgs = append(msgs, it.Label)
	}
	if g.Challenge != nil {
		msgs = append(msgs, g.Challenge.Reason)
	}
	for _, m := range msgs {
		if !m.IsZero() && !Declared(m.Key) {
			return fmt.Errorf("message key %q is not declared with NewKey", m.Key)
		}
	}
	return nil
}

// checkSlots marks every slot card: covered, the top one in play. Each
// card's zone names its own row and slot number; a final boss or
// minion slot holds one card at most, and a minion slot is never empty
// (R-ZONE-10, R-CHAL-04, R-CHAL-11).
func (g *Game) checkSlots(mark func([]ObjectID, ZoneKind, string) error) error {
	rows := []struct {
		kind  SlotKind
		slots []Slot
	}{{ShopSlot, g.Shop}, {MonsterSlot, g.Monsters}, {RoomSlot, g.Rooms}, {FinalBossSlot, g.Bosses}, {MinionSlot, g.Minions}}
	for _, r := range rows {
		for n, s := range r.slots {
			if (r.kind == FinalBossSlot || r.kind == MinionSlot) && len(s.Cards) > 1 {
				return fmt.Errorf("slot row %d, slot %d holds %d cards", r.kind, n, len(s.Cards))
			}
			if r.kind == MinionSlot && len(s.Cards) == 0 {
				return fmt.Errorf("minion slot %d is empty", n)
			}
			for i, id := range s.Cards {
				want := ZoneCovered
				if i == len(s.Cards)-1 {
					want = ZoneInPlay
				}
				if err := mark([]ObjectID{id}, want, "slot"); err != nil {
					return err
				}
				if z := g.Objects[id].Zone; z.Slot != r.kind || z.Index != n {
					return fmt.Errorf("object %d in slot row %d, slot %d has zone %+v", id, r.kind, n, z)
				}
			}
		}
	}
	return nil
}

// checkShape: 2 to 4 seats in order, objects at their own index, and
// no count below 0 (ADR 048, Decision 5).
func (g *Game) checkShape() error {
	if n := len(g.Players); n < 2 || n > 4 {
		return fmt.Errorf("%d players; the game is for 2 to 4 (GS-09)", n)
	}
	for i, pl := range g.Players {
		if pl.ID != PlayerID(i) { // seats are in turn order (R-TURN-01)
			return fmt.Errorf("seat %d holds player %d", i, pl.ID)
		}
		if err := checkCounts(pl.Counters,
			pl.SkipTurns, pl.Activations, pl.LootPlayed, pl.TimesDamaged, pl.ExtraLootPlays, pl.Rolls, pl.GiftDeclines); err != nil {
			return fmt.Errorf("player %d %w", i, err)
		}
	}
	if len(g.Objects) == 0 {
		return fmt.Errorf("the game has no objects")
	}
	for i := range g.Objects {
		o := &g.Objects[i]
		if o.ID != ObjectID(i) {
			return fmt.Errorf("object %d sits at index %d", o.ID, i)
		}
		if err := checkCounts(o.Counters(), o.Damage(), o.HitsThisTurn()); err != nil {
			return fmt.Errorf("object %d %w", i, err)
		}
		// The game reads Decks[Zone.Deck] and the slot rows by these.
		if z := o.Zone; z.Kind < ZoneGone || z.Kind > ZoneOutside || z.Deck < 0 || z.Deck >= deckCount || z.Slot < ShopSlot || z.Slot > MinionSlot || z.Index < 0 {
			return fmt.Errorf("object %d has zone %+v", i, z)
		}
	}
	// The hand size (R-TURN-11) and the souls to win (R-WIN-01).
	if err := checkCounts(nil, g.MaxHand, g.WinSouls, g.StackSeq, g.Throws, g.AskSeq, g.ExtraTurnsMore); err != nil {
		return fmt.Errorf("the game %w", err)
	}
	if c := g.Challenge; c != nil && (len(c.TurnFrom) != len(g.Players) || len(c.RoundFrom) != len(g.Players)) {
		// Read by seat (R-COOP-11).
		return fmt.Errorf("the challenge keeps turn starts for %d and %d seats", len(c.TurnFrom), len(c.RoundFrom))
	}
	return checkTeams(g.Teams, len(g.Players), g.Challenge != nil)
}

// checkCounts: counters (R-MECH-12, R-MECH-13) and counts are never
// below 0.
func checkCounts(cs []Counter, counts ...int) error {
	for _, c := range cs {
		if c.Count < 0 {
			return fmt.Errorf("has %d %q counters", c.Count, c.Name)
		}
	}
	for _, n := range counts {
		if n < 0 {
			return fmt.Errorf("has a count of %d", n)
		}
	}
	return nil
}

// checkTurn: the active player and the priority holder are seats, and
// the turn's counts are not negative.
func (g *Game) checkTurn() error {
	t := g.Turn
	if t.Step < StepRecharge || t.Step > StepRoom {
		return fmt.Errorf("the turn is at step %d", t.Step)
	}
	if !g.seat(t.Active) {
		return fmt.Errorf("the active player %d is no seat", t.Active)
	}
	if !g.seat(g.Priority.Holder) {
		return fmt.Errorf("priority holder %d is no seat", g.Priority.Holder)
	}
	if err := checkCounts(nil, t.Number, t.LootPlays, t.Attacks, t.Purchases, t.AttackRolls,
		t.BonusLootUsed, t.BonusAttacksUsed, t.BonusPurchasesUsed, t.MustAttacks, t.MustAttackDeck,
		t.DeckAttacks, t.DeckAttacksMade, t.ShopBought, g.Priority.Passes); err != nil {
		return fmt.Errorf("the turn %w", err)
	}
	return nil
}

// seat reports whether p is a player at the table.
func (g *Game) seat(p PlayerID) bool { return p >= 0 && int(p) < len(g.Players) }

// checkWaiting: who must answer is a seat (nobody once the game is over), and an open choice has an
// answer for every option the prompt lists (answer reads them by index).
func (g *Game) checkWaiting() error {
	w := g.Waiting
	if w.Kind < PromptNone || w.Kind > PromptThrow {
		return fmt.Errorf("the game waits on a prompt of kind %d", w.Kind)
	}
	if w.Kind == PromptGameOver && w.Player == NoPlayer {
		return nil // nobody answers an ended game
	}
	for _, p := range append([]PlayerID{w.Player}, w.Players...) {
		if !g.seat(p) {
			return fmt.Errorf("the game waits on player %d, who is no seat", p)
		}
	}
	if w.Count < 0 {
		return fmt.Errorf("the prompt asks for %d cards", w.Count)
	}
	if w.Kind != PromptChoose || g.Choice == nil {
		return nil
	}
	c := g.Choice
	if !g.seat(c.Player) {
		return fmt.Errorf("the choice is for player %d, who is no seat", c.Player)
	}
	limit, ok := g.answerLimit(c)
	if !ok {
		return fmt.Errorf("a %d choice lacks what its answer needs", c.Purpose)
	}
	if limit >= 0 && len(w.Options) > limit {
		return fmt.Errorf("the prompt lists %d options; its %d choice answers %d", len(w.Options), c.Purpose, limit)
	}
	return nil
}

// answerLimit is how many options the answer of c can carry out (-1: it
// does not index its lists), and whether c holds what its answer reads
// besides them.
func (g *Game) answerLimit(c *Choice) (int, bool) {
	activating := g.Activating != nil
	switch c.Purpose {
	case ChooseReplacement:
		return len(c.Replacements), true
	case ChooseMayReplace:
		return 2, len(c.Replacements) > 0
	case ChooseAttackTarget:
		return len(c.Objects) + btoi(c.Deck) + btoi(c.Random), true
	case ChooseMonsterSlot:
		return len(c.Slots), true
	case ChoosePenaltyItem, ChoosePenaltyLoot, ChooseRedirect, ChooseRecharge, ChooseStartingItem:
		return len(c.Objects), true
	case ChooseTarget:
		return len(c.Targets) + 1, activating
	case ChooseTriggerOrder:
		return len(c.Indexes), true
	case ChooseMode:
		return len(c.Indexes) + 1, activating
	case ChooseCounters:
		return -1, activating
	case ChooseDamageOrder:
		return len(c.Steps), c.Damage != nil
	case ChooseAnswer:
		return -1, c.Ask != nil
	case ChooseCursed, ChoosePassCurse:
		for _, p := range c.Slots {
			if !g.seat(PlayerID(p)) {
				return 0, false
			}
		}
		return len(c.Slots), len(c.Objects) > 0
	case ChooseDie:
		return len(c.Slots), len(c.Indexes) > 0
	case ChooseCopyAbility:
		return len(c.Abilities) + 1, len(c.Objects) > 0
	case ChoosePurchase:
		return len(c.Objects) + btoi(c.Deck), true
	case ChooseGift, ChooseRoom, ChooseLowest, ChooseOrder:
		// Gift answers are 0 or 1; a room answer past its list replaces
		// none; the last two are never answered by index.
	}
	return -1, true
}

// checkAsks: an Ask waiting for answers finds its effect again. While
// the game runs it is kept by key; after a Load it is found by its
// ability, mode, roll result and effect index (askEffectOf).
func (g *Game) checkAsks() error {
	var asks []*Asking
	add := func(a *Asking) {
		if a != nil {
			asks = append(asks, a)
		}
	}
	if g.Choice != nil {
		add(g.Choice.Ask)
	}
	for i := range g.StartChoices {
		add(g.StartChoices[i].Ask)
	}
	for i := range g.Queue {
		add(g.Queue[i].Ask)
	}
	for _, a := range asks {
		if _, ok := g.asks[a.Key]; ok {
			continue
		}
		if a.Ability.Card == "" {
			return fmt.Errorf("ask %d has no ability", a.Key)
		}
		ab := g.ability(a.Ability) // checkRefs found it
		effects := ab.Effects
		if len(ab.Modes) > 0 {
			if a.Mode < 0 || a.Mode >= len(ab.Modes) {
				return fmt.Errorf("ask %d of %s has mode %d of %d", a.Key, a.Ability.Card, a.Mode, len(ab.Modes))
			}
			effects = ab.Modes[a.Mode].Effects
		}
		if a.RollResult != 0 {
			r, ok := findRoll(effects)
			if !ok || a.RollResult < 1 || a.RollResult > len(r.table) {
				return fmt.Errorf("ask %d of %s has roll result %d", a.Key, a.Ability.Card, a.RollResult)
			}
			effects = g.markedTable(a.Source, r.table)[a.RollResult-1]
		}
		if a.Effect < 0 || a.Effect >= len(effects) {
			return fmt.Errorf("ask %d of %s names effect %d of %d", a.Key, a.Ability.Card, a.Effect, len(effects))
		}
		if _, ok := effects[a.Effect].(askEffect); !ok {
			return fmt.Errorf("ask %d of %s names effect %d, which asks nothing", a.Key, a.Ability.Card, a.Effect)
		}
	}
	for i, it := range g.Stack {
		if it.Kind < StackLoot || it.Kind > StackDeathStep {
			return fmt.Errorf("stack item %d has kind %d", i, it.Kind)
		}
		// A player plays a loot card (R-CARD-07), activates an ability
		// (R-ABIL-08) or rolls (R-DICE-02); a death has no controller.
		if (it.Kind == StackLoot || it.Kind == StackAbility || it.Kind == StackRoll) && !g.seat(it.Controller) {
			return fmt.Errorf("stack item %d is controlled by player %d, who is no seat", i, it.Controller)
		}
		if it.Ability.Card == "" {
			continue
		}
		if ab := g.ability(it.Ability); len(ab.Modes) > 0 && (it.Mode < 0 || it.Mode >= len(ab.Modes)) {
			return fmt.Errorf("stack item %d of %s has mode %d of %d", i, it.Ability.Card, it.Mode, len(ab.Modes))
		}
	}
	return nil
}

// refKind is what a saved field names: an object, a seat, a card or an
// ability. checkRefs finds every such field of the state by its type,
// so a field added later is checked too.
type refKind int

const (
	refNone refKind = iota
	refObject
	refPlayer
	refCard
	refAbility
	// refMark is an object count: the first id made from some point on,
	// so it may be one past the last object (ChallengeState.TurnFrom).
	refMark
)

// marks are the object id fields that hold an object count.
var markFields = map[string]bool{"ChallengeState.TurnFrom": true, "ChallengeState.RoundFrom": true}

// refPlan lists where a type holds references: its own kind, the fields
// of a struct, or the element of a slice, array or pointer. A type
// without references has no plan.
type refPlan struct {
	kind   refKind
	fields []refField
	elem   *refPlan
}

type refField struct {
	index int
	name  string
	plan  *refPlan
}

// gamePlan is built once; it is read only after init, so games on many
// goroutines share it.
var gamePlan = planOf(reflect.TypeFor[Game](), map[reflect.Type]*refPlan{})

func planOf(t reflect.Type, seen map[reflect.Type]*refPlan) *refPlan {
	switch t {
	case reflect.TypeFor[ObjectID]():
		return &refPlan{kind: refObject}
	case reflect.TypeFor[PlayerID]():
		return &refPlan{kind: refPlayer}
	case reflect.TypeFor[CardRef]():
		return &refPlan{kind: refCard}
	case reflect.TypeFor[AbilityRef]():
		return &refPlan{kind: refAbility}
	case reflect.TypeFor[Msg]():
		return nil // words only; checkKeys checks their keys
	}
	switch t.Kind() { //nolint:exhaustive // other kinds hold no reference
	case reflect.Pointer, reflect.Slice, reflect.Array:
		if e := planOf(t.Elem(), seen); e != nil {
			return &refPlan{elem: e}
		}
	case reflect.Struct:
		if p, ok := seen[t]; ok {
			return p // a type that holds itself (StackItem in Asking)
		}
		p := &refPlan{}
		seen[t] = p
		for i := range t.NumField() {
			f := t.Field(i)
			if !f.IsExported() {
				continue // not saved
			}
			if markFields[t.Name()+"."+f.Name] {
				p.fields = append(p.fields, refField{index: i, name: f.Name, plan: &refPlan{elem: &refPlan{kind: refMark}}})
				continue
			}
			if fp := planOf(f.Type, seen); fp != nil {
				p.fields = append(p.fields, refField{index: i, name: f.Name, plan: fp})
			}
		}
		if len(p.fields) > 0 {
			return p
		}
	}
	return nil
}

// checkRefs: every object id is an object, every seat a seat or
// NoPlayer, every card defined, and every ability one its card has.
func (g *Game) checkRefs(v reflect.Value, p *refPlan) error {
	switch p.kind {
	case refObject:
		if id := v.Int(); id < 0 || id >= int64(len(g.Objects)) {
			return fmt.Errorf(": names object %d of %d", id, len(g.Objects))
		}
		return nil
	case refMark:
		if id := v.Int(); id < 0 || id > int64(len(g.Objects)) {
			return fmt.Errorf(": marks object %d of %d", id, len(g.Objects))
		}
		return nil
	case refPlayer:
		if id := PlayerID(v.Int()); id != NoPlayer && !g.seat(id) {
			return fmt.Errorf(": names player %d of %d", id, len(g.Players))
		}
		return nil
	case refCard:
		if ref := CardRef(v.String()); ref != "" {
			if _, ok := g.cards.find(ref); !ok {
				return fmt.Errorf(": names card %q, which no set defines", ref)
			}
		}
		return nil
	case refAbility:
		if ref, ok := v.Addr().Interface().(*AbilityRef); ok { // a pointer boxes without a copy
			return g.checkAbility(*ref)
		}
		return nil
	case refNone:
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return g.checkRefs(v.Elem(), p.elem)
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := g.checkRefs(v.Index(i), p.elem); err != nil {
				return fmt.Errorf("[%d]%w", i, err)
			}
		}
	default: // a struct
		for _, f := range p.fields {
			if err := g.checkRefs(v.Field(f.index), f.plan); err != nil {
				return fmt.Errorf(".%s%w", f.name, err)
			}
		}
		return g.checkAimed(v)
	}
	return nil
}

// checkAimed: a target that is a player names a seat, not NoPlayer;
// effects read that player's state.
func (g *Game) checkAimed(v reflect.Value) error {
	var p PlayerID
	switch v.Type() {
	case reflect.TypeFor[Target]():
		t, ok := v.Addr().Interface().(*Target)
		if !ok || !t.IsPlayer {
			return nil
		}
		p = t.Player
	case reflect.TypeFor[Chosen]():
		c, ok := v.Addr().Interface().(*Chosen)
		if !ok || (c.Kind != TargetPlayer && c.Kind != TargetOtherPlayer) {
			return nil
		}
		p = c.Player
	default:
		return nil
	}
	if !g.seat(p) {
		return fmt.Errorf(": aims at player %d, who is no seat", p)
	}
	return nil
}

// checkAbility: a set ability ref names an ability of its card, as
// ability finds it.
func (g *Game) checkAbility(ref AbilityRef) error {
	if ref.Card == "" {
		return nil
	}
	d, ok := g.cards.find(ref.Card)
	n := len(d.Abilities)
	if ref.Lingering {
		n = len(d.Lingering)
	}
	if !ok || ref.Index < 0 || ref.Index >= n {
		return fmt.Errorf(": names ability %d of %s, which it lacks", ref.Index, ref.Card)
	}
	return nil
}
