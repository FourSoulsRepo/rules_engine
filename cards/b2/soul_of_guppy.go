package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Soul Of Guppy (Bonus Soul Card)
//
//	The first player to control 2 or more guppy items gains this soul.
var soulOfGuppy = engine.CardDef{
	Ref:    "soul_of_guppy",
	Kind:   engine.BonusSoulCard,
	Copies: 1,
	Soul:   1,
	// Magic Marker's choices hold no bonus soul (markable), so no marker
	// reaches this 2 and BonusSoul, with no object, reads it plain.
	Numbers:   []engine.Number{{Kind: engine.NumText, Value: 2}},
	BonusSoul: func(g *engine.Game, p engine.PlayerID) bool { return guppyItems(g, p) >= 2 },
}
