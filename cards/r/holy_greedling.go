package r

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	holyGreedlingGainN = engine.NewKey("card.holy_greedling.gain_n")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.holy_greedling.gain_3")
)

// Holy Greedling (Holy/Charmed Monster Card)
//
//	Each time a monster dies, the active player may gain 3¢.
var holyGreedling = engine.CardDef{
	Ref:     "holy_greedling",
	Kind:    engine.MonsterCard,
	Copies:  1,
	HP:      2,
	DC:      3,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardCents, Roll: true}},
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "Each time a monster dies, the active player may gain 3¢.",
		Trigger: engine.WhenAMonsterDies(),
		Effects: []engine.Effect{listing(engine.Ask(func(c *engine.Ctx, a []int) {
			if a[0] == 0 {
				c.Do(engine.GainCents(3))
			}
		}, engine.Question{Text: holyGreedlingGainN, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
			return []engine.Arg{engine.N("n", c.Num(engine.NumCents, 3))} // the ¢ as they read now (32.11)
		}}), engine.GainCents(3))},
	}},
}
