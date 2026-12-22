package fsp2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	askCancelWhichLoot     = engine.NewKey("ask.cancel_which_loot_card")
	askDeactivateWhichItem = engine.NewKey("ask.deactivate_which_item")
	askGiveCardTo          = engine.NewKey("ask.give_card_to")
	askGiveWhichItem       = engine.NewKey("ask.give_which_item")
	askLookAtThe           = engine.NewKey("ask.look_at_the_top_cards")
	askOrderBosses         = engine.NewKey("ask.order_bosses")
	askPutCardInSlot       = engine.NewKey("ask.put_card_in_slot")
	askRerollWhichOf       = engine.NewKey("ask.reroll_which_of_their_items")
)

// Pieces many cards share; they live in cardkit for every set.
var (
	extraLoot      = cardkit.ExtraLoot
	discardOne     = cardkit.DiscardOne
	rechargeAnItem = cardkit.RechargeAnItem
	damageAPlayer  = cardkit.DamageAPlayer
	damageAMonster = cardkit.DamageAMonster
	damageAnything = cardkit.DamageAnything
	changeRollBy   = cardkit.ChangeRollBy
	giveThisAway   = cardkit.GiveThisAway
	may            = cardkit.May
	monstersInPlay = cardkit.MonstersInPlay
	livingPlayers  = cardkit.LivingPlayers
	playerLabel    = cardkit.PlayerLabel

	attackRollOnThis    = cardkit.AttackRollOnThis
	whenThisTakesDamage = cardkit.WhenThisTakesDamage
	whenThisDealsDamage = cardkit.WhenThisDealsDamage
	forRoller           = cardkit.ForRoller
	pickAPlayer         = cardkit.PickAPlayer
	putBackInOrder      = cardkit.PutBackInOrder

	onYourAttackRollOf = cardkit.OnYourAttackRollOf
	itemsOf            = cardkit.ItemsOf
	freeSlots          = cardkit.FreeSlots
	lookMayDiscard     = cardkit.LookMayDiscard
)

// whenAnotherPlayerDies triggers each time another player dies.
func whenAnotherPlayerDies() engine.Trigger {
	return engine.Trigger{On: engine.EvDied, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Player != engine.NoPlayer && e.Player != g.Object(self).Controller
	}}
}

// reorderADeck is "Look at the top n cards of a deck and put them back in
// any order": the deck first, then one order question (19.16). n reads
// through markers (ADR 046).
func reorderADeck(n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if a[0] < 0 {
			return
		}
		c.G.SetDeckTop(c.Deck(a[0]), c.Order)
	}, engine.DeckQuestion(askLookAtThe), engine.Question{
		Text: cardkit.AskPutBack,
		Order: func(c *engine.Ctx, a []int) []engine.ObjectID {
			if a[0] < 0 {
				return nil
			}
			return c.G.DeckTop(c.Deck(a[0]), c.Num(engine.NumText, n))
		},
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// rerollAnItem is "Reroll an item" (yours only, if set), picked on
// resolution; eternal items can't be rerolled (R-MECH-48).
func rerollAnItem(yours bool) engine.Effect {
	items := func(c *engine.Ctx) []engine.ObjectID {
		p := engine.NoPlayer
		if yours {
			p = c.Controller
		}
		var out []engine.ObjectID
		for _, id := range itemsOf(c.G, p) {
			if !c.G.Eternal(id) {
				out = append(out, id)
			}
		}
		return out
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if ids := items(c); a[0] >= 0 && a[0] < len(ids) {
			c.G.RerollItem(ids[a[0]])
		}
	}, engine.Question{Text: cardkit.AskRerollWhichItem, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		var out []engine.Msg
		for _, id := range items(c) {
			out = append(out, engine.CardOption(c.G.Object(id).Card))
		}
		return out
	}})
}

// rerollYourItems is "Reroll each item you control".
var rerollYourItems = engine.EffectFunc(func(c *engine.Ctx) {
	for _, id := range itemsOf(c.G, c.Controller) {
		if !c.G.Eternal(id) {
			c.G.RerollItem(id)
		}
	}
})

// discardHandThenLoot is "Discard your hand, then loot n"; Loot reads n
// through markers.
func discardHandThenLoot(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		for _, id := range append([]engine.ObjectID(nil), c.G.Players[c.Controller].Hand...) {
			c.G.DiscardFromHand(c.Controller, id)
		}
		c.Do(engine.Loot(n))
	}), engine.Number{Kind: engine.NumLoot, Value: n})
}

