package cardkit

import (
	engine "github.com/FourSoulsRepo/rules_engine"
)

// Used reports whether the object's "once each turn" ability was used
// this turn.
func Used(g *engine.Game, id engine.ObjectID) bool {
	for _, b := range g.Boosts {
		if b.Stat == engine.StatUsed && b.Object == id {
			return true
		}
	}
	return false
}

// MarkUsed marks the object's "once each turn" ability as used; the mark
// ends with the turn.
func MarkUsed(g *engine.Game, id engine.ObjectID) {
	g.AddBoost(engine.Boost{Stat: engine.StatUsed, Player: engine.NoPlayer, Object: id, Amount: 1})
}

// UsedOn reports whether the object's ability was used this turn for n,
// e.g. a roll's stack ID ("once per roll") or a chosen number.
func UsedOn(g *engine.Game, id engine.ObjectID, n int) bool {
	for _, b := range g.Boosts {
		if b.Stat == engine.StatUsed && b.Object == id && b.Amount == n {
			return true
		}
	}
	return false
}

// MarkUsedOn marks the object's ability as used this turn for n.
func MarkUsedOn(g *engine.Game, id engine.ObjectID, n int) {
	g.AddBoost(engine.Boost{Stat: engine.StatUsed, Player: engine.NoPlayer, Object: id, Amount: n})
}

// MarkChosenNumber marks n as the number the object's ability chose
// this turn "before a dice is rolled" (Red Candle): a used mark that
// counts only dice thrown after it (ThrowMark, R-DICE-02, 19.291).
func MarkChosenNumber(g *engine.Game, id engine.ObjectID, n int) {
	g.AddBoost(engine.Boost{Stat: engine.StatUsed, Player: engine.NoPlayer, Object: id, Amount: n, Since: g.ThrowMark()})
}

// ChosenNumberRolled reports whether the roll of e (EvRollResolved) is a
// number the object chose (MarkChosenNumber), thrown after the choice.
func ChosenNumberRolled(g *engine.Game, id engine.ObjectID, e engine.Event) bool {
	for _, b := range g.Boosts {
		if b.Stat == engine.StatUsed && b.Object == id && b.Amount == e.Amount && g.ThrownAfter(e, b.Since) {
			return true
		}
	}
	return false
}
