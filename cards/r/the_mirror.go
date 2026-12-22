package r

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	theMirrorPayHpDown = engine.NewKey("card.the_mirror.pay_hp_down_to_n")
	// The line before 32.11, with no {n}: match records still show it.
	_ = engine.NewKey("card.the_mirror.pay_hp_down_to_1")
)

// The Mirror (Room Card)
//
//	At the start of the turn, the active player may pay {HP} until they have 1{HP}. If they do, each time a monster dies this turn, they gain +1 treasure.
var theMirror = engine.CardDef{
	Ref:    "the_mirror",
	Kind:   engine.RoomCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "At the start of the turn, the active player may pay HP until they have 1 HP. If they do, each time a monster dies this turn, they gain +1 treasure.",
		Trigger: atStartOfTheTurn(),
		// "until they have 1 HP": its 1 and the 1 of "+1 treasure" are one
		// number (Q-83); a marked 2 pays down to 2 HP (32.11).
		Effects: []engine.Effect{engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
			if a[0] != 0 {
				return
			}
			if n := c.G.PlayerHP(c.Controller) - c.Num(engine.NumText, 1); n > 0 {
				c.G.PayHP(c.Controller, n)
			}
			c.Do(engine.Linger(0)) // at 1 HP it costs nothing (S-YUG)
		}, engine.Question{Text: theMirrorPayHpDown, Options: cardkit.YesNo, Args: func(c *engine.Ctx, _ []int) []engine.Arg {
			return []engine.Arg{engine.N("n", c.Num(engine.NumText, 1))}
		}}), engine.Number{Kind: engine.NumText, Value: 1})},
	}},
	Lingering: []engine.Ability{{
		Kind:    engine.Triggered,
		Text:    "Each time a monster dies this turn, gain +1 treasure.",
		ShownOn: engine.ShownOnController,
		Trigger: engine.WhenAMonsterDies(),
		Effects: []engine.Effect{engine.GainTreasure(1)},
	}},
}
