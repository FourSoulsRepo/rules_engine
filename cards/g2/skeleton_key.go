package g2

import engine "github.com/FourSoulsRepo/rules_engine"

// Skeleton Key (Passive Treasure Card)
//
//	You may attack up to 99 times during your turn.
var skeletonKey = engine.CardDef{
	Ref:    "skeleton_key",
	Kind:   engine.TreasureCard,
	Copies: 1,
	// "up to 99 times": 98 more than the one attack of a turn. The 99
	// reads through markers, though no change reaches it (ADR 046 item 8).
	Statics: []engine.Static{{
		Stat: engine.StatAttacks,
		Applies: func(g *engine.Game, self engine.ObjectID, p engine.PlayerID, _ engine.ObjectID) bool {
			return g.Object(self).Controller == p
		},
		Value: func(g *engine.Game, self engine.ObjectID) int { return g.Num(self, engine.NumText, 99) - 1 },
	}},
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 99}},
}
