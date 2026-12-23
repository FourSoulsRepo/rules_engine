package cardkit

import (
	engine "github.com/FourSoulsRepo/rules_engine"
)

// LivingPlayers lists living players, other than skip if skip >= 0.
func LivingPlayers(g *engine.Game, skip engine.PlayerID) []engine.PlayerID {
	var out []engine.PlayerID
	for _, pl := range g.Players {
		if !pl.Dead && pl.ID != skip {
			out = append(out, pl.ID)
		}
	}
	return out
}

// PlayerLabel names a player as the prompts do.
func PlayerLabel(_ *engine.Game, p engine.PlayerID) engine.Msg {
	return engine.PlayerOption(p)
}

// PlayerLabels names players as the prompts do.
func PlayerLabels(g *engine.Game, ps []engine.PlayerID) []engine.Msg {
	out := make([]engine.Msg, len(ps))
	for i, p := range ps {
		out[i] = PlayerLabel(g, p)
	}
	return out
}

// OtherPlayers lists the other players, alive or not ("another player").
func OtherPlayers(c *engine.Ctx) []engine.PlayerID {
	var out []engine.PlayerID
	for _, pl := range c.G.Players {
		if pl.ID != c.Controller {
			out = append(out, pl.ID)
		}
	}
	return out
}

// ForRoller runs effects as if the event's player controlled them: "they
// gain 1¢" on a monster card. It lists the printed numbers of the
// effects (Listing); they read through the markers of this card.
func ForRoller(effects ...engine.Effect) engine.Effect {
	return Listing(engine.EffectFunc(func(c *engine.Ctx) {
		if c.EventPlayer == engine.NoPlayer {
			return
		}
		c.As(c.EventPlayer).Do(effects...)
	}), effects...)
}

// RollerDiscards is "they discard a loot card".
var RollerDiscards = ForRoller(DiscardOne)

// KillYou is "you die" for the controller, unless they are dead already.
var KillYou = engine.EffectFunc(func(c *engine.Ctx) {
	if !c.G.Players[c.Controller].Dead {
		them := *c
		them.Targets = []engine.Chosen{{Kind: engine.TargetPlayer, Player: c.Controller}}
		them.Do(engine.Kill(0))
	}
})
