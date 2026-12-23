package cardkit

import (
	"slices"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// MonstersInPlay lists the monsters in play: on top of the monster,
// final boss and minion slots (ADR 028, R-CHAL-03, R-CHAL-07).
func MonstersInPlay(g *engine.Game) []engine.ObjectID { return g.MonstersInPlay() }

// EachMonsterGains gives each monster +1 of a stat till end of turn.
func EachMonsterGains(stat engine.Stat) engine.Effect {
	num := engine.Number{Kind: engine.NumStat, Value: 1, Stat: stat}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		n := c.G.NumberNow(c.Source, num)
		for _, id := range MonstersInPlay(c.G) {
			c.G.AddBoost(engine.Boost{Source: c.Source, Stat: stat, Player: engine.NoPlayer, Object: id, Amount: n})
		}
	}), num)
}

// FreeSlots lists monster slots whose monster is not being attacked.
func FreeSlots(g *engine.Game) []int {
	var out []int
	for i, s := range g.Monsters {
		if top, ok := s.TopOf(); !ok || !g.Attack.On || top != g.Attack.Target {
			out = append(out, i)
		}
	}
	return out
}

// NotAttacked is a target filter: a monster that is not the one being attacked.
func NotAttacked(g *engine.Game, _ engine.ObjectID, c engine.Chosen) bool {
	return !g.Attack.On || g.Attack.Target != c.Object
}

// InShop is a target filter: an item in a shop slot.
func InShop(g *engine.Game, _ engine.ObjectID, c engine.Chosen) bool {
	return slices.Contains(g.ShopItems(), c.Object)
}

// DiscardTarget puts target 0, a monster or a shop item, into discard;
// its slot is refilled.
var DiscardTarget = engine.EffectFunc(func(c *engine.Ctx) {
	id := c.Targets[0].Object
	if slices.Contains(c.G.ShopItems(), id) {
		c.G.DiscardShopItem(id) // refills its slot
		return
	}
	c.G.DiscardMonster(id)
	c.G.RefillSlots()
})

// ThisGains gives this monster n of a stat till end of turn: "This
// gains +1 DC", "-1 ATK". The printed n reads through markers and keeps
// its sign (ADR 046).
func ThisGains(stat engine.Stat, n int) engine.Effect {
	num := engine.Number{Kind: engine.NumStat, Value: n, Stat: stat}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.AddBoost(engine.Boost{Source: c.Source, Stat: stat, Player: engine.NoPlayer, Object: c.Source, Amount: c.G.NumberNow(c.Source, num)})
	}), num)
}

// HealThis heals this monster by n, a printed number (ADR 046).
func HealThis(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.HealObject(c.Source, c.Num(engine.NumText, n))
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// MustAttackThis is "The active player must attack this once each turn
// if able" (R-ATK-22): an attack on this is owed unless this is the
// target already.
var MustAttackThis = engine.EffectFunc(func(c *engine.Ctx) {
	if c.G.Object(c.Source).Zone.Kind == engine.ZoneInPlay && (!c.G.Attack.Started || c.G.Attack.Target != c.Source) {
		c.G.OweAttack(c.Source)
	}
})

// BackOnTop puts the dead monster (c.EventObject) on top of the monster
// deck, if it is still outside the game: "put this on top of the
// monster deck" when it dies (Rag Man, Ragling).
var BackOnTop = engine.EffectFunc(func(c *engine.Ctx) {
	if c.G.Object(c.EventObject).Zone.Kind == engine.ZoneOutside {
		c.G.PutIntoDeck(engine.MonsterDeck, c.EventObject, 0)
	}
})