// discard is "Discard n loot cards": one hand question per card, as
// many as n reads through markers (ADR 046).
func discard(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		for range c.Num(engine.NumText, n) {
			c.Do(discardOne)
		}
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// expandSlots is "expand monster slots by n".
func expandSlots(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.ExpandMonsters(c.Num(engine.NumText, n))
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// cancelALoot is "Cancel the effect of a loot being played", picked on
// resolution among the loot cards on the stack.
var cancelALoot = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := lootsOnStack(c); a[0] >= 0 && a[0] < len(ids) {
		c.G.CancelStackItem(ids[a[0]])
	}
}, engine.Question{Text: askCancelWhichLoot, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, id := range lootsOnStack(c) {
		it, _ := c.G.StackItemByID(id)
		out = append(out, engine.CardOption(it.Card))
	}
	return out
}})

func lootsOnStack(c *engine.Ctx) []int {
	var out []int
	for _, it := range c.G.Stack {
		if it.Kind == engine.StackLoot && it.Source != c.Source {
			out = append(out, it.ID)
		}
	}
	return out
}

// whenYouMiss triggers when the controller's attack roll misses.
func whenYouMiss() engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Text == "attack" && e.Player == g.Object(self).Controller && g.Attack.Started && e.Amount < g.Evasion(g.Attack.Target)
	}}
}

// isAttackRoll: a dice roll target that is an attack roll.
func isAttackRoll(g *engine.Game, _ engine.ObjectID, c engine.Chosen) bool {
	it, ok := g.StackItemByID(c.StackID)
	return ok && it.Attack
}

// killYou is "die!" for the controller.
var killYou = engine.EffectFunc(func(c *engine.Ctx) {
	if !c.G.Players[c.Controller].Dead {
		them := *c
		them.Targets = []engine.Chosen{{Kind: engine.TargetPlayer, Player: c.Controller}}
		them.Do(engine.Kill(0))
	}
})

// monstersDCOnYourTurn is "Monsters have +1 DC on your turn".
var monstersDCOnYourTurn = engine.Static{Stat: engine.StatMonsterDC, Amount: 1, Applies: func(g *engine.Game, self engine.ObjectID, _ engine.PlayerID, _ engine.ObjectID) bool {
	return g.Turn.Active == g.Object(self).Controller
}}

// whenYouDealDamage triggers each time the controller deals damage to a
// monster or another player.
func whenYouDealDamage() engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		me := g.Object(self).Controller
		return e.By == int(me)+1 && e.Player != me // not "take damage" from your own effects
	}}
}

// whenYouKill triggers when a monster or player the controller killed dies.
func whenYouKill() engine.Trigger {
	return engine.Trigger{On: engine.EvDied, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		me := g.Object(self).Controller
		if e.Player != engine.NoPlayer {
			return e.Player != me && g.Players[e.Player].KilledBy == int(me)+1
		}
		return e.Prev != 0 && g.Object(e.Prev).KilledBy == int(me)+1
	}}
}

// combatDamageToAMonster triggers when the controller's attack deals
// combat damage to a monster; c.EventObject is the monster.
func combatDamageToAMonster() engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Text == "combat" && e.Player == engine.NoPlayer && e.Object != 0 && g.Turn.Active == g.Object(self).Controller
	}}
}

// damageAnotherThan deals 1 damage to a monster or player other than the
// monster that was just damaged.
var damageAnotherThan = engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
	if ts := otherTargets(c); a[0] >= 0 && a[0] < len(ts) {
		c.G.DealDamageTo(ts[a[0]], c.Num(engine.NumDamage, 1), c.Controller, c.Source)
	}
}, engine.Question{Text: cardkit.AskDeal1DamageTo, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, t := range otherTargets(c) {
		if t.IsPlayer {
			out = append(out, playerLabel(c.G, t.Player))
		} else {
			out = append(out, engine.CardOption(c.G.Object(t.Object).Card))
		}
	}
	return out
}}), engine.Number{Kind: engine.NumDamage, Value: 1})

func otherTargets(c *engine.Ctx) []engine.Target {
	var out []engine.Target
	for _, id := range monstersInPlay(c.G) {
		if id != c.EventObject {
			out = append(out, engine.Target{Object: id})
		}
	}
	for _, p := range livingPlayers(c.G, engine.NoPlayer) {
		out = append(out, engine.Target{Player: p, IsPlayer: true})
	}
	return out
}

