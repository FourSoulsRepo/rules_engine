package r

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	pillsRPutNext = engine.NewKey("card.pills_r.put_next")
)

// Pills! (Pill/Rune Card)
//
//	Roll-
//	1-2: Loot 3. Then put 3 cards from your hand on top of the loot deck in any order.
//	3-4: Loot 3. Then put 1 card from your hand on top of the loot deck.
//	5-6: Loot 3.
var pillsR = engine.CardDef{
	Ref:    "pills_r",
	Kind:   engine.LootCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind: engine.LootAbility,
		Text: "Roll- 1-2: Loot 3. Then put 3 cards from your hand on top of the loot deck in any order. 3-4: Loot 3. Then put 1 card from your hand on top of the loot deck. 5-6: Loot 3.",
		Effects: []engine.Effect{engine.Roll(engine.RollTable{}.
			Results(1, 2, engine.Loot(3), handToLootTop(3)).
			Results(3, 4, engine.Loot(3), handToLootTop(1)).
			Results(5, 6, engine.Loot(3)))},
	}},
}

// handToLootTop: the controller puts n cards from their hand on top of
// the loot deck, one at a time; the last one picked ends on top. n is
// printed: it reads through markers (cardkit.PickQuestions).
func handToLootTop(n int) engine.Effect {
	text := cardkit.AskPutWhichCardOnTop
	if n > 1 {
		text = pillsRPutNext
	}
	count := func(c *engine.Ctx) int { return c.Num(engine.NumText, n) }
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		for _, id := range cardkit.Picked(c.G.Players[c.Controller].Hand, a) {
			c.G.HandToDeckTop(c.Controller, id)
		}
	}, cardkit.PickQuestions(n, count, engine.Question{Text: text}, cardkit.HandLeft)...), engine.Number{Kind: engine.NumText, Value: n})
}
