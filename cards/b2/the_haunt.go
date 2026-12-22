package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// theHauntDC is the +1 DC The Haunt gains.
var theHauntDC = engine.Number{Kind: engine.NumStat, Value: 1, Stat: engine.StatMonsterDC}

// The Haunt (Boss Card)
//
//	Every other time this takes damage each turn, it gains +1{DC} till end of turn.
var theHaunt = engine.CardDef{
	Ref:     "the_haunt",
	Kind:    engine.MonsterCard,
	Copies:  1,
	Soul:    1,
	HP:      3,
	DC:      4,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardTreasure, Amount: 1}},
	Abilities: []engine.Ability{
		{
			Kind: engine.Triggered,
			Text: "Every other time this takes damage each turn, it gains +1 DC till end of turn.",
			Trigger: engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
				return e.Object == self && g.Object(self).HitsThisTurn%2 == 0
			}},
			Effects: []engine.Effect{engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
				c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: engine.StatMonsterDC, Player: engine.NoPlayer, Object: c.Source, Amount: c.G.NumberNow(c.Source, theHauntDC)})
			}), theHauntDC)},
		},
	},
}
