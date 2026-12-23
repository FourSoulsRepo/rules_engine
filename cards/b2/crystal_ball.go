package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Crystal Ball (Active Treasure Card)
//
//	{Tap Effect}Before a dice is rolled, choose a number. If the next roll is that number, loot 3.
var crystalBall = engine.CardDef{
	Ref:     "crystal_ball",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Tap:     true,
	Numbers: []engine.Number{{Kind: engine.NumLoot, Value: 3}},
	Dice: func(g *engine.Game, self engine.ObjectID) []int {
		if n := g.Object(self).Chosen(); n > 0 {
			return []int{n}
		}
		return nil
	},
	Abilities: []engine.Ability{
		{
			Kind:  engine.Activated,
			Text:  "↷: Before a dice is rolled, choose a number. If the next roll is that number, loot 3.",
			Costs: []engine.Cost{engine.Tap()},
			Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
				o := c.G.Object(c.Source)
				x := o.Extra()
				x.Chosen, x.ChosenAt = a[0]+1, c.G.ThrowMark() // a roll thrown already is no "next roll" (19.291)
			}, engine.Question{Text: cardkit.AskWhichNumber, Options: cardkit.DieFaces})},
		},
		{
			Kind: engine.Triggered,
			Text: "If the next roll is that number, loot 3.",
			Trigger: engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
				o := g.Object(self)
				return o.Chosen() > 0 && g.ThrownAfter(e, o.ChosenAt())
			}},
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
				o := c.G.Object(c.Source)
				guess := o.Chosen()
				if x := o.ObjectExtra; x != nil {
					x.Chosen = 0
				}
				if guess == c.EventAmount {
					c.Do(engine.Loot(3))
				}
			})},
		},
	},
}