// eachPlayerDestroysASoul: each player, in turn order, picks a soul they
// control to destroy.
var eachPlayerDestroysASoul = engine.EffectFunc(func(c *engine.Ctx) {
	p := c.G.Turn.Active
	for range c.G.Players {
		pl := p
		them := *c
		them.Controller = pl
		them.Do(engine.Ask(func(c *engine.Ctx, a []int) {
			if ids := c.G.DestroyableSouls(c.Controller); a[0] >= 0 && a[0] < len(ids) {
				c.G.DestroyObject(c.Controller, ids[a[0]])
			}
		}, engine.Question{Text: cardkit.AskDestroyWhichSoul, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			var out []engine.Msg
			for _, id := range c.G.DestroyableSouls(c.Controller) {
				out = append(out, engine.CardOption(c.G.Object(id).Card))
			}
			return out
		}}))
		p = c.G.PlayerAfter(p)
	}
})

// giveLootThenPlay: target 0 gives the controller a loot card of their
// choice; it is revealed, then played for free if able.
var giveLootThenPlay = engine.Ask(func(c *engine.Ctx, a []int) {
	from := c.Targets[0].Player
	hand := c.G.Players[from].Hand
	if a[0] < 0 || a[0] >= len(hand) {
		return
	}
	id := c.G.GiveHandCard(from, c.Controller, hand[a[0]])
	for _, pl := range c.G.Players {
		c.G.LookAt(pl.ID, id) // "Reveal it"
	}
	c.G.PlayLootFree(c.Controller, id)
}, engine.Question{
	Text:   cardkit.AskGiveWhichLootCard,
	Player: func(c *engine.Ctx, _ []int) engine.PlayerID { return c.Targets[0].Player },
	Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		var out []engine.Msg
		for _, id := range c.G.Players[c.Targets[0].Player].Hand {
			out = append(out, engine.CardOption(c.G.Object(id).Card))
		}
		return out
	},
})

// divorce: target 0 gives half their cents and loot cards, rounded down,
// then an item, both of their choice.
var divorce = engine.EffectFunc(func(c *engine.Ctx) {
	from := c.Targets[0].Player
	// The halves were read as it went on the stack (Q-67); a hand that
	// shrank since gives what it has.
	c.G.GiveCents(from, c.Controller, c.Noted[0])
	cards := min(c.Noted[1], len(c.G.Players[from].Hand))
	qs := make([]engine.Question, 0, cards+1)
	for range cards {
		qs = append(qs, engine.Question{
			Text:   cardkit.AskGiveWhichLootCard,
			Player: func(c *engine.Ctx, _ []int) engine.PlayerID { return c.Targets[0].Player },
			Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				var out []engine.Msg
				for _, id := range c.G.Players[c.Targets[0].Player].Hand {
					out = append(out, engine.CardOption(c.G.Object(id).Card))
				}
				return out
			},
		})
	}
	c.Do(engine.Ask(func(c *engine.Ctx, a []int) {
		// Each answer indexes the hand as it was; give from the highest
		// index down so earlier indexes stay valid.
		hand := append([]engine.ObjectID(nil), c.G.Players[from].Hand...)
		picked := map[int]bool{}
		for _, i := range a {
			if i >= 0 && i < len(hand) {
				picked[i] = true
			}
		}
		for i := len(hand) - 1; i >= 0; i-- {
			if picked[i] {
				c.G.GiveHandCard(from, c.Controller, hand[i])
			}
		}
	}, qs...), engine.Ask(func(c *engine.Ctx, a []int) {
		if ids := itemsOf(c.G, from); a[0] >= 0 && a[0] < len(ids) {
			c.G.GainControl(c.Controller, ids[a[0]])
		}
	}, engine.Question{
		Text:   askGiveWhichItem,
		Player: func(c *engine.Ctx, _ []int) engine.PlayerID { return c.Targets[0].Player },
		Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			var out []engine.Msg
			for _, id := range itemsOf(c.G, c.Targets[0].Player) {
				out = append(out, engine.CardOption(c.G.Object(id).Card))
			}
			return out
		},
	}))
})

// rerollRollersItem: "you may reroll an item they control" for the
// player who rolled.
var rerollRollersItem = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := rerollable(c.G, c.EventPlayer); a[0] >= 0 && a[0] < len(ids) {
		c.G.RerollItem(ids[a[0]])
	}
}, engine.Question{Text: askRerollWhichOf, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, id := range rerollable(c.G, c.EventPlayer) {
		out = append(out, engine.CardOption(c.G.Object(id).Card))
	}
	if len(out) == 0 {
		return nil
	}
	return append(out, engine.AskNone.Msg())
}})

