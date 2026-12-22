package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Horf (Basic Monster Card)
//
//	Combat damage this deals is increased by 1 on attack rolls of 2.
var horf = engine.CardDef{
	Ref:     "horf",
	Kind:    engine.MonsterCard,
	Copies:  1,
	HP:      1,
	DC:      4,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardCents, Amount: 3}},
	Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 2}, {Kind: engine.NumText, Value: 1}},
	CombatMod: func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if !hit && roll == g.Num(self, engine.NumRoll, 2) {
			return n + g.Num(self, engine.NumText, 1)
		}
		return n
	},
}
