package rulesengine

import "fmt"

// The state's checksum and the step chain hash a binary form of the
// state, written straight into FNV-64a (ADR 050, Decision 2): no
// reflection, no buffer, the same bytes on every platform.
//
// The form, field by field in the order the struct declares them:
//   - an integer: a zigzag varint (encoding/binary.PutVarint's bytes);
//   - a uint64 (the chain, the RNG): eight bytes, little-endian;
//   - a bool: one byte, 0 or 1;
//   - a string or a slice: its length, then each byte or element;
//   - an array: each element, its length is fixed;
//   - a pointer: one byte, 0 for nil, then 1 and the value;
//   - a message: its key's name and its values (msg.Args).
//
// It covers what the state's JSON holds: every exported field without
// json:"-". Unexported fields are not state (asks, saved, maxHP, cards,
// events, the forced rolls and picks, broken), so the checksum leaves
// them out, as the JSON one did. A nil and an empty slice hash the same.
//
// A new field of the state, or of a struct in it, must be written here
// too: TestHashCoversEveryField fails until it is, with the field's
// path. Write it in its declared place.

// FNV-64a constants (hash/fnv).
const (
	fnvOffset = 14695981039346656037
	fnvPrime  = 1099511628211
)

// hasher is an FNV-64a hash being fed the binary form. err is the first
// value it cannot write (a message value of an unknown kind).
type hasher struct {
	sum uint64
	err error
}

func newHasher() hasher { return hasher{sum: fnvOffset} }

func (h *hasher) byte(b byte) {
	h.sum ^= uint64(b)
	h.sum *= fnvPrime
}

// u64 writes a hash value (the chain, the RNG) as eight bytes,
// little-endian.
func (h *hasher) u64(v uint64) {
	for range 8 {
		h.byte(byte(v))
		v >>= 8
	}
}

// int writes an integer as a zigzag varint, as encoding/binary's
// PutVarint: small numbers, most of the state, take one byte.
func (h *hasher) int(v int) {
	x := int64(v)
	u := uint64(x<<1) ^ uint64(x>>63) //nolint:gosec // zigzag: the bits, not the value
	for u >= 0x80 {
		h.byte(byte(u) | 0x80)
		u >>= 7
	}
	h.byte(byte(u))
}

func (h *hasher) bool(v bool) {
	if v {
		h.byte(1)
	} else {
		h.byte(0)
	}
}

func (h *hasher) str(s string) {
	h.int(len(s))
	for i := range len(s) {
		h.byte(s[i])
	}
}

// present writes a pointer's presence byte and reports whether it is set.
func present[T any](h *hasher, p *T) bool {
	h.bool(p != nil)
	return p != nil
}

func (h *hasher) ids(s []ObjectID) {
	h.int(len(s))
	for _, v := range s {
		h.int(int(v))
	}
}

func (h *hasher) seats(s []PlayerID) {
	h.int(len(s))
	for _, v := range s {
		h.int(int(v))
	}
}

func (h *hasher) ints(s []int) {
	h.int(len(s))
	for _, v := range s {
		h.int(v)
	}
}

func (h *hasher) strs(s []string) {
	h.int(len(s))
	for _, v := range s {
		h.str(v)
	}
}

func (h *hasher) refs(s []CardRef) {
	h.int(len(s))
	for _, v := range s {
		h.str(string(v))
	}
}

// msg writes a message: its key's name, then each value with a kind
// byte. The kinds are the four msg.Args reads back (argValue), and nil.
func (h *hasher) msg(m *Msg) {
	h.str(m.Key.String())
	h.int(len(m.Args))
	for _, a := range m.Args {
		h.str(a.Name)
		switch v := a.Value.(type) {
		case int:
			h.byte(1)
			h.int(v)
		case string:
			h.byte(2)
			h.str(v)
		case CardValue:
			h.byte(3)
			h.str(string(v.Card))
		case PlayerValue:
			h.byte(4)
			h.int(int(v.Player))
		case nil:
			h.byte(0)
		default:
			h.byte(5)
			if h.err == nil {
				h.err = fmt.Errorf("checksum: message value %q is a %T", a.Name, a.Value)
			}
		}
	}
}

