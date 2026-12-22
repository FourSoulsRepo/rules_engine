package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Cursed Lil Haunt (Cursed Monster Card)
//
//	If a player would roll a dice, they instead roll 2 dice. The player to their left chooses one of the rolls as the result.
var cursedLilHaunt = engine.CardDef{
	Ref:       "cursed_lil_haunt",
	Kind:      engine.MonsterCard,
	Copies:    1,
	HP:        3,
	DC:        3,
	ATK:       1,
	Rewards:   []engine.Reward{{Kind: engine.RewardLoot, Amount: 1}},
	ThreePlus: true,
	// The amount is the printed "2 dice", read through markers (ADR 046).
	Statics: []engine.Static{engine.MonstersHave(engine.StatTwoDiceLeftChooses, 2)},
	Numbers: []engine.Number{{Kind: engine.NumStat, Value: 2, Stat: engine.StatTwoDiceLeftChooses}},
}
