package fsp2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	gimpyATK   = engine.NewKey("card.gimpy.atk_n")
	gimpyLoot  = engine.NewKey("card.gimpy.loot_n")
	gimpyCents = engine.NewKey("card.gimpy.cents_n")
	// The lines before 32.11, with no {n}: match records still show them.
	_ = engine.NewKey("card.gimpy.atk")
	_ = engine.NewKey("card.gimpy.loot")
	_ = engine.NewKey("card.gimpy.cents")
)

// gimpyATKNumber is the 2 of "Gain +2 ATK" (ADR 046).
var gimpyATKNumber = engine.Number{Kind: engine.NumStat, Value: 2, Stat: engine.StatPlayerATK}

// Gimpy (Eternal Treasure Card)
//
//	Each time you take damage, choose one- Gain 2¢. Loot 1, then discard a loot card. Gain +2{ATK} till end of turn.
//	-Eternal- This can't be destroyed or put into discard.
var gimpy = engine.CardDef{
	Ref:     "gimpy",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Eternal: true,
	Outside: true,
	// The Ask's own blocks are hidden from CardNumbers; GainCents and Loot read theirs.
	Numbers: []engine.Number{{Kind: engine.NumCents, Value: 2}, {Kind: engine.NumLoot, Value: 1}, gimpyATKNumber},
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "Each time you take damage, choose one- Gain 2¢. Loot 1, then discard a loot card. Gain +2 ATK till end of turn.",
		Trigger: engine.WhenYouTakeDamage(),
		Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
			switch a[0] {
			case 0:
				c.Do(engine.GainCents(2))
			case 1:
				c.Do(engine.Loot(1), discardOne)
			case 2:
				c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: engine.StatPlayerATK, Player: c.Controller, Amount: c.G.NumberNow(c.Source, gimpyATKNumber)})
			}
		}, engine.Question{Text: cardkit.AskChooseOne, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			// The numbers as they read now (32.11).
			return []engine.Msg{
				gimpyCents.Msg(engine.N("n", c.Num(engine.NumCents, 2))),
				gimpyLoot.Msg(engine.N("n", c.Num(engine.NumLoot, 1))),
				gimpyATK.Msg(engine.N("n", c.G.NumberNow(c.Source, gimpyATKNumber))),
			}
		}})},
	}},
}
