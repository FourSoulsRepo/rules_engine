package rulesengine

import (
	"maps"
	"slices"
)

// Clone returns a deep copy of the game, written out by hand: a bot
// copies the game for every move it tries (ADR 033, Decision 3).
//
// The copy saves to the same bytes and has the same checksum; it shares
// no slice, map or pointer with the game, so a change to one never shows
// in the other. Only the card definitions are shared: they never change.
// Like a save and a load, it leaves out the events of the last step.
// Unlike a save (EV-13), it also leaves out the forced dice and picks
// (forcedRolls, forcedPicks): a copy is a bot's world or a preview, and
// a bot never knows a tutorial's dice (Setup.Rolls, ADR 043); the real
// game keeps them.
//
// A new field of Game, or of a type inside it, needs a line here and in
// CloneRules (enginetest/clone.go); TestCloneCoversEveryField fails until both
// are there.
//
// Clone keeps the save log (the origin and the steps since it), so the
// copy saves at a nested ask and survives an engine bug as the game
// does. A copy that needs neither, a bot's world or a preview, takes
// Snapshot instead.
func (g *Game) Clone() (*Game, error) {
	return g.clone(true), nil
}

// Snapshot returns a deep copy of the game like Clone, but without the
// save log (EV-53): for a bot's world or a preview that is played on and
// thrown away. Its save tracking is off, as an imagined world's (ADR 033,
// Decision 2): an engine bug in its Apply breaks it (ErrBroken) instead
// of restoring it, and Save at a nested ask fails. Save at a clean state
// works, and turns the tracking on from there.
func (g *Game) Snapshot() *Game {
	return g.clone(false)
}

// SnapshotInto is Snapshot written over dst, a game no one uses any
// more: dst's object list is reused when it has room, so a bot that
// copies a world for every playout makes most of its copies without
// garbage (GR-40, GR-41). The result is the same game Snapshot gives:
// the same save bytes and checksum, sharing nothing with g.
//
// dst must be a copy made by Snapshot, Clone or SnapshotInto, or nil,
// which makes a new one. Whatever dst was is lost, and so is anything
// read from it that points into it (a *Object). It returns dst.
func (g *Game) SnapshotInto(dst *Game) *Game {
	if dst == nil {
		return g.Snapshot()
	}
	if dst == g {
		panic("rulesengine: SnapshotInto of a game into itself")
	}
	g.cloneTo(dst, false, dst.Objects)
	return dst
}

// clone is Clone; with keepSaved false it is Snapshot: the copy keeps
// no save tracking (saved) and logs none (19.213, EV-53).
func (g *Game) clone(keepSaved bool) *Game {
	c := new(Game)
	g.cloneTo(c, keepSaved, nil)
	return c
}

