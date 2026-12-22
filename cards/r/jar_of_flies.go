package r

import engine "github.com/FourSoulsRepo/rules_engine"

// The card's own lines; their words are in en.json (ADR 021).
var (
	jarOfFliesRemoveHowMany = engine.NewKey("card.jar_of_flies.remove_how_many_counters_in")
)

// Jar Of Flies (Active Treasure Card)
//
//	Each time a monster dies, put a counter on this.
//	{Tap Effect}Remove 1 or more counters from this:
//	Loot 1. If 3+ counters were removed, deal 1 damage to a monster instead.
var jarOfFlies = engine.CardDef{
	Ref:    "jar_of_flies",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Tap:    true,
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Each time a monster dies, put a counter on this.",
			Trigger: engine.WhenAMonsterDies(),
			Effects: []engine.Effect{engine.Unprinted(engine.AddCounters(1))}, // "a counter"
		},
		{
			Kind:  engine.Activated,
			Text:  "↷ Remove 1 or more counters from this: Loot 1. If 3+ counters were removed, deal 1 damage to a monster instead.",
			Costs: []engine.Cost{engine.Tap(), engine.RemoveCounters(1)},
			// One counter is the cost; how many more come off is asked
			// first. Counters of any kind; with several kinds the player
			// picks which (R-MECH-12, 19.270).
			Effects: []engine.Effect{listing(engine.Ask(func(c *engine.Ctx, a []int) {
				more := max(a[0], 0)
				c.Do(engine.RemoveCountersFromThis(more))
				// The cost removed the printed 1 (RemoveCounters reads it).
				if c.Num(engine.NumText, 1)+more >= c.Num(engine.NumText, 3) {
					c.Do(damageAMonster(1))
					return
				}
				c.Do(engine.Loot(1))
			}, engine.Question{Text: jarOfFliesRemoveHowMany, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				n := c.G.Object(c.Source).AnyCounters()
				if n == 0 {
					return nil
				}
				out := make([]engine.Msg, n+1)
				for i := range out {
					out[i] = engine.NumberOption(i + c.Num(engine.NumText, 1))
				}
				return out
			}}), engine.Loot(1), damageAMonster(1))},
		},
	},
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 3}}, // "3+ counters"
}
