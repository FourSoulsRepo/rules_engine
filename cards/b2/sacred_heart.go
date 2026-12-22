package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	sacredHeartChangeTheN = engine.NewKey("card.sacred_heart.change_the_n_to_a")
	// The line before 32.11, with no {roll} or {n}: match records still show it.
	_ = engine.NewKey("card.sacred_heart.change_the_1_to_a")
)

// Sacred Heart (Passive Treasure Card)
//
//	When you would roll a 1, you may change the result to a 6.
var sacredHeart = engine.CardDef{
	Ref:     "sacred_heart",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 6}},
	Abilities: []engine.Ability{
		{
			Kind: engine.Triggered,
			Text: "When you would roll a 1, you may change the result to a 6.",
			Trigger: engine.Trigger{On: engine.EvRollWouldResolve, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
				return e.Amount == g.Num(self, engine.NumRoll, 1) && e.Player == g.Object(self).Controller
			}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 1}}},
			Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
				if a[0] == 0 {
					c.G.SetRoll(c.EventStack, c.Num(engine.NumText, 6), c.Source)
				}
			}, engine.Question{Text: sacredHeartChangeTheN, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
				// Both numbers as they read now (32.11).
				return []engine.Arg{engine.N("roll", c.Num(engine.NumRoll, 1)), engine.N("n", c.Num(engine.NumText, 6))}
			}})},
		},
	},
}