// cloneTo writes the copy of clone into c. objs is an object list c may
// reuse (SnapshotInto); nil makes a new one.
func (g *Game) cloneTo(c *Game, keepSaved bool, objs []Object) {
	*c = *g
	c.Players = clonePlayers(g.Players)
	c.Objects = cloneObjectsInto(objs, g.Objects)
	for i := range g.Decks {
		c.Decks[i] = slices.Clone(g.Decks[i])
		c.Discards[i] = slices.Clone(g.Discards[i])
	}
	c.Shop = cloneSlots(g.Shop)
	c.Monsters = cloneSlots(g.Monsters)
	c.Rooms = cloneSlots(g.Rooms)
	c.Bosses = cloneSlots(g.Bosses)
	c.Minions = cloneSlots(g.Minions)
	c.Outside = slices.Clone(g.Outside)
	c.BonusSouls = slices.Clone(g.BonusSouls)
	c.Queue = cloneActions(g.Queue)
	c.Attack = g.Attack.clone()
	c.Choice = clonePtr(g.Choice, (*Choice).clone)
	c.StartChoices = cloneEach(g.StartChoices, (*Choice).clone)
	c.Throw = clonePtr(g.Throw, func(t *Throw) Throw { return *t })
	c.FirstRoll = clonePtr(g.FirstRoll, (*FirstRoll).clone)
	c.Activating = clonePtr(g.Activating, (*Activation).clone)
	c.PendingTriggers = cloneEach(g.PendingTriggers, func(t *PendingTrigger) PendingTrigger {
		t2 := *t
		t2.Targets = slices.Clone(t.Targets)
		return t2
	})
	c.Boosts = slices.Clone(g.Boosts)
	c.RollThrows = slices.Clone(g.RollThrows)
	c.Shields = slices.Clone(g.Shields)
	c.Lingering = slices.Clone(g.Lingering)
	c.Markers = slices.Clone(g.Markers)
	c.RewardChanges = slices.Clone(g.RewardChanges)
	c.ManyDice = cloneEach(g.ManyDice, func(m *ManyDice) ManyDice {
		m2 := *m
		m2.Values = slices.Clone(m.Values)
		return m2
	})
	c.Stack = cloneEach(g.Stack, (*StackItem).clone)
	c.Turn = g.Turn.clone()
	c.Waiting = g.Waiting.clone()
	c.Winners = slices.Clone(g.Winners)
	c.Challenge = clonePtr(g.Challenge, (*ChallengeState).clone)
	c.Teams = slices.Clone(g.Teams)
	c.Sets = slices.Clone(g.Sets)
	c.Banned = slices.Clone(g.Banned)
	c.asks = maps.Clone(g.asks) // an askEffect holds functions only
	if keepSaved {
		c.saved.since = cloneEach(g.saved.since, (*ReplayStep).clone) // origin is never changed in place
	} else {
		c.saved = tracking{off: true}
	}
	c.maxHP = maps.Clone(g.maxHP)
	c.events = nil
	c.forcedRolls = nil
	c.forcedPicks, c.pickCount, c.pickErr = nil, 0, nil
	c.changes = nil // the event check's log (TakeSnapshot) stays with the game
}

// cloneEach copies a slice, each element by one; nil stays nil and
// empty stays empty, so the copy saves to the same bytes.
func cloneEach[T any](s []T, one func(*T) T) []T {
	if s == nil {
		return nil
	}
	out := make([]T, len(s))
	for i := range s {
		out[i] = one(&s[i])
	}
	return out
}

// clonePtr copies the value p points to; nil stays nil.
func clonePtr[T any](p *T, one func(*T) T) *T {
	if p == nil {
		return nil
	}
	v := one(p)
	return &v
}

func clonePlayers(ps []Player) []Player {
	return cloneEach(ps, func(p *Player) Player {
		c := *p
		c.Hand = slices.Clone(p.Hand)
		c.InPlay = slices.Clone(p.InPlay)
		c.Counters = slices.Clone(p.Counters)
		c.SkipSources = slices.Clone(p.SkipSources)
		return c
	})
}

// objectsRoom is the spare room a copy's object list gets: a move makes
// a new object, so without it the first move of a bot's playout copies
// the whole list again (EV-52). 32 objects are about 11 KB.
const objectsRoom = 32

// cloneObjectsInto copies the objects in one go, with spare room for
// new ones; each rare part gets its own (ADR 050). nil stays nil. The
// copy goes into buf when it has that room and is not objs' own list;
// buf's old objects past the copy are cleared, so a later move sees an
// empty slot, as in a new list.
func cloneObjectsInto(buf, objs []Object) []Object {
	if objs == nil {
		return nil
	}
	var out []Object
	if cap(buf) >= len(objs)+objectsRoom && (cap(objs) == 0 || &buf[:1][0] != &objs[:1][0]) {
		out = buf[:len(objs)]
		clear(out[len(objs):cap(out)])
	} else {
		out = make([]Object, len(objs), len(objs)+objectsRoom)
	}
	copy(out, objs)
	for i := range out {
		o := &out[i]
		if x := o.ObjectExtra; x != nil {
			o.ObjectExtra = cloneExtra(x)
		}
	}
	return out
}

func cloneSlots(ss []Slot) []Slot {
	return cloneEach(ss, func(s *Slot) Slot { return Slot{Cards: slices.Clone(s.Cards)} })
}

func cloneActions(as []Action) []Action { return cloneEach(as, (*Action).clone) }

func (a *Action) clone() Action {
	c := *a
	c.Ask = clonePtr(a.Ask, (*Asking).clone)
	c.Applied = slices.Clone(a.Applied)
	return c
}

