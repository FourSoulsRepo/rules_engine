package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Dople (Basic Monster Card)
//
//	Damage dealt to this is also dealt to the player to the active player's right.
var dople = engine.CardDef{
	Ref:       "dople",
	Kind:      engine.MonsterCard,
	Copies:    1,
	ThreePlus: true,
	HP:        2,
	DC:        4,
	ATK:       2,
	Rewards:   []engine.Reward{{Kind: engine.RewardCents, Amount: 7}},
	Abilities: cardkit.PassDamage(
		"Damage dealt to this is also dealt to the player to the active player's right.",
		func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool { return e.Object == self },
		func(c *engine.Ctx) engine.PlayerID { return c.G.PlayerBefore(c.G.Turn.Active) },
	),
}
