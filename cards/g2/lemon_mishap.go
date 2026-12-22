package g2

import engine "github.com/FourSoulsRepo/rules_engine"

// Lemon Mishap (Active Treasure Card)
//
//	{Tap Effect}Till end of turn, each time a player rolls an attack roll of 1 or 2, deal 1 damage to each monster.
var lemonMishap = engine.CardDef{
	Ref:    "lemon_mishap",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Tap:    true,
	Abilities: []engine.Ability{{
		Kind:    engine.Activated,
		Text:    "↷: Till end of turn, each time a player rolls an attack roll of 1 or 2, deal 1 damage to each monster.",
		Costs:   []engine.Cost{engine.Tap()},
		Effects: []engine.Effect{engine.Linger(0)},
	}},
	Lingering: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "Each time a player rolls an attack roll of 1 or 2, deal 1 damage to each monster.",
		ShownOn: engine.ShownForEveryone,
		Trigger: engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
			return e.Text == "attack" && (e.Amount == g.Num(self, engine.NumRoll, 1) || e.Amount == g.Num(self, engine.NumRoll, 2))
		}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 1}, {Kind: engine.NumRoll, Value: 2}}},
		Effects: []engine.Effect{engine.EachMonsterTakesDamage(1)},
	}},
}
