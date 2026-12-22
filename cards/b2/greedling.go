package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// The card's own lines; their words are in en.json (ADR 021).
var (
	greedlingWhoLosesN = engine.NewKey("card.greedling.who_loses_n")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.greedling.who_loses_7")
)

// Greedling (Basic Monster Card)
//
//	When this dies, the active player chooses a player. They lose 7¢.
var greedling = engine.CardDef{
	Ref:     "greedling",
	Kind:    engine.MonsterCard,
	Copies:  1,
	HP:      2,
	DC:      5,
	ATK:     1,
	Rewards: []engine.Reward{{Kind: engine.RewardCents, Amount: 7}},
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 7}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "When this dies, the active player chooses a player. They lose 7¢.",
			Takes:   engine.TakesOthers,
			Trigger: engine.WhenThisDies(),
			Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
				if a[0] >= 0 {
					p := livingPlayers(c.G, engine.NoPlayer)[a[0]]
					c.G.LoseCentsNow(p, c.Num(engine.NumText, 7))
				}
			}, greedlingQuestion())},
		},
	},
}

// greedlingQuestion names the ¢ as they read now (32.11).
func greedlingQuestion() engine.Question {
	q := pickAPlayer(greedlingWhoLosesN)
	q.Args = func(c *engine.Ctx, _ []int) []engine.Arg {
		return []engine.Arg{engine.N("n", c.Num(engine.NumText, 7))}
	}
	return q
}
