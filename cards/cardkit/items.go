package cardkit

import (
	engine "github.com/FourSoulsRepo/rules_engine"
)

// RechargeAnItem is "you may recharge an item", picked on resolution; the
// last option declines. Only engine.Rechargeable items are offered
// (19.145).
var RechargeAnItem = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := RechargeableItems(c.G, engine.NoPlayer); a[0] >= 0 && a[0] < len(ids) {
		c.G.Recharge(ids[a[0]])
	}
}, engine.Question{Text: AskRechargeItem, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return append(c.G.Labels(RechargeableItems(c.G, engine.NoPlayer)), engine.AskNone.Msg())
}})

// RechargeableItems lists the engine.Rechargeable items player p
// controls, or every player's with NoPlayer, in seat order (19.146).
func RechargeableItems(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	return itemsWhere(g, p, engine.Rechargeable)
}

// DeactivatableItems lists the engine.Deactivatable items player p
// controls, or every player's with NoPlayer, in seat order (19.146).
func DeactivatableItems(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	return itemsWhere(g, p, engine.Deactivatable)
}

func itemsWhere(g *engine.Game, p engine.PlayerID, ok func(*engine.Game, engine.ObjectID) bool) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range AllItems(g) {
		if ok(g, id) && (p == engine.NoPlayer || g.Object(id).Controller == p) {
			out = append(out, id)
		}
	}
	return out
}

// AllItems lists every item players control, in seat order.
func AllItems(g *engine.Game) []engine.ObjectID {
	var out []engine.ObjectID
	for _, pl := range g.Players {
		for _, id := range pl.InPlay {
			if g.Object(id).Role == engine.RoleItem {
				out = append(out, id)
			}
		}
	}
	return out
}

// GiveThisAway is "give this to another player" (the haunts).
var GiveThisAway = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] >= 0 {
		c.G.GainControl(OtherPlayers(c)[a[0]], c.Source)
	}
}, engine.Question{Text: AskGiveThis, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return PlayerLabels(c.G, OtherPlayers(c))
}})

// GuppyItems counts the Guppy items p controls; a gained -Guppy-
// counts too (S-DCR #58).
func GuppyItems(g *engine.Game, p engine.PlayerID) int {
	n := 0
	for _, id := range g.Players[p].InPlay {
		if g.Object(id).Role == engine.RoleItem && g.Guppy(id) {
			n++
		}
	}
	return n
}

// ItemsOf lists the items p controls, or every player's for NoPlayer.
func ItemsOf(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	var out []engine.ObjectID
	for _, pl := range g.Players {
		if p != engine.NoPlayer && pl.ID != p {
			continue
		}
		for _, id := range pl.InPlay {
			if g.Object(id).Role == engine.RoleItem {
				out = append(out, id)
			}
		}
	}
	return out
}
