package cardkit

import (
	"slices"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// DamageEqualToRoll deals damage equal to the roll to target 0. It
// prints no number (engine.EqualToRoll).
func DamageEqualToRoll() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect { return []engine.Effect{engine.DealDamage(r, 0)} })
}

// DamageAMonster is "Deal n damage to a monster", picked on resolution.
func DamageAMonster(n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if a[0] >= 0 {
			c.G.DealDamageTo(engine.Target{Object: MonstersInPlay(c.G)[a[0]]}, c.Num(engine.NumDamage, n), c.Controller, c.Source)
		}
	}, engine.Question{Text: AskDamageMonster, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		return c.G.Labels(MonstersInPlay(c.G))
	}}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// DamageAPlayer is "Deal n damage to a player" (another player if others),
// picked on resolution.
func DamageAPlayer(n int, others bool) engine.Effect {
	skip := func(c *engine.Ctx) engine.PlayerID {
		if others {
			return c.Controller
		}
		return engine.NoPlayer
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if a[0] >= 0 {
			p := LivingPlayers(c.G, skip(c))[a[0]]
			c.G.DealDamageTo(engine.Target{Player: p, IsPlayer: true}, c.Num(engine.NumDamage, n), c.Controller, c.Source)
		}
	}, engine.Question{Text: AskDamagePlayer, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		return PlayerLabels(c.G, LivingPlayers(c.G, skip(c)))
	}}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// KillAPlayer is "the active player kills a player".
var KillAPlayer = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] >= 0 {
		p := LivingPlayers(c.G, engine.NoPlayer)[a[0]]
		c.Do(engine.EffectFunc(func(c *engine.Ctx) {
			c.Targets = []engine.Chosen{{Kind: engine.TargetPlayer, Player: p}}
			c.Do(engine.Kill(0))
		}))
	}
}, PickAPlayer(AskKillPlayer))

// DamageAnything is "deal n damage to a monster or player", picked on
// resolution.
func DamageAnything(n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if a[0] >= 0 {
			c.G.DealDamageTo(damageTargets(c.G)[a[0]], c.Num(engine.NumDamage, n), c.Controller, c.Source)
		}
	}, damageTargetQuestion), engine.Number{Kind: engine.NumDamage, Value: n})
}

// DamageDivided is "deal n damage divided as they choose to any number
// of monsters or players": a target for each point, then one instance
// per target, in the order first picked (S-DCR #79, Q-69). n reads
// through markers: a question for each point it may come to (up to 6);
// one past the count has no options and is never asked.
func DamageDivided(n int) engine.Effect {
	questions := make([]engine.Question, max(n, 6))
	for i := range questions {
		questions[i] = engine.Question{Text: AskDamageTo, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			if i >= c.Num(engine.NumDamage, n) {
				return nil
			}
			return damageTargetQuestion.Options(c, a)
		}}
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		targets := damageTargets(c.G)
		var order []engine.Target
		amount := map[engine.Target]int{}
		for _, i := range a {
			if i < 0 || i >= len(targets) {
				continue
			}
			t := targets[i]
			if amount[t] == 0 {
				order = append(order, t)
			}
			amount[t]++
		}
		for _, t := range order {
			c.G.DealDamageTo(t, amount[t], c.Controller, c.Source)
		}
	}, questions...), engine.Number{Kind: engine.NumDamage, Value: n})
}

// damageTargets are the monsters in play and the living players.
func damageTargets(g *engine.Game) []engine.Target {
	var out []engine.Target
	for _, id := range MonstersInPlay(g) {
		out = append(out, engine.Target{Object: id})
	}
	for _, p := range LivingPlayers(g, engine.NoPlayer) {
		out = append(out, engine.Target{Player: p, IsPlayer: true})
	}
	return out
}

var damageTargetQuestion = engine.Question{Text: AskDamageTo, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, t := range damageTargets(c.G) {
		if t.IsPlayer {
			out = append(out, PlayerLabel(c.G, t.Player))
		} else {
			out = append(out, engine.CardOption(c.G.Object(t.Object).Card))
		}
	}
	return out
}}

