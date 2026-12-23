package cardkit

import (
	"slices"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// DiscardOne is "discard a loot card" for the controller: "a" prints
// no number. A printed "Discard 1 loot card" is DiscardLoot(1), whose 1
// Magic Marker may change.
var DiscardOne = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] >= 0 {
		c.G.DiscardFromHand(c.Controller, c.HandCard(a[0]))
	}
}, engine.HandQuestion(AskDiscardWhich))

// DiscardLoot is "discard n loot cards" for the controller, picked one
// at a time. n is printed: it reads through markers (PickQuestions).
func DiscardLoot(n int) engine.Effect {
	return engine.Numbered(discardLoot(n, func(c *engine.Ctx) int { return c.Num(engine.NumText, n) }), engine.Number{Kind: engine.NumText, Value: n})
}

// DiscardX is "discard x loot cards" where x is no printed number, e.g.
// "where x is the number of souls you control": no marker changes it.
func DiscardX(x int) engine.Effect {
	return discardLoot(x, func(*engine.Ctx) int { return x })
}

// discardLoot is the Ask of DiscardLoot and DiscardX: count(c) cards.
func discardLoot(n int, count func(c *engine.Ctx) int) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		left := c.G.Players[c.Controller].Hand
		for _, id := range Picked(left, a) {
			c.G.DiscardFromHand(c.Controller, id)
		}
	}, PickQuestions(n, count, engine.Question{Text: AskDiscardWhich}, HandLeft)...)
}

// DiscardHandThenLoot is "discard your hand, then loot n"; Loot reads
// n through markers.
func DiscardHandThenLoot(n int) engine.Effect {
	return Listing(engine.EffectFunc(func(c *engine.Ctx) {
		for _, id := range slices.Clone(c.G.Players[c.Controller].Hand) {
			c.G.DiscardFromHand(c.Controller, id)
		}
		c.Do(engine.Loot(n))
	}), engine.Loot(n))
}

// forcedDiscardQuestions is the controller picks a player, who then picks
// n cards from their hand, one at a time. n reads through markers
// (PickQuestions). ForcedDiscardOf lists the number.
func forcedDiscardQuestions(n int) []engine.Question {
	return append([]engine.Question{PickAPlayer(AskWhoDiscards)}, PickQuestions(n, func(c *engine.Ctx) int { return c.Num(engine.NumText, n) }, engine.Question{
		Text:   AskDiscardWhich,
		Player: func(c *engine.Ctx, a []int) engine.PlayerID { return LivingPlayers(c.G, engine.NoPlayer)[a[0]] },
	}, forcedLeft)...)
}

// forcedLeft is the chosen player's hand without the cards picked so far.
func forcedLeft(c *engine.Ctx, a []int) []engine.ObjectID {
	if a[0] < 0 {
		return nil
	}
	return leftAfter(c.G.Players[LivingPlayers(c.G, engine.NoPlayer)[a[0]]].Hand, a[1:])
}

// forcedDiscard discards the cards picked by forcedDiscardQuestions.
func forcedDiscard(n int) func(c *engine.Ctx, a []int) {
	return func(c *engine.Ctx, a []int) {
		if a[0] < 0 {
			return
		}
		p := LivingPlayers(c.G, engine.NoPlayer)[a[0]]
		for _, id := range Picked(c.G.Players[p].Hand, a[1:min(c.Num(engine.NumText, n)+1, len(a))]) {
			c.G.DiscardFromHand(p, id)
		}
	}
}

// ForcedDiscardOf is "force a player to discard n loot cards":
// forcedDiscard and forcedDiscardQuestions in one Ask that lists n.
func ForcedDiscardOf(n int) engine.Effect {
	return engine.Numbered(engine.Ask(forcedDiscard(n), forcedDiscardQuestions(n)...), engine.Number{Kind: engine.NumText, Value: n})
}
