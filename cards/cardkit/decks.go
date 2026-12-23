package cardkit

import (
	engine "github.com/FourSoulsRepo/rules_engine"
)

// LookMayBottom is "look at the top card of the deck. You may put it on
// the bottom".
func LookMayBottom(d engine.DeckKind) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		top := c.G.DeckTop(d, 1)
		if len(top) == 0 {
			return
		}
		c.G.LookAt(c.Controller, top...)
		c.G.KeepOrBottom(c.Controller, d, top[0], a[0] == 1)
	}, engine.Question{
		Text:    AskPutBottom,
		Subject: func(c *engine.Ctx, _ []int) engine.ObjectID { return c.G.DeckTop(d, 1)[0] },
		Peek:    true,
		Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			top := c.G.DeckTop(d, 1)
			if len(top) == 0 {
				return nil
			}
			return KeepOrBottom(c.G.Object(top[0]).Card)
		},
	})
}

// OneOnTop is "Look at the top 5 cards of the deck. Put 1 on top and the
// rest on the bottom". The rest go in random order (Q-22). The 5 and the
// 1 read through markers (ADR 046): a "Put 2" asks again among the cards
// left, and the first card picked ends on top.
func OneOnTop(d engine.DeckKind) engine.Effect {
	top5 := func(c *engine.Ctx) []engine.ObjectID { return c.G.DeckTop(d, c.Num(engine.NumText, 5)) }
	left := func(c *engine.Ctx, a []int) []engine.ObjectID { return leftAfter(top5(c), a) }
	qs := PickQuestions(1, func(c *engine.Ctx) int { return c.Num(engine.NumText, 1) }, engine.Question{Text: AskOneOnTop, Looks: left}, left)
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		top := top5(c)
		c.G.LookAt(c.Controller, top...)
		picked := Picked(top, a)
		if len(picked) == 0 {
			return
		}
		c.G.ToBottomRandom(d, leftAfter(top, a[:len(picked)]))
		if len(picked) > 1 {
			c.G.SetDeckTop(d, picked)
		}
	}, qs...), engine.Number{Kind: engine.NumText, Value: 5}, engine.Number{Kind: engine.NumText, Value: 1})
}

// PutBackInOrder is "look at the top n cards of the deck. Put them back in
// any order." One order question puts them back, top first (19.16).
func PutBackInOrder(d engine.DeckKind, n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, _ []int) {
		c.G.SetDeckTop(d, c.Order)
	}, engine.Question{
		Text:  AskPutBack,
		Order: func(c *engine.Ctx, _ []int) []engine.ObjectID { return c.G.DeckTop(d, c.Num(engine.NumText, n)) },
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// SearchGuppy is "Search the treasure deck for a Guppy item, gain it, then
// shuffle the treasure deck".
var SearchGuppy = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := guppiesInDeck(c.G); a[0] >= 0 && a[0] < len(ids) {
		c.G.TakeFromDeck(engine.TreasureDeck, ids[a[0]], c.Controller)
	}
	c.G.ShuffleDeck(engine.TreasureDeck)
}, engine.Question{Text: AskGainGuppy, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return c.G.Labels(guppiesInDeck(c.G))
}})

func guppiesInDeck(g *engine.Game) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range g.Decks[engine.TreasureDeck] {
		if g.Def(id).Guppy {
			out = append(out, id)
		}
	}
	return out
}

// LookMayDiscard is "Look at the top card of a deck. You may put it into
// discard or put it back on top".
var LookMayDiscard = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] < 0 {
		return
	}
	d := c.Deck(a[0])
	c.G.LookAt(c.Controller, c.G.DeckTop(d, 1)...)
	if a[1] == 1 {
		c.G.MillTop(d)
	}
}, engine.DeckQuestion(AskLookTop), engine.Question{
	Text: AskPutIntoDiscard,
	Subject: func(c *engine.Ctx, a []int) engine.ObjectID {
		return c.G.DeckTop(c.Deck(a[0]), 1)[0]
	},
	Options: func(c *engine.Ctx, a []int) []engine.Msg {
		if a[0] < 0 || len(c.G.DeckTop(c.Deck(a[0]), 1)) == 0 {
			return nil
		}
		card := engine.CardArg("card", c.G.Object(c.G.DeckTop(c.Deck(a[0]), 1)[0]).Card)
		return []engine.Msg{AskKeepOnTop.Msg(card), AskPutInDiscard.Msg(card)}
	},
})