func (a *Asking) clone() Asking {
	c := *a
	c.Targets = slices.Clone(a.Targets)
	c.Noted = slices.Clone(a.Noted)
	c.Answers = slices.Clone(a.Answers)
	c.Order = slices.Clone(a.Order)
	if a.Pushing != nil {
		p := a.Pushing.clone()
		c.Pushing = &p
	}
	return c
}

func (a AttackState) clone() AttackState {
	a.Helpers = slices.Clone(a.Helpers)
	a.Queue = slices.Clone(a.Queue)
	a.Share = slices.Clone(a.Share)
	return a
}

func (ch *Choice) clone() Choice {
	c := *ch
	c.Replacements = slices.Clone(ch.Replacements)
	c.Objects = slices.Clone(ch.Objects)
	c.Previews = cloneEach(ch.Previews, func(p *ReplacementPreview) ReplacementPreview {
		return ReplacementPreview{
			Actions: cloneActions(p.Actions), Unused: slices.Clone(p.Unused), Again: p.Again,
			Damage: clonePtr(p.Damage, func(n *int) int { return *n }),
		}
	})
	c.Damage = clonePtr(ch.Damage, func(d *PendingDamage) PendingDamage {
		return PendingDamage{Item: d.Item.clone(), Done: slices.Clone(d.Done), Increased: d.Increased}
	})
	c.Steps = slices.Clone(ch.Steps)
	c.Slots = slices.Clone(ch.Slots)
	c.Targets = slices.Clone(ch.Targets)
	c.Indexes = slices.Clone(ch.Indexes)
	c.Abilities = slices.Clone(ch.Abilities)
	c.Ask = clonePtr(ch.Ask, (*Asking).clone)
	c.Question = ch.Question.Clone()
	c.Look = clonePtr(ch.Look, func(l *DeckLook) DeckLook { return *l })
	return c
}

func (f *FirstRoll) clone() FirstRoll {
	c := *f
	c.Players = slices.Clone(f.Players)
	c.Rolls = slices.Clone(f.Rolls)
	return c
}

func (a *Activation) clone() Activation {
	c := *a
	c.Chosen = slices.Clone(a.Chosen)
	c.Counters = slices.Clone(a.Counters)
	return c
}

func (s *StackItem) clone() StackItem {
	c := *s
	c.Label = s.Label.Clone()
	c.Targets = slices.Clone(s.Targets)
	c.Noted = slices.Clone(s.Noted)
	c.Sources = cloneEach(s.Sources, func(v *StatSourceView) StatSourceView {
		c := *v
		c.When = v.When.Clone()
		c.Numbers = slices.Clone(v.Numbers)
		return c
	})
	return c
}

func (t Turn) clone() Turn {
	t.NextHelpers = slices.Clone(t.NextHelpers)
	t.MustAttackOneOfCards = slices.Clone(t.MustAttackOneOfCards)
	t.MustAttackMore = slices.Clone(t.MustAttackMore)
	t.ManualMore = slices.Clone(t.ManualMore)
	t.MustAttackMoreOf = cloneEach(t.MustAttackMoreOf, func(d *[]CardRef) []CardRef { return slices.Clone(*d) })
	t.NextShare = slices.Clone(t.NextShare)
	t.LateRooms = slices.Clone(t.LateRooms)
	return t
}

func (p Prompt) clone() Prompt {
	p.Options = cloneEach(p.Options, func(m *Msg) Msg { return m.Clone() })
	p.Text = p.Text.Clone()
	p.Look = clonePtr(p.Look, func(l *DeckLook) DeckLook { return *l })
	p.Players = slices.Clone(p.Players)
	p.Roller = clonePtr(p.Roller, func(r *PlayerID) PlayerID { return *r })
	return p
}

func (cs *ChallengeState) clone() ChallengeState {
	c := *cs
	c.Presents = slices.Clone(cs.Presents)
	c.Reason = cs.Reason.Clone()
	c.TurnFrom = slices.Clone(cs.TurnFrom)
	c.RoundFrom = slices.Clone(cs.RoundFrom)
	return c
}

// clone copies a replay step with its own object list.
func (r *ReplayStep) clone() ReplayStep {
	c := *r
	c.Intent.Objects = slices.Clone(r.Intent.Objects)
	return c
}
