package g2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	askPutWhichEvent = engine.NewKey("ask.put_which_event_in_a")
)

// Pieces many cards share; they live in cardkit for every set.
var (
	extraLoot           = cardkit.ExtraLoot
	rechargeAtEndOfTurn = cardkit.RechargeAtEndOfTurn
	livingPlayers       = cardkit.LivingPlayers
	rechargeAnItem      = cardkit.RechargeAnItem
	discardOne          = cardkit.DiscardOne
	killAMonster        = cardkit.KillAMonster
	monstersInPlay      = cardkit.MonstersInPlay
	may                 = cardkit.May
	whenThisDealsDamage = cardkit.WhenThisDealsDamage
	whenThisTakesDamage = cardkit.WhenThisTakesDamage
	attackRollOnThis    = cardkit.AttackRollOnThis
	putBackInOrder      = cardkit.PutBackInOrder
	notAttacked         = cardkit.NotAttacked
	inShop              = cardkit.InShop
	discardTarget       = cardkit.DiscardTarget
)

// centsEqualToRoll: "that player gains ¢ equal to the result" for
// target 0. The card prints no number (ADR 046 item 11).
func centsEqualToRoll() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect {
		return []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
			them := *c
			them.Controller = c.Targets[0].Player
			them.Do(engine.GainCents(r))
		})}
	})
}

// forTarget runs effects as if target 0, a player, controlled them:
// "they gain …".
func forTarget(effects ...engine.Effect) engine.Effect {
	return engine.EffectFunc(func(c *engine.Ctx) {
		them := *c
		them.Controller = c.Targets[0].Player
		them.Do(effects...)
	})
}

// rechargeYourItems: "Recharge each item you control".
var rechargeYourItems = engine.EffectFunc(func(c *engine.Ctx) {
	for _, id := range c.G.Players[c.Controller].InPlay {
		if c.G.Object(id).Role == engine.RoleItem {
			c.G.Recharge(id)
		}
	}
})

// attackedDC: "Monsters you attack have +n DC till end of turn". The
// n reads through markers, its sign kept (ADR 046).
func attackedDC(n int) engine.Effect {
	dc := engine.Number{Kind: engine.NumStat, Value: n, Stat: engine.StatAttackedDC}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: engine.StatAttackedDC, Player: c.Controller, Amount: c.G.NumberNow(c.Source, dc)})
	}), dc)
}

// combatDamageOnRollOf triggers when the controller takes combat damage
// from a monster on an attack roll of n; c.EventSource is the monster.
// The n is a printed roll (ADR 046 item 11).
func combatDamageOnRollOf(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Text == "combat" && e.Player == g.Object(self).Controller && g.Attack.LastRoll == g.Num(self, engine.NumRoll, n)
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// upToItemsRecharged: "you may recharge up to n items you control", one
// at a time. The n reads through markers: an Ask for each item it may
// come to (up to 6); one past the count has no options and is never
// asked. The first lists the number.
func upToItemsRecharged(n int) []engine.Effect {
	out := make([]engine.Effect, max(n, 6))
	for i := range out {
		out[i] = rechargeYourItem(func(c *engine.Ctx) bool { return i < c.Num(engine.NumText, n) })
	}
	out[0] = engine.Numbered(out[0], engine.Number{Kind: engine.NumText, Value: n})
	return out
}

// rechargeYourItem: "you may recharge an item you control", one at a
// time, while ok says one more may be.
func rechargeYourItem(ok func(c *engine.Ctx) bool) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if ids := cardkit.RechargeableItems(c.G, c.Controller); a[0] >= 0 && a[0] < len(ids) {
			c.G.Recharge(ids[a[0]])
		}
	}, engine.Question{Text: cardkit.AskRechargeWhichItem, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		if !ok(c) {
			return nil
		}
		var out []engine.Msg
		for _, id := range cardkit.RechargeableItems(c.G, c.Controller) {
			out = append(out, engine.CardOption(c.G.Object(id).Card))
		}
		if len(out) == 0 {
			return nil
		}
		return append(out, engine.AskNone.Msg())
	}})
}

// freeSlots lists monster slots whose monster is not being attacked.
func freeSlots(g *engine.Game) []int {
	var out []int
	for i, s := range g.Monsters {
		if top, ok := s.TopOf(); !ok || !g.Attack.On || top != g.Attack.Target {
			out = append(out, i)
		}
	}
	return out
}

// coverASlot: "put the top card of the monster deck in a monster slot not
// being attacked"; optional adds a "none" option.
func coverASlot(optional bool) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if slots := freeSlots(c.G); a[0] >= 0 && a[0] < len(slots) {
			c.G.CoverMonsterSlot(slots[a[0]])
		}
	}, engine.Question{Text: cardkit.AskWhichMonsterSlot, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		var out []engine.Msg
		for _, i := range freeSlots(c.G) {
			out = append(out, engine.SlotOption(i+1, ""))
		}
		if optional {
			out = append(out, engine.AskNone.Msg())
		}
		return out
	}})
}

// lookAtADeck is "Look at the top card of a deck".
var lookAtADeck = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] >= 0 {
		c.G.LookAt(c.Controller, c.G.DeckTop(c.Deck(a[0]), 1)...)
	}
}, engine.DeckQuestion(cardkit.AskLookTop))

