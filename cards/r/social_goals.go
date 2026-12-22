package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Social Goals! (Room Card)
//
//	Note each goal as players complete them.
//	This room can't be put into discard till 4 goals are completed.
//	1. Play 5 loot cards.
//	2. Kill 3 monsters.
//	3. Give at least 6¢ to another player at one time.
//	4. Purchase 3 items.
//	5. Roll a 6 three times.
//	When 4 goals are completed, each player gains +2 treasure.
var socialGoals = engine.CardDef{
	Ref:    "social_goals",
	Kind:   engine.RoomCard,
	Copies: 1,
	NoDiscard: func(g *engine.Game, self engine.ObjectID) bool {
		return g.Object(self).CountersOf(goalsDone) < g.Num(self, engine.NumText, 4)
	},
	Abilities: []engine.Ability{
		goal("1. Play 5 loot cards.", 5, true, engine.Trigger{On: engine.EvLootPlayed, Match: anyPlayer}),
		goal("2. Kill 3 monsters.", 3, true, engine.Trigger{On: engine.EvDied, Match: func(g *engine.Game, _ engine.ObjectID, e engine.Event) bool {
			return e.Player == engine.NoPlayer && g.Object(e.Object).Killer() != engine.NoPlayer
		}}),
		goal("3. Give at least 6¢ to another player at one time.", 1, false, engine.Trigger{On: engine.EvGaveCents, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
			return e.Amount >= g.Num(self, engine.NumText, 6)
		}, Numbers: []engine.Number{{Kind: engine.NumText, Value: 6}}}),
		goal("4. Purchase 3 items.", 3, true, engine.Trigger{On: engine.EvPurchased, Match: anyPlayer}),
		goal("5. Roll a 6 three times.", 3, false, engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
			return e.Amount == g.Num(self, engine.NumRoll, 6) && anyPlayer(g, self, e)
		}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: 6}}}),
	},
	// "till 4 goals are completed", "When 4 goals are completed" (Q-83:
	// one number). The list's "1." to "5." are no numbers (r.txt).
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 4}},
}

// goalsDone names the counter of completed goals; each goal counts its
// progress in its own named counter. All players add to one tally while
// the room is in play (Q-20). They are marks, no counters (19.270).
var goalsDone = engine.Mark("goals")

// goal counts one Social Goals goal; when the 4th goal is completed,
// each player gains +2 treasure. Each goal's count is a mark, no
// counter of the card (19.270). A printed n ("5 loot cards") reads
// through markers; one in words ("three times") does not.
func goal(text string, n int, printed bool, on engine.Trigger) engine.Ability {
	engine.Mark(text)
	need := func(*engine.Ctx) int { return n }
	ns := numbersOf(engine.GainTreasure(2))
	if printed {
		need = func(c *engine.Ctx) int { return c.Num(engine.NumText, n) }
		ns = append(ns, engine.Number{Kind: engine.NumText, Value: n})
	}
	return engine.Ability{
		Kind:    engine.Triggered,
		Text:    text,
		Trigger: on,
		Effects: []engine.Effect{engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
			o := c.G.Object(c.Source)
			if o.CountersOf(text) >= need(c) {
				return // done
			}
			c.G.AddNamedCounters(c.Source, text, 1)
			if o.CountersOf(text) < need(c) {
				return
			}
			c.G.AddNamedCounters(c.Source, goalsDone, 1)
			if o.CountersOf(goalsDone) == c.Num(engine.NumText, 4) {
				c.Do(engine.EachPlayer(engine.GainTreasure(2)))
			}
		}), ns...)},
	}
}
