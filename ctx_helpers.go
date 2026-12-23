package rulesengine

import "slices"

// As is c acting as player p: "they gain 1¢", "that player loots 1"
// (EV-62). The copy does not share Targets, Noted or Order with c, so
// effects that change them leave c as it was.
func (c *Ctx) As(p PlayerID) *Ctx {
	them := *c
	them.Controller = p
	them.Targets = slices.Clone(c.Targets)
	them.Noted = slices.Clone(c.Noted)
	them.Order = slices.Clone(c.Order)
	return &them
}

// AddBoost adds a till-end-of-turn change (EV-63): the one way card code
// adds a Boost.
func (g *Game) AddBoost(b Boost) {
	g.Boosts = append(g.Boosts, b)
}