func (h *hasher) msgs(s []Msg) {
	h.int(len(s))
	for i := range s {
		h.msg(&s[i])
	}
}

// game writes the whole state.
func (h *hasher) game(g *Game) {
	h.rng(&g.RNG)
	h.int(len(g.Players))
	for i := range g.Players {
		h.player(&g.Players[i])
	}
	h.int(len(g.Objects))
	for i := range g.Objects {
		h.object(&g.Objects[i])
	}
	for i := range g.Decks {
		h.ids(g.Decks[i])
	}
	for i := range g.Discards {
		h.ids(g.Discards[i])
	}
	h.int(len(g.Shop))
	for i := range g.Shop {
		h.slot(&g.Shop[i])
	}
	h.int(len(g.Monsters))
	for i := range g.Monsters {
		h.slot(&g.Monsters[i])
	}
	h.int(len(g.Rooms))
	for i := range g.Rooms {
		h.slot(&g.Rooms[i])
	}
	h.int(len(g.Bosses))
	for i := range g.Bosses {
		h.slot(&g.Bosses[i])
	}
	h.int(len(g.Minions))
	for i := range g.Minions {
		h.slot(&g.Minions[i])
	}
	h.ids(g.Outside)
	h.ids(g.BonusSouls)
	h.int(len(g.Queue))
	for i := range g.Queue {
		h.action(&g.Queue[i])
	}
	h.attack(&g.Attack)
	h.bool(g.Purchase.On)
	h.u64(g.Chain)
	h.int(g.Applied)
	if present(h, g.Choice) {
		h.choice(g.Choice)
	}
	h.int(len(g.StartChoices))
	for i := range g.StartChoices {
		h.choice(&g.StartChoices[i])
	}
	if present(h, g.Throw) {
		h.int(g.Throw.StackID)
		h.bool(g.Throw.Reroll)
		h.bool(g.Throw.First)
	}
	if present(h, g.FirstRoll) {
		h.int(g.FirstRoll.Round)
		h.seats(g.FirstRoll.Players)
		h.ints(g.FirstRoll.Rolls)
	}
	if present(h, g.Activating) {
		h.activation(g.Activating)
	}
	h.int(int(g.FreeLoot))
	h.int(len(g.PendingTriggers))
	for i := range g.PendingTriggers {
		h.pendingTrigger(&g.PendingTriggers[i])
	}
	h.bool(g.Compost)
	h.int(int(g.CompostSource))
	h.bool(g.ExtraTurn)
	h.int(int(g.ExtraTurnSource))
	h.int(g.ExtraTurnsMore)
	h.int(len(g.Boosts))
	for i := range g.Boosts {
		h.boost(&g.Boosts[i])
	}
	h.int(len(g.Shields))
	for i := range g.Shields {
		h.shield(&g.Shields[i])
	}
	h.int(len(g.Lingering))
	for i := range g.Lingering {
		h.lingering(&g.Lingering[i])
	}
	h.int(len(g.Markers))
	for i := range g.Markers {
		h.marker(&g.Markers[i])
	}
	h.int(len(g.RewardChanges))
	for i := range g.RewardChanges {
		h.rewardChange(&g.RewardChanges[i])
	}
	h.int(len(g.ManyDice))
	for i := range g.ManyDice {
		h.manyDice(&g.ManyDice[i])
	}
	h.int(len(g.Stack))
	for i := range g.Stack {
		h.stackItem(&g.Stack[i])
	}
	h.int(g.StackSeq)
	h.int(g.Throws)
	h.int(len(g.RollThrows))
	for i := range g.RollThrows {
		h.rollThrow(&g.RollThrows[i])
	}
	h.turn(&g.Turn)
	h.priority(&g.Priority)
	h.prompt(&g.Waiting)
	h.int(g.MaxHand)
	h.int(g.WinSouls)
	h.bool(g.Over)
	h.seats(g.Winners)
	if present(h, g.Challenge) {
		h.challenge(g.Challenge)
	}
	h.ints(g.Teams)
	h.bool(g.Giving)
	h.strs(g.Sets)
	h.refs(g.Banned)
	h.int(g.AskSeq)
}

