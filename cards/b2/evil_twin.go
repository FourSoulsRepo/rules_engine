package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Evil Twin (Basic Monster Card)
//
//	Damage dealt to this is also dealt to the player to the active player's left.
var evilTwin = engine.CardDef{
	Ref:       "evil_twin",
	Kind:      engine.MonsterCard,
	Copies:    1,
	ThreePlus: true,
	HP:        3,
	DC:        5,
	ATK:       2,
	Rewards:   []engine.Reward{{Kind: engine.RewardTreasure, Amount: 1}},
	Abilities: cardkit.PassDamage(
		"Damage dealt to this is also dealt to the player to the active player's left.",
		func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool { return e.Object == self },
		func(c *engine.Ctx) engine.PlayerID { return c.G.PlayerAfter(c.G.Turn.Active) },
	),
}
