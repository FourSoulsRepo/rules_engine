package r

import engine "github.com/FourSoulsRepo/rules_engine"

// The card's own lines; their words are in en.json (ADR 021).
var (
	keepersBargainGainNThey = engine.NewKey("card.keepers_bargain.gain_n_they_gain_n")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.keepers_bargain.gain_1_they_gain_1")
)

// Keeper’s Bargain (Eternal Treasure Card)
//
//	{Tap Effect}Each other player may choose to gain 1¢. Gain 1¢ + 1¢ for each player who did.
//	Shop items you purchase cost 3¢ less.
//	-Eternal- This can't be destroyed or put into discard.
var keepersBargain = engine.CardDef{
	Ref:     "keepers_bargain",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Eternal: true,
	Outside: true,
	Tap:     true,
	Statics: []engine.Static{engine.YouHave(engine.StatShopPrice, -3)},
	Abilities: []engine.Ability{{
		Kind:  engine.Activated,
		Text:  "↷: Each other player may choose to gain 1¢. Gain 1¢ + 1¢ for each player who did.",
		Costs: []engine.Cost{engine.Tap()},
		Effects: []engine.Effect{listing(eachOtherMay(keepersBargainGainNThey, engine.Number{Kind: engine.NumCents, Value: 1}, func(c *engine.Ctx, yes []engine.PlayerID) {
			for _, p := range yes {
				them := *c
				them.Controller = p
				them.Do(engine.GainCents(1))
			}
			// "1¢ + 1¢ for each": one printed 1 (Q-83). The sum reads no
			// marker of its own: its only ¢ number is that 1, and the sum
			// is 1 only while the 1 reads 1.
			m := c.Num(engine.NumCents, 1)
			c.Do(engine.GainCents(m + m*len(yes)))
		}), engine.GainCents(1))},
	}},
}
