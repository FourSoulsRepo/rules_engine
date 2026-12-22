package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Leaper (Basic Monster Card)
//
//	Combat damage this deals is doubled on attack rolls of 1.
var leaper = engine.CardDef{
	Ref:     "leaper",
	Kind:    engine.MonsterCard,
	Copies:  1,
	HP:      2,
	DC:      4,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardCents, Amount: 5}},
	Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 1}},
	CombatMod: func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if !hit && roll == g.Num(self, engine.NumRoll, 1) {
			return n * 2
		}
		return n
	},
}
