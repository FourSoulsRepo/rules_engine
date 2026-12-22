package g2

import engine "github.com/FourSoulsRepo/rules_engine"

// More Options (Passive Treasure Card)
//
//	At the start of your turn, you may look at the top 2 cards of the treasure deck.
//	You may purchase an additional time on your turn.
var moreOptions = engine.CardDef{
	Ref:     "more_options",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Statics: []engine.Static{anAdditionalPurchase},
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "At the start of your turn, you may look at the top 2 cards of the treasure deck.",
		Trigger: engine.AtStartOfYourTurn(),
		Effects: []engine.Effect{engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
			c.G.LookAt(c.Controller, c.G.DeckTop(engine.TreasureDeck, c.Num(engine.NumText, 2))...)
		}), engine.Number{Kind: engine.NumText, Value: 2})},
	}},
}

// anAdditionalPurchase: "You may purchase an additional time on your
// turn". "an additional" prints no number, so its 1 is a Value func: a
// Value has no number Magic Marker may change (ADR 046 item 4).
var anAdditionalPurchase = engine.Static{
	Stat: engine.StatPurchases,
	Applies: func(g *engine.Game, self engine.ObjectID, p engine.PlayerID, _ engine.ObjectID) bool {
		return g.Object(self).Controller == p
	},
	Value: func(*engine.Game, engine.ObjectID) int { return 1 },
}
