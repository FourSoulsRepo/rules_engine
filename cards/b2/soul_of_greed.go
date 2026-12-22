package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Soul Of Greed (Bonus Soul Card)
//
//	The first player to have 25¢ or more gains this soul.
var soulOfGreed = engine.CardDef{
	Ref:    "soul_of_greed",
	Kind:   engine.BonusSoulCard,
	Copies: 1,
	Soul:   1,
	// A 25 has no change (MarkDeltas: 1 to 6), so the code reads it plain.
	Numbers:   []engine.Number{{Kind: engine.NumText, Value: 25}},
	BonusSoul: func(g *engine.Game, p engine.PlayerID) bool { return g.Players[p].Cents >= 25 },
}