// targetsYours: a stack ability or loot that targets an item or a dice
// roll the chooser controls.
func targetsYours(g *engine.Game, self engine.ObjectID, c engine.Chosen) bool {
	it, ok := g.StackItemByID(c.StackID)
	if !ok {
		return false
	}
	me := g.Object(self).Controller
	for _, t := range it.Targets {
		if roll, ok := g.StackItemByID(t.StackID); ok && t.StackID != 0 && roll.Kind == engine.StackRoll && roll.Controller == me {
			return true
		}
		if t.StackID == 0 && t.Object != 0 && g.Object(t.Object).Role == engine.RoleItem && g.Object(t.Object).Controller == me {
			return true
		}
	}
	return false
}

// noCombatDamageTakenOn is "You take no combat damage on attack rolls
// of n". The n is a printed roll: its card lists it in Numbers.
func noCombatDamageTakenOn(n int) func(*engine.Game, engine.ObjectID, int, bool, int) int {
	return func(g *engine.Game, self engine.ObjectID, roll int, hit bool, dmg int) int {
		if !hit && roll == g.Num(self, engine.NumRoll, n) {
			return 0
		}
		return dmg
	}
}

// combatDamageToAMonster triggers when the controller deals combat damage
// to a monster, on an attack roll of roll (0: any roll). A roll is a
// printed number (ADR 046 item 11).
func combatDamageToAMonster(roll int) engine.Trigger {
	var nums []engine.Number
	if roll != 0 {
		nums = []engine.Number{{Kind: engine.NumRoll, Value: roll}}
	}
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Text == "combat" && e.Player == engine.NoPlayer && e.Object != 0 &&
			g.Turn.Active == g.Object(self).Controller && (roll == 0 || g.Attack.LastRoll == g.Num(self, engine.NumRoll, roll))
	}, Numbers: nums}
}

// damageOtherMonsters: "deal 1 damage to each other monster" than the one
// that was damaged.
var damageOtherMonsters = engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
	for _, id := range monstersInPlay(c.G) {
		if id != c.EventObject {
			c.G.DealDamageTo(engine.Target{Object: id}, c.Num(engine.NumDamage, 1), c.Controller, c.Source)
		}
	}
}), engine.Number{Kind: engine.NumDamage, Value: 1})

// namedMom: Mom!, Mom's Heart! or It Lives!
func namedMom(g *engine.Game, _ engine.ObjectID, c engine.Chosen) bool {
	switch g.Object(c.Object).Card {
	case "mom", "moms_heart", "it_lives":
		return true
	}
	return false
}

// ouijaTop is the "top 4 cards" Ouija Board reveals, as markers change
// the 4 (ADR 046).
func ouijaTop(c *engine.Ctx) []engine.ObjectID {
	return c.G.DeckTop(engine.MonsterDeck, c.Num(engine.NumText, 4))
}

// ouija: "Reveal the top 4 cards of the monster deck. You may put an event
// card revealed this way in a monster slot not being attacked. Put the
// rest on the bottom of the deck in a random order".
var ouija = engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
	top := ouijaTop(c)
	for _, pl := range c.G.Players {
		c.G.LookAt(pl.ID, top...) // revealed to everyone
	}
	events := ouijaEvents(c.G, top)
	placed := engine.ObjectID(-1)
	if slots := freeSlots(c.G); a[0] >= 0 && a[0] < len(events) && a[1] >= 0 && a[1] < len(slots) {
		placed = events[a[0]]
		c.G.PlaceFromDeck(placed, slots[a[1]])
	}
	var rest []engine.ObjectID
	for _, id := range top {
		if id != placed {
			rest = append(rest, id)
		}
	}
	c.G.ToBottomRandom(engine.MonsterDeck, rest)
}, engine.Question{Text: askPutWhichEvent, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, id := range ouijaEvents(c.G, ouijaTop(c)) {
		out = append(out, engine.CardOption(c.G.Object(id).Card))
	}
	if len(out) == 0 {
		return nil
	}
	return append(out, engine.AskNone.Msg())
}}, engine.Question{Text: cardkit.AskWhichMonsterSlot, Options: func(c *engine.Ctx, a []int) []engine.Msg {
	if a[0] < 0 || a[0] >= len(ouijaEvents(c.G, ouijaTop(c))) {
		return nil
	}
	var out []engine.Msg
	for _, i := range freeSlots(c.G) {
		out = append(out, engine.SlotOption(i+1, ""))
	}
	return out
}}), engine.Number{Kind: engine.NumText, Value: 4})

func ouijaEvents(g *engine.Game, ids []engine.ObjectID) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range ids {
		if g.Kind(id) == engine.EventCard {
			out = append(out, id)
		}
	}
	return out
}

// healThis heals this monster by n, a printed number (ADR 046).
func healThis(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.HealObject(c.Source, c.Num(engine.NumText, n))
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// thisGains gives this monster +n of a stat till end of turn. The n
// reads through markers as a number of that stat (ADR 046).
func thisGains(stat engine.Stat, n int) engine.Effect {
	num := engine.Number{Kind: engine.NumStat, Value: n, Stat: stat}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: stat, Player: engine.NoPlayer, Object: c.Source, Amount: c.G.NumberNow(c.Source, num)})
	}), num)
}

// backOnTop puts the dead monster on top of the monster deck.
var backOnTop = engine.EffectFunc(func(c *engine.Ctx) {
	if c.G.Object(c.EventObject).Zone.Kind == engine.ZoneOutside {
		c.G.PutIntoDeck(engine.MonsterDeck, c.EventObject, 0)
	}
})
