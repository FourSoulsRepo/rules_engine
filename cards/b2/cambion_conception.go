package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Cambion Conception (Passive Treasure Card)
//
//	Each time you take damage, put counters on this equal to the amount of damage taken. Then, if this has 6+ counters, remove 6 counters from this and gain +1 treasure.
var cambionConception = engine.CardDef{
	Ref:    "cambion_conception",
	Kind:   engine.TreasureCard,
	Copies: 1,
	// The 6 of "6+" and of "remove 6" is one number (Q-83).
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 6}, {Kind: engine.NumText, Value: 1}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Each time you take damage, put counters on this equal to the amount of damage taken. Then, if this has 6+ counters, remove 6 counters from this and gain +1 treasure.",
			Trigger: engine.WhenYouTakeDamage(),
			// Counters of any kind count and go; with several kinds the
			// controller picks which 6 (R-MECH-12, 19.270).
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
				c.G.AddCountersTo(c.Source, c.EventAmount)
				if o := c.G.Object(c.Source); o.Zone.Kind == engine.ZoneInPlay && o.AnyCounters() >= c.Num(engine.NumText, 6) {
					c.Do(engine.RemoveCountersFromThis(6), engine.GainTreasure(1))
				}
			})},
		},
	},
}
