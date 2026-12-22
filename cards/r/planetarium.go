package r

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	planetariumGainNTreasure = engine.NewKey("card.planetarium.gain_n_treasure")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.planetarium.gain_1_treasure")
)

// Planetarium (Room Card)
//
//	At the start of the turn, the active player may gain +1 treasure.
var planetarium = engine.CardDef{
	Ref:    "planetarium",
	Kind:   engine.RoomCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "At the start of the turn, the active player may gain +1 treasure.",
		Trigger: atStartOfTheTurn(),
		Effects: []engine.Effect{listing(engine.Ask(func(c *engine.Ctx, a []int) {
			if a[0] == 0 {
				c.Do(engine.GainTreasure(1))
			}
		}, engine.Question{Text: planetariumGainNTreasure, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
			return []engine.Arg{engine.N("n", c.Num(engine.NumText, 1))} // the treasure as it reads now (32.11)
		}}), engine.GainTreasure(1))},
	}},
}
