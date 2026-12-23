package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Brimstone (Passive Treasure Card)
//
//	{ATK}
//	Each time you deal combat damage to a monster, deal 1 damage to another player.
var brimstone = engine.CardDef{
	Ref:       "brimstone",
	Kind:      engine.TreasureCard,
	Copies:    1,
	ThreePlus: true,
	Statics:   []engine.Static{engine.YouHave(engine.StatPlayerATK, 1)},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Each time you deal combat damage to a monster, deal 1 damage to another player.",
			Trigger: cardkit.WhenYouDealCombatDamageToAMonster(0),
			Effects: []engine.Effect{damageAPlayer(1, true)},
		},
	},
}
