package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Cursed Keeper Head (Cursed Monster Card)
//
//	{Curse Effect}Each time a player rolls a ➀, they lose 2¢.
var cursedKeeperHead = engine.CardDef{
	Ref:     "cursed_keeper_head",
	Kind:    engine.MonsterCard,
	Copies:  1,
	HP:      2,
	DC:      4,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardCents, Roll: true}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Each time a player rolls a 1, they lose 2¢.",
			Takes:   engine.TakesEventPlayer,
			Trigger: playerRollOf(1),
			Effects: []engine.Effect{engine.Numbered(forRoller(engine.LoseCents(2)), engine.Number{Kind: engine.NumText, Value: 2})},
		},
	},
}
