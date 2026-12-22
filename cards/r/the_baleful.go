package r

import engine "github.com/FourSoulsRepo/rules_engine"

// The Baleful (Character Card)
//
//	{Tap Effect}Play an additional loot card this turn.
//	When you control 1 or 2 souls, you have +1{ATK}. If you control 3+ souls, you have +2{ATK} instead.
var theBaleful = engine.CardDef{
	Ref:          "the_baleful",
	Kind:         engine.CharacterCard,
	Copies:       1,
	HP:           1,
	ATK:          1,
	StartingItem: "soulbond",
	ThreePlus:    true,
	Tap:          true,
	Abilities:    []engine.Ability{extraLoot},
	Statics: []engine.Static{{
		Stat: engine.StatPlayerATK,
		Applies: func(g *engine.Game, self engine.ObjectID, p engine.PlayerID, _ engine.ObjectID) bool {
			return g.Object(self).Controller == p
		},
		// "When you control 1 or 2 souls, you have +1 ATK. If you control
		// 3+ souls, you have +2 ATK instead." Each number reads through
		// markers.
		Value: func(g *engine.Game, self engine.ObjectID) int {
			switch souls := g.SoulValue(g.Object(self).Controller); {
			case souls >= g.Num(self, engine.NumText, 3):
				return g.NumberNow(self, balefulATK2)
			case souls == g.Num(self, engine.NumText, 1) || souls == g.Num(self, engine.NumText, 2):
				return g.NumberNow(self, balefulATK1)
			}
			return 0
		},
	}},
	Numbers: []engine.Number{
		{Kind: engine.NumText, Value: 1},
		{Kind: engine.NumText, Value: 2},
		balefulATK1,
		{Kind: engine.NumText, Value: 3},
		balefulATK2,
	},
}

// balefulATK1 and balefulATK2 are the +1 ATK and the +2 ATK.
var (
	balefulATK1 = engine.Number{Kind: engine.NumStat, Value: 1, Stat: engine.StatPlayerATK}
	balefulATK2 = engine.Number{Kind: engine.NumStat, Value: 2, Stat: engine.StatPlayerATK}
)