func rerollable(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	if p == engine.NoPlayer {
		return nil
	}
	var out []engine.ObjectID
	for _, id := range itemsOf(g, p) {
		if !g.Eternal(id) {
			out = append(out, id)
		}
	}
	return out
}

// deactivateAnItem: "you may deactivate an item". Only items with a ↷
// ability are offered; a passive item has nothing to deactivate (Q-25).
var deactivateAnItem = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := cardkit.DeactivatableItems(c.G, engine.NoPlayer); a[0] >= 0 && a[0] < len(ids) {
		c.G.Deactivate(ids[a[0]])
	}
}, engine.Question{Text: askDeactivateWhichItem, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, id := range cardkit.DeactivatableItems(c.G, engine.NoPlayer) {
		out = append(out, engine.CardOption(c.G.Object(id).Card))
	}
	if len(out) == 0 {
		return nil
	}
	return append(out, engine.AskNone.Msg())
}})

// storeRoll keeps the roll's result for Telepathy for Dummies. Its
// results are not printed (engine.EqualToRoll).
func storeRoll() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect {
		return []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
			clearStoredRoll(c.G, c.Source)
			c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: engine.StatUsed, Player: engine.NoPlayer, Object: c.Source, Amount: -r})
		})}
	})
}

// storedRoll is the stored result, 0 if none; it is kept as a negative
// "used" mark so it ends with the turn.
func storedRoll(g *engine.Game, self engine.ObjectID) int {
	for _, b := range g.Boosts {
		if b.Stat == engine.StatUsed && b.Object == self && b.Amount < 0 {
			return -b.Amount
		}
	}
	return 0
}

func clearStoredRoll(g *engine.Game, self engine.ObjectID) {
	kept := g.Boosts[:0]
	for _, b := range g.Boosts {
		if b.Stat != engine.StatUsed || b.Object != self || b.Amount >= 0 {
			kept = append(kept, b)
		}
	}
	g.Boosts = kept
}

// cardArgs are a question's values: the card it is about.
func cardArgs(card engine.CardRef) func(*engine.Ctx, []int) []engine.Arg {
	return func(*engine.Ctx, []int) []engine.Arg { return []engine.Arg{engine.CardArg("card", card)} }
}

// revealGiveCurses: reveal the top 6 monster cards; each curse goes to a
// player of the controller's choice; the rest go to the bottom.
var revealGiveCurses = engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
	top := c.G.DeckTop(engine.MonsterDeck, c.Num(engine.NumText, 6))
	for _, pl := range c.G.Players {
		c.G.LookAt(pl.ID, top...)
	}
	var curses, rest []engine.ObjectID
	for _, id := range top {
		if c.G.Def(id).Curse {
			curses = append(curses, id)
		} else {
			rest = append(rest, id)
		}
	}
	qs := make([]engine.Question, 0, len(curses))
	for _, id := range curses {
		card := c.G.Object(id).Card
		qs = append(qs, engine.Question{Text: askGiveCardTo, Args: cardArgs(card), Subject: func(*engine.Ctx, []int) engine.ObjectID { return id }, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			var out []engine.Msg
			for _, p := range livingPlayers(c.G, engine.NoPlayer) {
				out = append(out, playerLabel(c.G, p))
			}
			return out
		}})
	}
	c.Do(engine.Ask(func(c *engine.Ctx, a []int) {
		ps := livingPlayers(c.G, engine.NoPlayer)
		for i, id := range curses {
			if i < len(a) && a[i] >= 0 && a[i] < len(ps) {
				c.G.GiveCurseFromDeck(id, ps[a[i]])
			}
		}
		c.G.ToBottomRandom(engine.MonsterDeck, rest) // House: not "any order" (Q-22)
	}, qs...))
}), engine.Number{Kind: engine.NumText, Value: 6})

// thisGains gives this monster +n of a stat till end of turn; n may be
// negative ("-1 ATK") and reads through markers with its sign (ADR 046).
func thisGains(stat engine.Stat, n int) engine.Effect {
	num := engine.Number{Kind: engine.NumStat, Value: n, Stat: stat}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: stat, Player: engine.NoPlayer, Object: c.Source, Amount: c.G.NumberNow(c.Source, num)})
	}), num)
}

