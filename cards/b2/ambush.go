package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Ambush! (Bad Event Card)
//
//	The active player must attack the monster deck 2 times this turn.
var ambush = engine.CardDef{
	Ref:     "ambush",
	Kind:    engine.EventCard,
	Copies:  1,
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 2}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "The active player must attack the monster deck 2 times this turn.",
			Trigger: engine.WhenThisEntersPlay(),
			// 2 in total: this turn's deck attacks count, the attack that
			// revealed it too; the rest are additional (S-DCR #114, Q-64).
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
				if n := c.Num(engine.NumText, 2) - c.G.Turn.DeckAttacksMade; n > 0 {
					c.G.ForceAttacks(n, true)
				}
			})},
		},
	},
}