func (h *hasher) rng(r *RNG) {
	h.u64(r.State)
	h.u64(r.Inc)
}

func (h *hasher) player(p *Player) {
	h.int(int(p.ID))
	h.int(int(p.Character))
	h.int(p.Cents)
	h.ids(p.Hand)
	h.ids(p.InPlay)
	h.int(p.Damage)
	h.bool(p.Dead)
	h.bool(p.CopyNextLoot)
	h.int(int(p.CopySource))
	h.int(int(p.HelpSource))
	h.int(p.SkipTurns)
	h.ids(p.SkipSources)
	h.int(p.Activations)
	h.int(p.LootPlayed)
	h.int(p.TimesDamaged)
	h.int(p.ExtraLootPlays)
	h.int(p.Rolls)
	h.int(p.LastRoll)
	h.int(p.LastAttack)
	h.int(p.GiftDeclines)
	h.int(p.KilledBy)
	h.int(len(p.Counters))
	for i := range p.Counters {
		h.counter(&p.Counters[i])
	}
}

func (h *hasher) counter(c *Counter) {
	h.str(c.Name)
	h.int(c.Count)
}

func (h *hasher) object(o *Object) {
	h.int(int(o.ID))
	h.str(string(o.Card))
	h.zone(&o.Zone)
	h.int(int(o.Role))
	h.int(int(o.Controller))
	h.int(int(o.Next))
	h.bool(o.Charged)
	h.bool(o.Eternal)
	h.bool(o.LostEternal)
	h.bool(o.StartingItem)
	h.bool(o.Flipped)
	h.bool(o.NoAbilities)
	h.bool(o.DoubleRewards)
	h.bool(o.NoSpoils)
	// The rare part behind a presence byte. An empty one is none: a save
	// writes no field of it, so the loaded game has none (ADR 050).
	x := o.ObjectExtra
	if x.empty() {
		h.bool(false)
		return
	}
	h.bool(true)
	h.objectExtra(x)
}

func (h *hasher) objectExtra(x *ObjectExtra) {
	h.int(x.Damage)
	h.int(x.HitsThisTurn)
	h.int(len(x.Counters))
	for i := range x.Counters {
		h.counter(&x.Counters[i])
	}
	h.str(string(x.CopyOf))
	h.bool(x.CopyThisTurn)
	h.bool(x.CopyTillYourTurn)
	h.int(len(x.CopiesUnder))
	for i := range x.CopiesUnder {
		h.gain(&x.CopiesUnder[i])
	}
	h.str(string(x.Gained))
	h.int(x.GainedTill)
	h.int(len(x.MoreGained))
	for i := range x.MoreGained {
		h.gain(&x.MoreGained[i])
	}
	h.int(x.ATKSet)
	h.ids(x.Under)
	h.int(x.KilledBy)
	h.int(x.KilledOn)
	h.int(x.Chosen)
	h.int(x.ChosenAt)
	h.seats(x.ShareRewards)
}

func (h *hasher) zone(z *Zone) {
	h.int(int(z.Kind))
	h.int(int(z.Deck))
	h.int(int(z.Slot))
	h.int(z.Index)
}

func (h *hasher) gain(g *Gain) {
	h.str(string(g.Card))
	h.int(g.Till)
}

func (h *hasher) slot(s *Slot) { h.ids(s.Cards) }

func (h *hasher) action(a *Action) {
	h.int(int(a.Kind))
	h.int(int(a.Player))
	h.int(int(a.Object))
	h.int(a.Amount)
	h.int(int(a.From))
	if present(h, a.Ask) {
		h.asking(a.Ask)
	}
	h.bool(a.Reroll)
	h.bool(a.Penalty)
	h.bool(a.Reward)
	h.bool(a.Purchase)
	h.int(len(a.Applied))
	for i := range a.Applied {
		h.replacementRef(&a.Applied[i])
	}
}