// healThis heals this monster by n.
func healThis(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.HealObject(c.Source, c.Num(engine.NumText, n))
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// thisTakes deals n damage from this monster to itself: "This takes 1
// damage".
func thisTakes(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.DealDamageTo(engine.Target{Object: c.Source}, c.Num(engine.NumDamage, n), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// damageActive deals n damage from this monster to the active player.
func damageActive(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.DealDamageTo(engine.Target{Player: c.G.Turn.Active, IsPlayer: true}, c.Num(engine.NumDamage, n), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// eachPlayerTakes deals n damage from this card to each living player.
func eachPlayerTakes(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		for _, p := range livingPlayers(c.G, engine.NoPlayer) {
			c.G.DealDamageTo(engine.Target{Player: p, IsPlayer: true}, c.Num(engine.NumDamage, n), engine.NoPlayer, c.Source)
		}
	}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// damageNeighbour deals 1 damage to the player to the active player's
// left (the next in turn order, R-TURN-01) or right.
func damageNeighbour(left bool) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		p := c.G.PlayerBefore(c.G.Turn.Active)
		if left {
			p = c.G.PlayerAfter(c.G.Turn.Active)
		}
		c.G.DealDamageTo(engine.Target{Player: p, IsPlayer: true}, c.Num(engine.NumDamage, 1), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: 1})
}

// mustAttackThis is "The active player must attack this once each turn
// if able".
var mustAttackThis = engine.EffectFunc(func(c *engine.Ctx) {
	if c.G.Object(c.Source).Zone.Kind == engine.ZoneInPlay && (!c.G.Attack.Started || c.G.Attack.Target != c.Source) {
		c.G.OweAttack(c.Source)
	}
})

// mostSouls lists the players who control the most souls, or tied.
func mostSouls(g *engine.Game) []engine.PlayerID {
	most := 0
	for _, pl := range g.Players {
		most = max(most, g.SoulValue(pl.ID))
	}
	var out []engine.PlayerID
	for _, pl := range g.Players {
		if g.SoulValue(pl.ID) == most {
			out = append(out, pl.ID)
		}
	}
	return out
}

// revealTwoBosses reveals monster cards till 2 bosses (monsters with a soul,
// S-YUG); they go to monster slots not being attacked, the rest into
// discard; the active player must make one more attack, on one of them
// (19.241). In one slot the top boss covers the other (R-ZONE-10), so
// only the top one can be attacked.
//
// The controller first orders the bosses with an order question, top
// first, as "put them back in any order" reads: the first boss is the
// one on top if both share a slot (S-DCR #33, 19.260). Then one slot
// question per boss, in that order; the bosses are placed bottom first,
// so the first one ends on top.
var revealTwoBosses = engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
	// An empty deck refills on the way (R-ZONE-05, 19.290).
	bosses := c.G.RevealTill(engine.MonsterDeck, c.Num(engine.NumText, 2), func(id engine.ObjectID) bool {
		d := c.G.Def(id)
		return d.Kind == engine.MonsterCard && d.Soul > 0
	})
	// ordered is the bosses top first: the order answer, or as revealed
	// while there is none (one boss, or none).
	ordered := func(c *engine.Ctx) []engine.ObjectID {
		if len(c.Order) == len(bosses) {
			return c.Order
		}
		return bosses
	}
	qs := []engine.Question{{
		Text:  askOrderBosses,
		Order: func(*engine.Ctx, []int) []engine.ObjectID { return bosses },
	}}
	for i := range bosses {
		boss := func(c *engine.Ctx) engine.ObjectID { return ordered(c)[i] }
		qs = append(qs, engine.Question{
			Text: askPutCardInSlot,
			Args: func(c *engine.Ctx, _ []int) []engine.Arg {
				return []engine.Arg{engine.CardArg("card", c.G.Object(boss(c)).Card)}
			},
			Subject: func(c *engine.Ctx, _ []int) engine.ObjectID { return boss(c) },
			Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				var out []engine.Msg
				for _, i := range freeSlots(c.G) {
					out = append(out, engine.SlotOption(i+1, ""))
				}
				return out
			},
		})
	}
	c.Do(engine.Ask(func(c *engine.Ctx, a []int) {
		slots := freeSlots(c.G)
		order := ordered(c)
		var placed []engine.ObjectID
		for i := len(order) - 1; i >= 0; i-- { // bottom first: the first ends on top
			if s := a[1+i]; s >= 0 && s < len(slots) {
				placed = append(placed, c.G.PlaceFromDeck(order[i], slots[s]))
			}
		}
		c.G.ForceAttackOn(placed...) // "on one of them" (19.241)
	}, qs...))
}), engine.Number{Kind: engine.NumText, Value: 2})
