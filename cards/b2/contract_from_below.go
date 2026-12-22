package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Contract From Below (Paid Treasure Card)
//
//	{Paid Effect}Destroy 2 items you control:
//	steal a non-eternal item from a player.
var contractFromBelow = engine.CardDef{
	Ref:    "contract_from_below",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Abilities: []engine.Ability{
		{
			Kind: engine.Activated,
			Text: "Destroy 2 items you control: Steal a non-eternal item from a player.",
			// The 2 items are the first targets; Magic Marker may make them
			// 1 or 3, so the item to steal is the last (ADR 046).
			Costs:   []engine.Cost{engine.DestroyItems(2)},
			Targets: []engine.TargetSpec{engine.ChooseWhere(engine.TargetItem, othersNonEternal)},
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) { c.G.GainControl(c.Controller, c.Targets[len(c.Targets)-1].Object) })},
		},
	},
}
