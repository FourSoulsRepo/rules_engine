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
		// The treasure as it reads now (32.11); May lists the 1.
		Effects: []engine.Effect{cardkit.MayArgs(planetariumGainNTreasure, cardkit.NumArg(engine.NumText, 1), engine.GainTreasure(1))},
	}},
}
