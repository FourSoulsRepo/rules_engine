package r

import engine "github.com/FourSoulsRepo/rules_engine"

// IBS (Eternal Treasure Card)
//
//	{Paid Effect}Discard a loot card:
//	Choose one- Cancel your attack on a monster. Gain 3¢.
//	{Paid Effect}Discard 2 loot cards:
//	Cancel the ↷ or $ ability of an item or loot being played.
//	-Eternal- This can't be destroyed or put into discard.
var ibs = engine.CardDef{
	Ref:     "ibs",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Eternal: true,
	Outside: true,
	Abilities: []engine.Ability{
		{
			Kind:    engine.Activated,
			Text:    "$ Discard a loot card: Choose one- Cancel your attack on a monster. Gain 3¢.",
			Costs:   []engine.Cost{engine.DiscardChosen(0)},
			Targets: []engine.TargetSpec{engine.Choose(engine.TargetYourHandCard)},
			Modes: []engine.Mode{
				{Text: "Cancel your attack on a monster.", Attack: engine.NeedsYourAttackOnMonster, Targets: []engine.TargetSpec{engine.Choose(engine.TargetYourHandCard)}, Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
					if c.G.AttackFor(engine.NeedsYourAttackOnMonster, c.Controller) {
						c.Do(engine.CancelAttack())
					}
				})}},
				{Text: "Gain 3¢.", Targets: []engine.TargetSpec{engine.Choose(engine.TargetYourHandCard)}, Effects: []engine.Effect{engine.GainCents(3)}},
			},
		},
		{
			Kind: engine.Activated,
			Text: "$ Discard 2 loot cards: Cancel the ↷ or $ ability of an item or loot being played.",
			// The 2 cards are the first targets; Magic Marker may make them
			// 1 or 3, so the ability to cancel is the last (ADR 046).
			Costs:   []engine.Cost{engine.DiscardLoot(2)},
			Targets: []engine.TargetSpec{engine.Choose(engine.TargetStackAbility)},
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
				c.G.CancelStackItem(c.Targets[len(c.Targets)-1].StackID)
			})},
		},
	},
}