func (h *hasher) asking(a *Asking) {
	h.abilityRef(&a.Ability)
	h.int(a.Mode)
	h.int(a.RollResult)
	h.int(a.Effect)
	h.int(a.Key)
	h.int(int(a.Controller))
	h.int(int(a.Source))
	h.int(len(a.Targets))
	for i := range a.Targets {
		h.chosen(&a.Targets[i])
	}
	h.ints(a.Answers)
	h.ids(a.Order)
	h.int(int(a.EventPlayer))
	h.int(a.EventAmount)
	h.int(a.EventStack)
	h.int(int(a.EventObject))
	h.int(int(a.EventSource))
	h.int(a.EventBy)
	h.ints(a.Noted)
	if present(h, a.Pushing) {
		h.stackItem(a.Pushing)
	}
}

func (h *hasher) abilityRef(a *AbilityRef) {
	h.str(string(a.Card))
	h.int(a.Index)
	h.bool(a.Lingering)
}

func (h *hasher) chosen(c *Chosen) {
	h.int(int(c.Kind))
	h.int(int(c.Player))
	h.int(int(c.Object))
	h.int(c.StackID)
	h.bool(c.Spent)
}

func (h *hasher) replacementRef(r *ReplacementRef) {
	h.int(int(r.Object))
	h.int(r.Index)
}

func (h *hasher) attack(a *AttackState) {
	h.int(a.LastRoll)
	h.bool(a.On)
	h.bool(a.Started)
	h.int(int(a.Target))
	h.int(int(a.Revealed))
	h.bool(a.Deck)
	h.int(a.Rolls)
	h.bool(a.StopAfter)
	h.seats(a.Helpers)
	h.seats(a.Queue)
	h.seats(a.Share)
}

func (h *hasher) choice(c *Choice) {
	h.int(int(c.Purpose))
	h.int(int(c.Player))
	h.str(c.Rule)
	h.int(len(c.Replacements))
	for i := range c.Replacements {
		h.replacementRef(&c.Replacements[i])
	}
	h.ids(c.Objects)
	h.int(len(c.Previews))
	for i := range c.Previews {
		h.replacementPreview(&c.Previews[i])
	}
	if present(h, c.Damage) {
		h.pendingDamage(c.Damage)
	}
	h.int(len(c.Steps))
	for i := range c.Steps {
		h.damageStep(&c.Steps[i])
	}
	h.bool(c.Deck)
	h.bool(c.Random)
	h.ints(c.Slots)
	h.int(len(c.Targets))
	for i := range c.Targets {
		h.chosen(&c.Targets[i])
	}
	h.ints(c.Indexes)
	h.int(len(c.Abilities))
	for i := range c.Abilities {
		h.abilityRef(&c.Abilities[i])
	}
	if present(h, c.Ask) {
		h.asking(c.Ask)
	}
	h.msg(&c.Question)
	h.int(int(c.Subject))
	if present(h, c.Look) {
		h.deckLook(c.Look)
	}
	h.int(int(c.Owner))
	h.int(int(c.To))
	h.int(c.Amount)
}

func (h *hasher) replacementPreview(p *ReplacementPreview) {
	h.int(len(p.Actions))
	for i := range p.Actions {
		h.action(&p.Actions[i])
	}
	h.int(len(p.Unused))
	for i := range p.Unused {
		h.replacementRef(&p.Unused[i])
	}
	h.bool(p.Again)
	if present(h, p.Damage) {
		h.int(*p.Damage)
	}
}

func (h *hasher) pendingDamage(d *PendingDamage) {
	h.stackItem(&d.Item)
	h.int(len(d.Done))
	for i := range d.Done {
		h.damageStep(&d.Done[i])
	}
	h.bool(d.Increased)
}

func (h *hasher) damageStep(s *DamageStep) {
	h.bool(s.Shield)
	h.int(int(s.Object))
}

