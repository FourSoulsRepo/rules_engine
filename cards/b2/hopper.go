package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Hopper (Basic Monster Card)
//
//	This takes no combat damage on attack rolls of 6.
var hopper = engine.CardDef{
	Ref:     "hopper",
	Kind:    engine.MonsterCard,
	Copies:  1,
	HP:      2,
	DC:      3,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardCents, Amount: 3}},
	Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 6}},
	CombatMod: func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if hit && roll == g.Num(self, engine.NumRoll, 6) {
			return 0
		}
		return n
	},
}
