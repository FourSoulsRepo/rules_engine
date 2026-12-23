package cardkit

import (
	engine "github.com/FourSoulsRepo/rules_engine"
)

// EndOfTurnIf triggers at the end of your turn when cond holds.
func EndOfTurnIf(cond func(g *engine.Game, p engine.PlayerID) bool) engine.Trigger {
	return engine.Trigger{On: engine.EvEndOfTurn, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		p := g.Object(self).Controller
		return e.Player == p && cond(g, p)
	}}
}

// OnYourAttackRollOf triggers when the controller's attack roll
// resolves as n.
func OnYourAttackRollOf(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Amount == g.Num(self, engine.NumRoll, n) && e.Text == "attack" && e.Player == g.Object(self).Controller
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// WhenYouDealCombatDamage is "each time you deal combat damage": to a
// monster or to a player you attack, or to the attacker when you are
// attacked and they miss (R-ATK-20). "You" is the player who dealt it,
// not the active player: a helper deals their own (R-ATK-21; owner,
// 2026-12-23, House; 19.308). The Wiz, Book of Virtues.
func WhenYouDealCombatDamage() engine.Trigger {
	return youDealCombatDamage(false, 0)
}

// WhenYouDealCombatDamageToAMonster is "each time you deal combat damage
// to a monster", on an attack roll of roll (0: any roll). Only a monster:
// never a player you attack (owner, 2026-12-23). The roll is a printed
// number (ADR 046 item 11). Abel, Brimstone, Soy Milk, Mom's Knife.
func WhenYouDealCombatDamageToAMonster(roll int) engine.Trigger {
	return youDealCombatDamage(true, roll)
}

// youDealCombatDamage is the one rule of both: combat damage the
// controller dealt (Event.By), to a monster only if toMonster, on an
// attack roll of roll if not 0. c.EventObject is the monster.
func youDealCombatDamage(toMonster bool, roll int) engine.Trigger {
	var nums []engine.Number
	if roll != 0 {
		nums = []engine.Number{{Kind: engine.NumRoll, Value: roll}}
	}
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		me := g.Object(self).Controller
		if e.Text != "combat" || me == engine.NoPlayer || e.By != int(me)+1 {
			return false
		}
		if toMonster && (e.Player != engine.NoPlayer || e.Object == 0) {
			return false
		}
		return roll == 0 || g.Attack.LastRoll == g.Num(self, engine.NumRoll, roll)
	}, Numbers: nums}
}

// AttackRollOnThis triggers when the attacking player's attack roll
// against this monster resolves as n.
func AttackRollOnThis(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Amount == g.Num(self, engine.NumRoll, n) && e.Text == "attack" && g.Attack.Target == self
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// PlayerRollOf triggers when a player's roll resolves as n.
func PlayerRollOf(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Amount == g.Num(self, engine.NumRoll, n) && e.Player != engine.NoPlayer
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// WhenThisTakesDamage triggers when this monster takes damage; combat
// only, if set.
func WhenThisTakesDamage(combat bool) engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Object == self && (!combat || e.Text == "combat")
	}}
}

// WhenThisDealsDamage triggers when this monster damages a player;
// combat only, if set. c.EventPlayer is the player.
func WhenThisDealsDamage(combat bool) engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Source == self && e.Player != engine.NoPlayer && (!combat || e.Text == "combat")
	}}
}

// WhenYouGainThis triggers when the controller gains this item: from the
// treasure deck, by a purchase, or by a search; not when it is given or
// stolen (R-MECH-35: "When you gain or purchase this").
func WhenYouGainThis() engine.Trigger {
	return engine.Trigger{On: engine.EvGainedItem, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Object == self
	}}
}

// WhenAPlayerGainsATreasure triggers when a player gains a treasure: a card
// from the treasure deck, bought from it too; not a shop item (R-CARD-37).
func WhenAPlayerGainsATreasure() engine.Trigger {
	return engine.Trigger{On: engine.EvGainedTreasure, Match: func(_ *engine.Game, _ engine.ObjectID, e engine.Event) bool {
		return e.Text == "" || e.Text == "searched"
	}}
}
