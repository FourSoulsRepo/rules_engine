package rulesengine

// Allowed lists every intent player p may send right now (N-04). Each one
// is accepted by Apply; anything else is refused with a rule ID.
//
// For priority it returns one IntentGive per other player whose Amount
// is all the player's ¢; send any Amount from 1 to it (ADR 041).
//
// For a discard prompt it returns one template intent whose Objects are
// the cards to pick from; send Prompt().Count of them. For an order
// prompt it returns one intent with the cards in their order now; send
// them in the order wanted.
func (g *Game) Allowed(p PlayerID) []Intent {
	w := g.PromptFor(p)
	if g.Over || w.Player != p {
		return nil
	}
	var out []Intent
	try := func(in Intent) {
		if g.check(in) == nil {
			out = append(out, in)
		}
	}
	switch w.Kind {
	case PromptPriority:
		try(Intent{Player: p, Kind: IntentPass})
		try(Intent{Player: p, Kind: IntentEndTurn})
		try(Intent{Player: p, Kind: IntentAttack})
		try(Intent{Player: p, Kind: IntentPurchase})
		for _, id := range g.Players[p].Hand {
			try(Intent{Player: p, Kind: IntentPlayLoot, Objects: []ObjectID{id}})
		}
		for _, id := range append(g.controlled(p), g.roomsInPlay()...) {
			for i := range g.AbilitiesOf(id) {
				try(Intent{Player: p, Kind: IntentActivate, Objects: []ObjectID{id}, Choice: i})
			}
		}
		// One offer per other player, of all p's ¢: send any Amount
		// from 1 to it (ADR 041, item 4.1).
		for q := range g.Players {
			try(Intent{Player: p, Kind: IntentGive, Choice: q, Amount: g.Players[p].Cents})
		}
	case PromptChoose:
		for i := range w.Options {
			try(Intent{Player: p, Kind: IntentChoose, Choice: i})
		}
	case PromptDiscard:
		out = append(out, Intent{Player: p, Kind: IntentDiscard, Objects: append([]ObjectID(nil), g.Players[p].Hand...)})
	case PromptOrder:
		// One intent: the cards in their order now; send them reordered.
		out = append(out, Intent{Player: p, Kind: IntentOrder, Objects: append([]ObjectID(nil), g.Choice.Objects...)})
	case PromptThrow:
		out = append(out, Intent{Player: p, Kind: IntentThrow})
	case PromptNone, PromptGameOver:
	}
	return out
}

// CanAct reports whether p has anything to do besides passing. The server
// skips a player who cannot act (N-05, N-09). An offer of ¢ does not
// count: else every player with ¢ would stop each window (ADR 041, item
// 4.2).
func (g *Game) CanAct(p PlayerID) bool {
	for _, in := range g.Allowed(p) {
		if in.Kind != IntentPass && in.Kind != IntentGive {
			return true
		}
	}
	return false
}

// controlled lists the character and in-play objects of p.
func (g *Game) controlled(p PlayerID) []ObjectID {
	return append([]ObjectID{g.Players[p].Character}, g.Players[p].InPlay...)
}

// roomsInPlay lists the rooms on top of the room slots; the active
// player uses their abilities (R-CARD-36).
func (g *Game) roomsInPlay() []ObjectID {
	var out []ObjectID
	for _, s := range g.Rooms {
		if top, ok := s.TopOf(); ok && g.Object(top).Role == RoleRoom {
			out = append(out, top)
		}
	}
	return out
}
