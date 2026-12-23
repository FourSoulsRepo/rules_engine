package rulesengine

import "slices"

// How long a copy lasts (BecomeCopy).
const (
	CopyForGood      = 0                // "This change is indefinite" (Modeling Clay, Birthright)
	CopyEndOfTurn    = GainEndOfTurn    // "till end of turn" (Diplopia)
	CopyTillYourTurn = GainTillYourTurn // "till the start of your next turn" (Undefined)
)

// BecomeCopy makes an object a copy of card for as long as till says
// (R-MECH-08). The newest copy shows. A timed copy covers the copy
// before it, which shows again when the timed one ends (19.284: Modeling
// Clay as Diplopia copies Breakfast till end of turn, then is Diplopia
// again). A copy for good covers every older copy for good. A copy ends
// when the object leaves play: the new object is no copy (R-ZONE-01).
func (g *Game) BecomeCopy(id ObjectID, card CardRef, till int) {
	o := g.Object(id)
	under := o.copies()
	if till == CopyForGood {
		under = nil
	}
	o.setCopies(append(under, Gain{Card: card, Till: till}))
}

// copies lists the object's copies, oldest first; the last is CopyOf.
func (o *Object) copies() []Gain {
	if o.CopyOf() == "" {
		return nil
	}
	till := CopyForGood
	switch {
	case o.CopyThisTurn():
		till = CopyEndOfTurn
	case o.CopyTillYourTurn():
		till = CopyTillYourTurn
	}
	return append(slices.Clone(o.CopiesUnder()), Gain{Card: o.CopyOf(), Till: till})
}

// setCopies stores copies: the newest in CopyOf and its flags, so a
// save with one copy looks as before; the older ones in CopiesUnder.
func (o *Object) setCopies(cs []Gain) {
	if x := o.ObjectExtra; x != nil {
		x.CopyOf, x.CopyThisTurn, x.CopyTillYourTurn, x.CopiesUnder = "", false, false, nil
	}
	if len(cs) == 0 {
		return
	}
	top := cs[len(cs)-1]
	x := o.Extra()
	x.CopyOf, x.CopyThisTurn, x.CopyTillYourTurn = top.Card, top.Till == CopyEndOfTurn, top.Till == CopyTillYourTurn
	if len(cs) > 1 {
		x.CopiesUnder = slices.Clone(cs[:len(cs)-1])
	}
}

// endCopies ends the object's copies that last till: CopyEndOfTurn at
// the cleanup, CopyTillYourTurn as its controller's turn starts.
func (o *Object) endCopies(till int) {
	if o.CopyOf() == "" {
		return
	}
	o.setCopies(slices.DeleteFunc(o.copies(), func(c Gain) bool { return c.Till == till }))
}
