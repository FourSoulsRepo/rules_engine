package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Fire Mind (Passive Treasure Card)
//
//	Combat damage you deal is doubled on attack rolls of 6.
//	Combat damage you take is doubled on attack rolls of 1.
var fireMind = engine.CardDef{
	Ref:    "fire_mind",
	Kind:   engine.TreasureCard,
	Copies: 1,
	CombatMod: func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if (hit && roll == g.Num(self, engine.NumRoll, 6)) || (!hit && roll == g.Num(self, engine.NumRoll, 1)) {
			return 2 * n
		}
		return n
	},
	Numbers: rollNumbers(6, 1),
}
