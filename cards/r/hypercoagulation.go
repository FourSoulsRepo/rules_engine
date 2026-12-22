package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Hypercoagulation (Eternal Treasure Card)
//
//	At the start of your turn put a counter on this.
//	You have +1{HP} for each counter on this.
//	At the end of your turn, if this has 3+ counters, remove all of them and loot 3.
//	-Eternal- This can't be destroyed or put into discard.
var hypercoagulation = engine.CardDef{
	Ref:     "hypercoagulation",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Eternal: true,
	Outside: true,
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "At the start of your turn put a counter on this.",
			Trigger: engine.AtStartOfYourTurn(),
			Effects: []engine.Effect{engine.Unprinted(engine.AddCounters(1))}, // "a counter"
		},
		{
			Kind: engine.Triggered,
			Text: "At the end of your turn, if this has 3+ counters, remove all of them and loot 3.",
			Trigger: engine.Trigger{On: engine.EvEndOfTurn, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
				o := g.Object(self)
				return e.Player == o.Controller && o.AnyCounters() >= g.Num(self, engine.NumText, 3)
			}, Numbers: []engine.Number{{Kind: engine.NumText, Value: 3}}},
			Effects: []engine.Effect{listing(engine.EffectFunc(func(c *engine.Ctx) {
				if c.G.Object(c.Source).AnyCounters() >= c.Num(engine.NumText, 3) {
					c.G.RemoveAllCounters(c.Source)
					c.Do(engine.Loot(3))
				}
			}), engine.Loot(3))},
		},
	},
	Statics: []engine.Static{{
		Stat: engine.StatPlayerHP,
		Applies: func(g *engine.Game, self engine.ObjectID, p engine.PlayerID, _ engine.ObjectID) bool {
			return g.Object(self).Controller == p
		},
		Value: func(g *engine.Game, self engine.ObjectID) int {
			return g.NumberNow(self, hypercoagulationHP) * g.Object(self).AnyCounters()
		},
	}},
	Numbers: []engine.Number{hypercoagulationHP},
}

// hypercoagulationHP is the 1 of "+1 HP for each counter".
var hypercoagulationHP = engine.Number{Kind: engine.NumStat, Value: 1, Stat: engine.StatPlayerHP}
