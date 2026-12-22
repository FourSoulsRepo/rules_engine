package g2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	theMissingPageForceAReroll = engine.NewKey("card.the_missing_page.force_a_reroll_of_n")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.the_missing_page.force_a_reroll_of_the")
)

// The Missing Page (Passive Treasure Card)
//
//	Each time a player would roll a ❺, you may force that player to reroll it.
var theMissingPage = engine.CardDef{
	Ref:    "the_missing_page",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "Each time a player would roll a 5, you may force that player to reroll it.",
		Trigger: engine.WhenARollWouldBe(5),
		Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
			if a[0] == 0 {
				c.G.Reroll(c.EventStack)
			}
		}, engine.Question{Text: theMissingPageForceAReroll, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
			return []engine.Arg{engine.N("n", c.Num(engine.NumRoll, 5))} // the roll as it reads now (32.11)
		}})},
	}},
}
