package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	momsBoxLootNThen = engine.NewKey("card.moms_box.loot_n_then_discard_a")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.moms_box.loot_1_then_discard_a")
)

// Mom’s Box (Passive Treasure Card)
//
//	Each time a player rolls a ❹, you may loot 1, then discard a loot card.
var momsBox = engine.CardDef{
	Ref:    "moms_box",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Each time a player rolls a 4, you may loot 1, then discard a loot card.",
			Trigger: engine.OnRollOf(4),
			Effects: []engine.Effect{engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
				if a[0] == 0 {
					c.Do(engine.Loot(1), discardOne)
				}
			}, engine.Question{Text: momsBoxLootNThen, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
				return []engine.Arg{engine.N("n", c.Num(engine.NumLoot, 1))} // the loot as it reads now (32.11)
			}}), engine.Number{Kind: engine.NumLoot, Value: 1})},
		},
	},
}
