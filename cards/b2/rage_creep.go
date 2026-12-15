package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Rage Creep (Basic Monster Card)
//
//	Damage this deals to the active player is also dealt to the player to their left.
var rageCreep = engine.CardDef{
	Ref:       "rage_creep",
	Kind:      engine.MonsterCard,
	Copies:    1,
	ThreePlus: true,
	HP:        1,
	DC:        5,
	ATK:       1,
	Rewards:   []engine.Reward{{Kind: engine.RewardLoot, Amount: 2}},
	Abilities: cardkit.PassDamage(
		"Damage this deals to the active player is also dealt to the player to their left.",
		func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
			return e.Source == self && e.Player == g.Turn.Active
		},
		func(c *engine.Ctx) engine.PlayerID { return c.G.PlayerAfter(c.G.Turn.Active) },
	),
}
