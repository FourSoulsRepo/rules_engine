package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Pageant Boy (One-Use Treasure Card)
//
//	{Paid Effect}Destroy this: Roll-
//	Gain x¢, where x is 4 times the result.
var pageantBoy = engine.CardDef{
	Ref:    "pageant_boy",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind:    engine.Activated,
		Text:    "$ Destroy this: Roll- Gain x¢, where x is 4 times the result.",
		Costs:   []engine.Cost{engine.DestroySelf()},
		Effects: []engine.Effect{engine.Roll(pageantTable())},
	}},
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 4}}, // "4 times the result"
}

// pageantTable prints no result: each is "the result"
// (engine.EqualToRoll). The 4 is printed: the card lists it. The card
// has no ¢ number, so GainCents of the sum reads no marker.
func pageantTable() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect {
		return []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
			c.Do(engine.GainCents(c.Num(engine.NumText, 4) * r))
		})}
	})
}
