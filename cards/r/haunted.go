package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Haunted! (Room Card)
//
//	Each time a player gains a soul, they skip their next turn.
var haunted = engine.CardDef{
	Ref:    "haunted",
	Kind:   engine.RoomCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind: engine.Triggered,
		Text: "Each time a player gains a soul, they skip their next turn.",
		// An item that became a soul was not gained as a soul (Q-60).
		Trigger: engine.Trigger{On: engine.EvGainedSoul, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
			return anyPlayer(g, self, e) && e.Text != engine.TextBecameSoul
		}},
		Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) { c.G.SkipNextTurn(c.EventPlayer, c.Source) })},
	}},
}