func (h *hasher) deckLook(l *DeckLook) {
	h.int(int(l.Deck))
	h.int(l.Count)
}

func (h *hasher) activation(a *Activation) {
	h.int(int(a.Player))
	h.int(int(a.Source))
	h.abilityRef(&a.Ability)
	h.bool(a.Loot)
	h.bool(a.Copy)
	h.int(a.Mode)
	h.int(len(a.Chosen))
	for i := range a.Chosen {
		h.chosen(&a.Chosen[i])
	}
	h.strs(a.Counters)
	h.int(int(a.Window))
}

func (h *hasher) pendingTrigger(t *PendingTrigger) {
	h.abilityRef(&t.Ability)
	h.int(int(t.Source))
	h.int(int(t.Controller))
	h.str(string(t.On))
	h.int(int(t.EventPlayer))
	h.int(t.EventAmount)
	h.int(t.EventStack)
	h.int(int(t.EventObject))
	h.int(int(t.EventSource))
	h.int(t.EventBy)
	h.int(t.RollResult)
	h.int(t.Mode)
	h.int(len(t.Targets))
	for i := range t.Targets {
		h.chosen(&t.Targets[i])
	}
}

func (h *hasher) boost(b *Boost) {
	h.int(int(b.Stat))
	h.int(int(b.Player))
	h.int(int(b.Object))
	h.int(b.Amount)
	h.int(int(b.Source))
	h.int(b.Since)
}

func (h *hasher) shield(s *Shield) {
	h.target(&s.Target)
	h.int(s.Amount)
	h.int(s.Cap)
	h.bool(s.Pool)
	h.int(int(s.Source))
}

func (h *hasher) target(t *Target) {
	h.int(int(t.Object))
	h.int(int(t.Player))
	h.bool(t.IsPlayer)
}

func (h *hasher) lingering(l *Lingering) {
	h.abilityRef(&l.Ability)
	h.int(int(l.Source))
	h.int(int(l.Controller))
}

func (h *hasher) marker(m *Marker) {
	h.int(int(m.Object))
	h.int(int(m.Kind))
	h.int(int(m.Stat))
	h.int(m.From)
	h.int(m.To)
}

func (h *hasher) rewardChange(r *RewardChange) {
	h.int(int(r.Object))
	h.bool(r.Set)
	h.int(int(r.Kind))
	h.int(r.Amount)
}

func (h *hasher) manyDice(m *ManyDice) {
	h.int(int(m.Chooser))
	h.int(m.Dice)
	h.ints(m.Values)
	h.int(m.StackID)
	h.int(int(m.Source))
}

func (h *hasher) stackItem(s *StackItem) {
	h.int(s.ID)
	h.int(int(s.Kind))
	h.int(int(s.Controller))
	h.int(int(s.Source))
	h.ints(s.Noted)
	h.bool(s.Chose)
	h.str(string(s.Card))
	h.int(s.Roll)
	h.int(s.Amount)
	h.msg(&s.Label)
	h.target(&s.Target)
	h.bool(s.Attack)
	h.abilityRef(&s.Ability)
	h.int(s.Mode)
	h.int(len(s.Targets))
	for i := range s.Targets {
		h.chosen(&s.Targets[i])
	}
	h.abilityRef(&s.RollFor)
	h.int(s.RollResult)
	h.int(int(s.EventPlayer))
	h.int(s.EventAmount)
	h.int(s.EventStack)
	h.int(int(s.EventObject))
	h.int(int(s.EventSource))
	h.int(s.EventBy)
	h.int(s.Reward)
	h.int(s.Checked)
	h.str(s.Text)
	h.str(string(s.SourceCard))
	h.str(string(s.TargetCard))
	h.int(len(s.Sources))
	for i := range s.Sources {
		h.statSource(&s.Sources[i])
	}
	h.int(s.Final)
}

func (h *hasher) statSource(s *StatSourceView) {
	h.str(s.Stat)
	h.int(int(s.Source))
	h.str(string(s.Card))
	h.int(s.Amount)
	h.str(s.Lasts)
	h.msg(&s.When)
	h.bool(s.Everyone)
	h.ints(s.Numbers)
}

