package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// Decoy (Active Treasure Card)
//
//	{Tap Effect}Swap this with a non-eternal item another player controls.
var decoy = engine.CardDef{
	Ref:    "decoy",
	Kind:   engine.TreasureCard,
	Copies: 1,
	Tap:    true,
	Abilities: []engine.Ability{
		{
			Kind:  engine.Activated,
			Text:  "↷: Swap this with a non-eternal item another player controls.",
			Costs: []engine.Cost{engine.Tap()},
			// "This" is swapped too: it must be an item you control, so
			// ? Card, a loot card nobody controls, can't copy it (S-DCR #14,
			// R-ABIL-40, 19.259).
			Needs: []engine.Need{engine.ActsOn(func(g *engine.Game, p engine.PlayerID, self engine.ObjectID) bool {
				o := g.Object(self)
				return o.Zone.Kind == engine.ZoneInPlay && o.Role == engine.RoleItem && o.Controller == p
			})},
			Targets: []engine.TargetSpec{engine.ChooseWhere(engine.TargetItem, othersNonEternal)},
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
				them := c.Targets[0].Player
				c.G.GainControl(c.Controller, c.Targets[0].Object)
				c.G.GainControl(them, c.Source)
			})},
		},
	},
}

// othersNonEternal keeps non-eternal items of other players.
func othersNonEternal(g *engine.Game, self engine.ObjectID, c engine.Chosen) bool {
	return c.Player != engine.NoPlayer && c.Player != g.Object(self).Controller && !g.Eternal(c.Object)
}
