// Package cardkit holds pieces many cards share, in every set.
package cardkit

import (
	engine "github.com/FourSoulsRepo/rules_engine"
)

// ExtraLoot is every Base Game character's ↷ ability. It can be used on
// any player's turn, in response to anything. "an additional" prints no
// number (ADR 046).
var ExtraLoot = engine.Ability{
	Kind:    engine.Activated,
	Text:    "↷: Play an additional loot card this turn.",
	Costs:   []engine.Cost{engine.Tap()},
	Effects: []engine.Effect{engine.Unprinted(engine.AddLootPlays(1))},
}

// RechargeAtEndOfTurn is "At the end of your turn, recharge this".
var RechargeAtEndOfTurn = engine.Ability{
	Kind:    engine.Triggered,
	Text:    "At the end of your turn, recharge this.",
	Trigger: engine.AtEndOfYourTurn(),
	Effects: []engine.Effect{engine.RechargeSelf()},
}

// NumbersIn lists the printed numbers of effects, as CardNumbers finds
// them in an ability's effects.
func NumbersIn(effects ...engine.Effect) []engine.Number {
	return engine.CardNumbers(engine.CardDef{Abilities: []engine.Ability{{Effects: effects}}})
}

// Listing is e listing the printed numbers of the effects it runs in
// its closure (NumbersIn); e is an Ask or an EffectFunc
// (engine.Numbered). With no numbers it is e itself.
func Listing(e engine.Effect, effects ...engine.Effect) engine.Effect {
	ns := NumbersIn(effects...)
	if len(ns) == 0 {
		return e
	}
	return engine.Numbered(e, ns...)
}

// UnprintedStatic is s whose amount the card writes in words ("an
// additional time"): its amount becomes a Value func, which has no
// number Magic Marker may change (ADR 046 item 4).
func UnprintedStatic(s engine.Static) engine.Static {
	n := s.Amount
	s.Value = func(*engine.Game, engine.ObjectID) int { return n }
	return s
}

// Additional is "you may … an additional time" as a static: YouHave(s,
// 1) whose 1 the card writes in words (UnprintedStatic).
func Additional(s engine.Stat) engine.Static {
	return UnprintedStatic(engine.YouHave(s, 1))
}

// EndYourTurn is "If it's your turn, cancel everything that hasn't
// resolved and end it".
var EndYourTurn = engine.EffectFunc(func(c *engine.Ctx) {
	if c.Controller == c.G.Turn.Active {
		c.G.EndTurnNow()
	}
})

// FirstAttackRollATK is "You have +1 ATK for your first attack roll each turn".
var FirstAttackRollATK = engine.Static{
	Stat:   engine.StatPlayerATK,
	Amount: 1,
	When:   WhenFirstAttackRoll,
	Applies: func(g *engine.Game, self engine.ObjectID, p engine.PlayerID, _ engine.ObjectID) bool {
		return g.Object(self).Controller == p && p == g.Turn.Active && g.Attack.On && g.Turn.AttackRolls == 1
	},
}
