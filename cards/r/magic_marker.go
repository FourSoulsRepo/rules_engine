package r

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	magicMarkerChangeANumber = engine.NewKey("card.magic_marker.change_a_number_of_which")
	magicMarkerChangeItBy    = engine.NewKey("card.magic_marker.change_it_by")
)

// Magic Marker (Wildcard Card)
//
//	Change a number in the effect text of a card in play or loot being played by 1 till end of turn. The number can't go below 1 or above 6.
var magicMarker = engine.CardDef{
	Ref:    "magic_marker",
	Kind:   engine.LootCard,
	Copies: 1,
	Abilities: []engine.Ability{{
		Kind: engine.LootAbility,
		Text: "Change a number in the effect text of a card in play or loot being played by 1 till end of turn. The number can't go below 1 or above 6.",
		Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
			ids := markable(c)
			if a[0] < 0 || a[0] >= len(ids) {
				return
			}
			ns := c.G.MarkableNumbers(ids[a[0]])
			if a[1] < 0 || a[1] >= len(ns) {
				return
			}
			ds := c.G.MarkDeltas(ids[a[0]], ns[a[1]])
			if a[2] < 0 || a[2] >= len(ds) {
				return
			}
			c.G.MarkNumber(ids[a[0]], ns[a[1]], ds[a[2]])
		}, engine.Question{Text: magicMarkerChangeANumber, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			return labelsOf(c.G, markable(c))
		}}, engine.Question{Text: cardkit.AskWhichNumber, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			ids := markable(c)
			if a[0] < 0 || a[0] >= len(ids) {
				return nil
			}
			var out []engine.Msg
			for _, n := range c.G.MarkableNumbers(ids[a[0]]) {
				out = append(out, n.Label())
			}
			return out
		}}, engine.Question{Text: magicMarkerChangeItBy, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			ids := markable(c)
			if a[0] < 0 || a[0] >= len(ids) || a[1] < 0 {
				return nil
			}
			ns := c.G.MarkableNumbers(ids[a[0]])
			if a[1] >= len(ns) {
				return nil
			}
			var out []engine.Msg
			for _, d := range c.G.MarkDeltas(ids[a[0]], ns[a[1]]) {
				if d > 0 {
					out = append(out, cardkit.AskPlusOne.Msg())
				} else {
					out = append(out, cardkit.AskMinusOne.Msg())
				}
			}
			return out
		}})},
	}},
}

// markable lists the cards in play and loot cards being played that have
// numbers Magic Marker can change (R-ABIL-39, MarkableNumbers).
func markable(c *engine.Ctx) []engine.ObjectID {
	var all []engine.ObjectID
	for _, pl := range c.G.Players {
		all = append(all, pl.Character)
		all = append(all, pl.InPlay...)
	}
	for _, rows := range append(c.G.MonsterRows(), c.G.Rooms) {
		for _, s := range rows {
			if top, ok := s.TopOf(); ok {
				all = append(all, top)
			}
		}
	}
	for _, it := range c.G.Stack {
		if it.Kind == engine.StackLoot && it.Source != c.Source {
			all = append(all, it.Source)
		}
	}
	var out []engine.ObjectID
	for _, id := range all {
		if len(c.G.MarkableNumbers(id)) > 0 {
			out = append(out, id)
		}
	}
	return out
}
