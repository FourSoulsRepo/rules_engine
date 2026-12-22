package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	momsRazorDealNDamage = engine.NewKey("card.moms_razor.deal_n_damage_to_them")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.moms_razor.deal_1_damage_to_them")
)

// Mom’s Razor (Passive Treasure Card)
//
//	Each time a player rolls a ❻, you may deal 1 damage to them.
var momsRazor = engine.CardDef{
	Ref:     "moms_razor",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Numbers: []engine.Number{{Kind: engine.NumDamage, Value: 1}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Each time a player rolls a 6, you may deal 1 damage to them.",
			Trigger: engine.OnRollOf(6),
			Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
				if a[0] == 0 && c.EventPlayer != engine.NoPlayer {
					c.G.DealDamageTo(engine.Target{Player: c.EventPlayer, IsPlayer: true}, c.Num(engine.NumDamage, 1), c.Controller, c.Source)
				}
			}, engine.Question{Text: momsRazorDealNDamage, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
				return []engine.Arg{engine.N("n", c.Num(engine.NumDamage, 1))} // the damage as it reads now (32.11)
			}})},
		},
	},
}
