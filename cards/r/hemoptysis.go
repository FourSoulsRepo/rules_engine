package r

import engine "github.com/FourSoulsRepo/rules_engine"

// hemoptysisATK is the 1 of "Its {ATK} becomes 1".
var hemoptysisATK = engine.Number{Kind: engine.NumStat, Value: 1, Stat: engine.StatMonsterATK}

// Hemoptysis (Eternal Treasure Card)
//
//	{Tap Effect}Put a counter on this.
//	{Paid Effect}Remove a counter from this:
//	Choose a monster. Its {ATK} becomes 1.
//	{Paid Effect}Remove 2 counters from this:
//	Deal 1 damage to up to 2 monsters or players.
//	-Eternal- This can't be destroyed or put into discard.
var hemoptysis = engine.CardDef{
	Ref:     "hemoptysis",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Eternal: true,
	Outside: true,
	Tap:     true,
	Abilities: []engine.Ability{
		{
			Kind:    engine.Activated,
			Text:    "↷: Put a counter on this.",
			Costs:   []engine.Cost{engine.Tap()},
			Effects: []engine.Effect{engine.Unprinted(engine.AddCounters(1))},
		},
		{
			Kind:    engine.Activated,
			Text:    "$ Remove a counter from this: Choose a monster. Its ATK becomes 1.",
			Costs:   []engine.Cost{engine.RemoveACounter()}, // "a counter": no printed 1
			Targets: []engine.TargetSpec{engine.Choose(engine.TargetMonster)},
			Effects: []engine.Effect{engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
				// ATKSet is the ATK plus 1; "becomes 1" reads through markers.
				c.G.Object(c.Targets[0].Object).Extra().ATKSet = c.G.NumberNow(c.Source, hemoptysisATK) + 1
			}), hemoptysisATK)},
		},
		{
			Kind:    engine.Activated,
			Text:    "$ Remove 2 counters from this: Deal 1 damage to up to 2 monsters or players.",
			Costs:   []engine.Cost{engine.RemoveCounters(2)},
			Effects: []engine.Effect{damageUpTo(2, 1)},
		},
	},
}
