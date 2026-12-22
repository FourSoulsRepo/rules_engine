package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	devilDealSearch  = engine.NewKey("card.devil_deal.search_n")
	devilDealLoot    = engine.NewKey("card.devil_deal.loot_n")
	devilDealDiscard = engine.NewKey("card.devil_deal.discard")
	// The lines before 32.11, with no numbers: match records still show them.
	_ = engine.NewKey("card.devil_deal.search")
	_ = engine.NewKey("card.devil_deal.loot")
)

// Devil Deal (Good Event Card)
//
//	Choose one- Put this into discard. Loot 2. Take 1 damage. Take 2 damage. Search the treasure deck for a guppy item, gain it, then shuffle the treasure deck.
var devilDeal = engine.CardDef{
	Ref:     "devil_deal",
	Kind:    engine.EventCard,
	Copies:  1,
	Numbers: []engine.Number{{Kind: engine.NumLoot, Value: 2}, {Kind: engine.NumDamage, Value: 1}, {Kind: engine.NumDamage, Value: 2}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Triggered,
			Text:    "Choose one- Put this into discard. Loot 2, take 1 damage. Take 2 damage, search the treasure deck for a guppy item, gain it, then shuffle the treasure deck.",
			Trigger: engine.WhenThisEntersPlay(),
			Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
				switch a[0] {
				case 1:
					c.Do(engine.Loot(2), engine.DealDamage(1, engine.You))
				case 2:
					// Errata: "Take 2 damage. When you do, search …": the
					// search waits till the damage is taken (S-DCR #164, Q-65).
					c.Do(engine.DealDamage(2, engine.You), engine.Linger(0))
				}
			}, engine.Question{Text: cardkit.AskChooseOne, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				// The numbers as they read now (32.11).
				return []engine.Msg{
					devilDealDiscard.Msg(),
					devilDealLoot.Msg(engine.N("loot", c.Num(engine.NumLoot, 2)), engine.N("damage", c.Num(engine.NumDamage, 1))),
					devilDealSearch.Msg(engine.N("n", c.Num(engine.NumDamage, 2))),
				}
			}})},
		},
	},
	Lingering: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "When you take that damage, search the treasure deck for a guppy item, gain it, then shuffle the treasure deck.",
		ShownOn: devilDealOn,
		Trigger: engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
			return e.Source == self && e.Player != engine.NoPlayer && e.Amount > 0 && !cardkit.Used(g, self)
		}},
		Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) { cardkit.MarkUsed(c.G, c.Source) }), searchGuppy},
	}},
}

// devilDealOn is the player who took the deal: its controller.
func devilDealOn(_ *engine.Game, l engine.Lingering) (engine.PlayerID, bool) {
	return l.Controller, false
}
