package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Carrion Queen (Boss Card)
//
//	This takes no combat damage on attack rolls of 4 or 5.
var carrionQueen = engine.CardDef{
	Ref:     "carrion_queen",
	Kind:    engine.MonsterCard,
	Copies:  1,
	Soul:    1,
	HP:      3,
	DC:      4,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardTreasure, Amount: 1}},
	Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 4}, {Kind: engine.NumRoll, Value: 5}},
	CombatMod: func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if hit && (roll == g.Num(self, engine.NumRoll, 4) || roll == g.Num(self, engine.NumRoll, 5)) {
			return 0 // no combat damage on attack rolls of 4 or 5
		}
		return n
	},
}
