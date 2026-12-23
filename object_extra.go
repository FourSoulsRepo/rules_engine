package rulesengine

import "slices"

// Extra returns the object's rare part for a write, made on first use.
// A read uses the methods below instead: they make nothing. Set a field
// to zero without making the part: if x := o.ObjectExtra; x != nil.
func (o *Object) Extra() *ObjectExtra {
	if o.ObjectExtra == nil {
		o.ObjectExtra = new(ObjectExtra)
	}
	return o.ObjectExtra
}

// empty reports whether every field of x is zero; nil is empty. An empty
// part hashes as none, as a save writes none (hash.go).
func (x *ObjectExtra) empty() bool {
	return x == nil || x.Damage == 0 && x.HitsThisTurn == 0 && len(x.Counters) == 0 &&
		x.CopyOf == "" && !x.CopyThisTurn && !x.CopyTillYourTurn && len(x.CopiesUnder) == 0 &&
		x.Gained == "" && x.GainedTill == 0 && len(x.MoreGained) == 0 && x.ATKSet == 0 &&
		len(x.Under) == 0 && x.KilledBy == 0 && x.KilledOn == 0 && x.Chosen == 0 &&
		x.ChosenAt == 0 && len(x.ShareRewards) == 0
}

// cloneExtra is a deep copy of x; nil stays nil.
func cloneExtra(x *ObjectExtra) *ObjectExtra {
	if x == nil {
		return nil
	}
	c := *x
	c.Counters = slices.Clone(x.Counters)
	c.CopiesUnder = slices.Clone(x.CopiesUnder)
	c.MoreGained = slices.Clone(x.MoreGained)
	c.Under = slices.Clone(x.Under)
	c.ShareRewards = slices.Clone(x.ShareRewards)
	return &c
}

// clearCounters takes every counter away.
func (o *Object) clearCounters() {
	if x := o.ObjectExtra; x != nil {
		x.Counters = nil
	}
}

// The reads of the rare part; nil reads as zero.

// Damage is the damage on the object.
func (o *Object) Damage() int { return o.extraOrZero().Damage }

// HitsThisTurn counts the times it took damage this turn.
func (o *Object) HitsThisTurn() int { return o.extraOrZero().HitsThisTurn }

// Counters are the object's counters; do not change the list in place.
func (o *Object) Counters() []Counter { return o.extraOrZero().Counters }

// CopyOf is the card this object is a copy of, or "".
func (o *Object) CopyOf() CardRef { return o.extraOrZero().CopyOf }

// CopyThisTurn reports whether the copy ends at the end of the turn.
func (o *Object) CopyThisTurn() bool { return o.extraOrZero().CopyThisTurn }

// CopyTillYourTurn reports whether the copy ends as its controller's turn starts.
func (o *Object) CopyTillYourTurn() bool { return o.extraOrZero().CopyTillYourTurn }

// CopiesUnder are the older copies CopyOf covers, oldest first.
func (o *Object) CopiesUnder() []Gain { return o.extraOrZero().CopiesUnder }

// Gained is a card whose abilities this object has too, or "".
func (o *Object) Gained() CardRef { return o.extraOrZero().Gained }

// GainedTill is when Gained ends.
func (o *Object) GainedTill() int { return o.extraOrZero().GainedTill }

// MoreGained are the gains after the first.
func (o *Object) MoreGained() []Gain { return o.extraOrZero().MoreGained }

// ATKSet is the object's set ATK plus 1, or 0 if none is set.
func (o *Object) ATKSet() int { return o.extraOrZero().ATKSet }

// Under lists the cards put under this object.
func (o *Object) Under() []ObjectID { return o.extraOrZero().Under }

// KilledBy is who brought it to 0 HP, plus 1; see Killer.
func (o *Object) KilledBy() int { return o.extraOrZero().KilledBy }

// KilledOn is the attack roll it died on, if it was combat.
func (o *Object) KilledOn() int { return o.extraOrZero().KilledOn }

// Chosen is the number the card's ability chose and keeps; 0 if none.
func (o *Object) Chosen() int { return o.extraOrZero().Chosen }

// ChosenAt is Game.Throws when Chosen was chosen.
func (o *Object) ChosenAt() int { return o.extraOrZero().ChosenAt }

// ShareRewards also gain the dead card's rewards.
func (o *Object) ShareRewards() []PlayerID { return o.extraOrZero().ShareRewards }

// noExtra is what a nil rare part reads as; never written.
var noExtra ObjectExtra

func (o *Object) extraOrZero() *ObjectExtra {
	if o.ObjectExtra == nil {
		return &noExtra
	}
	return o.ObjectExtra
}
