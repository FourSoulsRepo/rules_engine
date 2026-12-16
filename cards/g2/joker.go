package g2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Joker (Wildcard Card)
//
//	Look at a player's hand. You may steal a loot card from them.
//
// The player is its target, chosen as it is played (R-ABIL-05, S-DCR
// #50); the card is picked on resolution.
var joker = engine.CardDef{
	Ref:    "joker",
	Kind:   engine.LootCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind:    engine.LootAbility,
		Text:    "Look at a player's hand. You may steal a loot card from them.",
		Targets: []engine.TargetSpec{engine.Choose(engine.TargetOtherPlayer)},
		Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
			them := c.Targets[0].Player
			hand := c.G.Players[them].Hand
			c.G.LookAt(c.Controller, hand...)
			if a[0] >= 0 && a[0] < len(hand) {
				c.G.GiveHandCard(them, c.Controller, hand[a[0]])
			}
		}, engine.Question{Text: cardkit.AskStealWhichCard, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			var out []engine.Msg
			for _, id := range c.G.Players[c.Targets[0].Player].Hand {
				out = append(out, engine.CardOption(c.G.Object(id).Card))
			}
			return append(out, engine.AskNone.Msg())
		}})},
	}},
}
