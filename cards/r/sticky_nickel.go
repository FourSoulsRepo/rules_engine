package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Sticky Nickel (Nickel Card)
//
//	Roll-
//	1-3: Give this to the player to your left.
//	4-6: Gain 5¢.
var stickyNickel = engine.CardDef{
	Ref:    "sticky_nickel",
	Kind:   engine.LootCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind: engine.LootAbility,
		Text: "Roll- 1-3: Give this to the player to your left. 4-6: Gain 5¢.",
		Effects: []engine.Effect{engine.Roll(engine.RollTable{}.
			Results(1, 3, engine.EffectFunc(func(c *engine.Ctx) {
				// The card went to the loot discard when it resolved; it goes
				// from there to the left player's hand (S-YUG). "This" is
				// this card, never another Sticky Nickel there (19.256).
				if id, d, ok := c.G.ThisInDiscard(c.Source); ok && d == engine.LootDeck {
					c.G.DiscardToHand(d, id, c.G.PlayerAfter(c.Controller))
				}
			})).
			Results(4, 6, engine.GainCents(5)))},
	}},
}