func (h *hasher) rollThrow(r *RollThrow) {
	h.int(r.StackID)
	h.int(r.Throw)
}

func (h *hasher) turn(t *Turn) {
	h.int(int(t.Active))
	h.int(t.Number)
	h.int(int(t.Step))
	h.int(t.LootPlays)
	h.int(t.Attacks)
	h.int(t.Purchases)
	h.int(t.AttackRolls)
	h.int(t.BonusLootUsed)
	h.int(t.BonusAttacksUsed)
	h.int(t.BonusPurchasesUsed)
	h.int(int(t.MustAttack))
	h.ids(t.MustAttackMore)
	h.int(int(t.ManualAttack))
	h.ids(t.ManualMore)
	h.int(t.MustAttacks)
	h.int(t.MustAttackDeck)
	h.refs(t.MustAttackOneOfCards)
	h.int(len(t.MustAttackMoreOf))
	for _, s := range t.MustAttackMoreOf {
		h.refs(s)
	}
	h.bool(t.RandomAttackMade)
	h.int(t.DeckAttacks)
	h.bool(t.AttackNow)
	h.int(t.DeckAttacksMade)
	h.int(t.ShopBought)
	h.bool(t.FreeShopItem)
	h.bool(t.EndDeclared)
	h.bool(t.DeathEnd)
	h.seats(t.NextHelpers)
	h.seats(t.NextShare)
	h.bool(t.MonsterDied)
	h.bool(t.RoomReplaced)
	h.ids(t.LateRooms)
	h.bool(t.Entered)
}

func (h *hasher) priority(p *Priority) {
	h.bool(p.Open)
	h.int(int(p.Holder))
	h.int(p.Passes)
	h.bool(p.Deferred)
}

func (h *hasher) prompt(p *Prompt) {
	h.int(int(p.Kind))
	h.int(int(p.Player))
	h.int(p.Count)
	h.msgs(p.Options)
	h.int(int(p.Purpose))
	h.msg(&p.Text)
	if present(h, p.Look) {
		h.deckLook(p.Look)
	}
	h.seats(p.Players)
	if present(h, p.Roller) {
		h.int(int(*p.Roller))
	}
}

func (h *hasher) challenge(c *ChallengeState) {
	h.str(c.ID)
	h.str(c.Difficulty)
	h.int(c.Timer)
	h.int(int(c.Card))
	h.int(len(c.Presents))
	for i := range c.Presents {
		h.present(&c.Presents[i])
	}
	h.bool(c.Holidays)
	h.bool(c.Lost)
	h.msg(&c.Reason)
	h.int(int(c.Starter))
	h.ids(c.TurnFrom)
	h.ids(c.RoundFrom)
	h.int(c.RoomTurn)
}

func (h *hasher) present(p *Present) {
	h.str(p.Kind)
	h.int(int(p.Object))
	h.bool(p.Destroyed)
	h.bool(p.Flipped)
}

func (h *hasher) intent(in *Intent) {
	h.int(int(in.Player))
	h.int(int(in.Kind))
	h.ids(in.Objects)
	h.int(in.Choice)
	h.int(in.Amount)
}

func (h *hasher) event(e *Event) {
	h.str(string(e.Kind))
	h.int(int(e.Player))
	h.int(int(e.Object))
	h.str(string(e.Card))
	h.int(e.Amount)
	h.str(e.Text)
	h.msg(&e.Label)
	h.bool(e.Private)
	h.seats(e.SeenBy)
	h.int(int(e.Prev))
	h.int(int(e.Source))
	h.int(e.StackID)
	h.ints(e.Dice)
	h.int(e.By)
	if present(h, e.Item) {
		h.stackItem(e.Item)
	}
	h.int(len(e.Sources))
	for i := range e.Sources {
		h.statSource(&e.Sources[i])
	}
	if present(h, e.Deck) {
		h.int(int(e.Deck.Deck))
		h.int(e.Deck.Depth)
	}
}