// DamageAnotherThanEvent is "deal n damage to another monster or
// player": any monster in play but the event's (c.EventObject), or any
// living player. The question names n as it reads now (32.13).
func DamageAnotherThanEvent(n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if ts := targetsButEvent(c); a[0] >= 0 && a[0] < len(ts) {
			c.G.DealDamageTo(ts[a[0]], c.Num(engine.NumDamage, n), c.Controller, c.Source)
		}
	}, engine.Question{
		Text: AskDealNDamageTo,
		Args: func(c *engine.Ctx, _ []int) []engine.Arg {
			return []engine.Arg{engine.N("n", c.Num(engine.NumDamage, n))}
		},
		Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			var out []engine.Msg
			for _, t := range targetsButEvent(c) {
				if t.IsPlayer {
					out = append(out, PlayerLabel(c.G, t.Player))
				} else {
					out = append(out, engine.CardOption(c.G.Object(t.Object).Card))
				}
			}
			return out
		},
	}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// targetsButEvent are the monsters in play but the event's, then the
// living players but the event's: "another" than the one damaged, a
// monster (c.EventObject) or a player (c.EventPlayer, when the event is
// about no object: The Wiz on an attacked player, 19.308).
func targetsButEvent(c *engine.Ctx) []engine.Target {
	var out []engine.Target
	for _, id := range MonstersInPlay(c.G) {
		if id != c.EventObject {
			out = append(out, engine.Target{Object: id})
		}
	}
	skip := engine.NoPlayer
	if c.EventObject == 0 {
		skip = c.EventPlayer
	}
	for _, p := range LivingPlayers(c.G, skip) {
		out = append(out, engine.Target{Player: p, IsPlayer: true})
	}
	return out
}

// KillAMonster is "Kill a monster", picked on resolution.
var KillAMonster = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := MonstersInPlay(c.G); a[0] >= 0 && a[0] < len(ids) {
		c.G.KillObject(ids[a[0]])
	}
}, engine.Question{Text: AskKillMonster, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return c.G.Labels(MonstersInPlay(c.G))
}})

// PassDamage is "damage dealt to this (or this deals) is also dealt to a
// player": the same damage, combat if it was combat, from the same
// dealer (S-DCR #145, Q-68). match picks the damage; to names the player.
// It is two triggers, one for combat damage and one for the rest; only
// one fires for a hit.
func PassDamage(text string, match func(g *engine.Game, self engine.ObjectID, e engine.Event) bool, to func(c *engine.Ctx) engine.PlayerID) []engine.Ability {
	ability := func(combat bool) engine.Ability {
		return engine.Ability{
			Kind: engine.Triggered,
			Text: text,
			Trigger: engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
				return match(g, self, e) && (e.Text == "combat") == combat
			}},
			Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
				t, by := engine.Target{Player: to(c), IsPlayer: true}, engine.PlayerID(c.EventBy-1)
				if combat {
					c.G.DealCombatDamageTo(t, c.EventAmount, by, c.Source)
				} else {
					c.G.DealDamageTo(t, c.EventAmount, by, c.Source)
				}
			})},
		}
	}
	return []engine.Ability{ability(true), ability(false)}
}

// DamageActive is "this deals n damage to the active player": a monster's
// effect; no player deals it.
func DamageActive(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.DealDamageTo(engine.Target{Player: c.G.Turn.Active, IsPlayer: true}, c.Num(engine.NumDamage, n), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// DamageNeighbour is "this deals 1 damage to the player to the active
// player's left" (the next in turn order, R-TURN-01), or right if not
// left.
func DamageNeighbour(left bool) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		p := c.G.PlayerBefore(c.G.Turn.Active)
		if left {
			p = c.G.PlayerAfter(c.G.Turn.Active)
		}
		c.G.DealDamageTo(engine.Target{Player: p, IsPlayer: true}, c.Num(engine.NumDamage, 1), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: 1})
}

// NoCombatDamageTakenOn is the CombatMod "You take no combat damage on
// attack rolls of …" (or "This takes …"): a miss on one of rolls deals
// nothing. The rolls read through markers; the card lists
// RollNumbers(rolls…).
func NoCombatDamageTakenOn(rolls ...int) func(*engine.Game, engine.ObjectID, int, bool, int) int {
	return func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if !hit && slices.ContainsFunc(rolls, func(r int) bool { return roll == g.Num(self, engine.NumRoll, r) }) {
			return 0
		}
		return n
	}
}

// RollNumbers lists printed roll results as numbers: "attack rolls of 1
// or 6".
func RollNumbers(rolls ...int) []engine.Number {
	out := make([]engine.Number, len(rolls))
	for i, r := range rolls {
		out[i] = engine.Number{Kind: engine.NumRoll, Value: r}
	}
	return out
}
