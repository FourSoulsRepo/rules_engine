package r

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	redGhostWhichPlayerTakes = engine.NewKey("card.red_ghost.which_player_takes_n_damage")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.red_ghost.which_player_takes_1_damage")
)

// Red Ghost (Basic Monster Card)
//
//	Each time this takes damage, the active player chooses another player. That player takes 1 damage.
var redGhost = engine.CardDef{
	Ref:       "red_ghost",
	Kind:      engine.MonsterCard,
	Copies:    1,
	HP:        3,
	DC:        4,
	ATK:       1,
	Rewards:   []engine.Reward{{Kind: engine.RewardLoot, Amount: 3}},
	ThreePlus: true,
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "Each time this takes damage, the active player chooses another player. That player takes 1 damage.",
		Trigger: cardkit.WhenThisTakesDamage(false),
		Effects: []engine.Effect{engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
			if ps := othersOfActive(c.G); a[0] >= 0 && a[0] < len(ps) {
				c.G.DealDamageTo(engine.Target{Player: ps[a[0]], IsPlayer: true}, c.Num(engine.NumDamage, 1), engine.NoPlayer, c.Source)
			}
		}, engine.Question{Text: redGhostWhichPlayerTakes, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
			return []engine.Arg{engine.N("n", c.Num(engine.NumDamage, 1))} // the damage as it reads now (32.11)
		}, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			return playerLabels(c.G, othersOfActive(c.G))
		}}), engine.Number{Kind: engine.NumDamage, Value: 1})},
	}},
}
