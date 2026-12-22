package r

import (
	"slices"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// The card's own lines; their words are in en.json (ADR 021).
var (
	askCounterAddNamed   = engine.NewKey("ask.counter.add_named")
	askCounterAdd        = engine.NewKey("ask.counter.add")
	askAPlayerAt         = engine.NewKey("ask.a_player_at_random")
	askChangeTheCounters = engine.NewKey("ask.change_the_counters_of_which")
	askChooseAPlayer     = engine.NewKey("ask.choose_a_player")
	askDealDamageTo      = engine.NewKey("ask.deal_damage_to")
	askPutWhichShop      = engine.NewKey("ask.put_which_shop_item_into")
	askStealWhichShop    = engine.NewKey("ask.steal_which_shop_item")
	askTakeWhichCard     = engine.NewKey("ask.take_which_card_from_the")
	askWhichChange       = engine.NewKey("ask.which_change")
	askWhoGainsThe       = engine.NewKey("ask.who_gains_the_soul")
)

// The engine's options for removing a counter (19.270).
var (
	askCounterRemoveNamed = engine.AskCounterRemoveNamed
	askCounterRemove      = engine.AskCounterRemove
)

// Pieces many cards share; they live in cardkit for every set.
var (
	itemsOf        = cardkit.ItemsOf
	freeSlots      = cardkit.FreeSlots
	notAttacked    = cardkit.NotAttacked
	inShop         = cardkit.InShop
	putBackInOrder = cardkit.PutBackInOrder
	otherPlayers   = cardkit.OtherPlayers
	damageAMonster = cardkit.DamageAMonster
	playerLabel    = cardkit.PlayerLabel
	damageAnything = cardkit.DamageAnything
	monstersInPlay = cardkit.MonstersInPlay
	discardOne     = cardkit.DiscardOne
	extraLoot      = cardkit.ExtraLoot
)

// eachOtherThan deals n damage from the controller to each player but
// skip and the controller, in turn order from the controller (R-MECH-28).
// n is printed: it reads through markers; the card lists it as NumDamage.
func eachOtherThan(c *engine.Ctx, skip engine.PlayerID, n int) {
	n = c.Num(engine.NumDamage, n)
	order := []engine.PlayerID{}
	p := c.Controller
	for range c.G.Players {
		if p != skip && p != c.Controller {
			order = append(order, p)
		}
		p = c.G.PlayerAfter(p)
	}
	// The first in turn order resolves first: it goes on the stack last.
	for i := len(order) - 1; i >= 0; i-- {
		c.G.DealDamageTo(engine.Target{Player: order[i], IsPlayer: true}, n, c.Controller, c.Source)
	}
}

// stealFromShop: player p steals a shop item of their choice; with may
// they may decline.
func stealFromShop(p engine.PlayerID, may bool) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if items := c.G.ShopItems(); a[0] >= 0 && a[0] < len(items) {
			c.G.GainControl(p, items[a[0]])
		}
	}, engine.Question{
		Text:   askStealWhichShop,
		Player: func(*engine.Ctx, []int) engine.PlayerID { return p },
		Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			out := labelsOf(c.G, c.G.ShopItems())
			if may && len(out) > 0 {
				out = append(out, engine.AskNone.Msg())
			}
			return out
		},
	})
}

// labelsOf lists the cards of objects as options.
func labelsOf(g *engine.Game, ids []engine.ObjectID) []engine.Msg { return g.Labels(ids) }

// playerLabels names players as the prompts do.
func playerLabels(g *engine.Game, ps []engine.PlayerID) []engine.Msg {
	return cardkit.PlayerLabels(g, ps)
}

// othersInOrder lists the other players in turn order from the
// controller.
func othersInOrder(c *engine.Ctx) []engine.PlayerID {
	var out []engine.PlayerID
	p := c.G.PlayerAfter(c.Controller)
	for range len(c.G.Players) - 1 {
		out = append(out, p)
		p = c.G.PlayerAfter(p)
	}
	return out
}

// youThenOthers is the controller, then each other player in turn
// order: "choose a player" may name yourself (Lust for Blood!: S-DCR #111,
// Q-73).
func youThenOthers(c *engine.Ctx) []engine.PlayerID {
	return append([]engine.PlayerID{c.Controller}, othersInOrder(c)...)
}

// eachOtherMay asks each other player, in turn order, a yes-or-no
// question; do gets the players who said yes ("each other player may
// choose to loot 1").
func eachOtherMay(question engine.Key, do func(c *engine.Ctx, yes []engine.PlayerID)) engine.Effect {
	qs := make([]engine.Question, 3) // at most 3 other players
	for i := range qs {
		qs[i] = engine.Question{
			Text:   question,
			Player: func(c *engine.Ctx, _ []int) engine.PlayerID { return othersInOrder(c)[i] },
			Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				if i >= len(othersInOrder(c)) {
					return nil
				}
				return engine.Options(engine.AskYes, engine.AskNo)
			},
		}
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		var yes []engine.PlayerID
		for i, p := range othersInOrder(c) {
			if i < len(a) && a[i] == 0 {
				yes = append(yes, p)
			}
		}
		do(c, yes)
	}, qs...)
}

// eachGivesYouALoot: each of ps gives the controller a loot card of
// their choice, in order.
func eachGivesYouALoot(ps []engine.PlayerID) engine.Effect {
	qs := make([]engine.Question, len(ps))
	for i, p := range ps {
		qs[i] = engine.Question{
			Text:    cardkit.AskGiveWhichLootCard,
			Player:  func(*engine.Ctx, []int) engine.PlayerID { return p },
			Options: func(c *engine.Ctx, _ []int) []engine.Msg { return labelsOf(c.G, c.G.Players[p].Hand) },
		}
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		for i, p := range ps {
			if hand := c.G.Players[p].Hand; a[i] >= 0 && a[i] < len(hand) {
				c.G.GiveHandCard(p, c.Controller, hand[a[i]])
			}
		}
	}, qs...)
}

// discardAShopItem puts a shop item of the controller's choice into
// discard; its slot is refilled.
var discardAShopItem = shopItemToDiscard(false)

// mayDiscardAShopItem is discardAShopItem with "none".
var mayDiscardAShopItem = shopItemToDiscard(true)

func shopItemToDiscard(may bool) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if items := c.G.ShopItems(); a[0] >= 0 && a[0] < len(items) {
			c.G.DiscardShopItem(items[a[0]])
		}
	}, engine.Question{Text: askPutWhichShop, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		out := labelsOf(c.G, c.G.ShopItems())
		if may && len(out) > 0 {
			out = append(out, engine.AskNone.Msg())
		}
		return out
	}})
}

// cardsInPlay lists the non-eternal cards in play: characters, items,
// shop items, monsters and rooms.
func cardsInPlay(g *engine.Game) []engine.ObjectID {
	var out []engine.ObjectID
	for _, pl := range g.Players {
		out = append(out, pl.Character)
		for _, id := range pl.InPlay {
			if g.Object(id).Role == engine.RoleItem {
				out = append(out, id)
			}
		}
	}
	out = append(out, g.ShopItems()...)
	for _, rows := range append(g.MonsterRows(), g.Rooms) {
		for _, s := range rows {
			if top, ok := s.TopOf(); ok {
				out = append(out, top)
			}
		}
	}
	kept := out[:0]
	for _, id := range out {
		if !g.Eternal(id) {
			kept = append(kept, id)
		}
	}
	return kept
}

// changeACounter: "Choose a non-eternal card in play. Put a counter on it
// of a type already on it or remove a counter from it" (Marbles). With
// items, only items, and a generic counter may always be added
// (Playdough Cookie); with none, the controller may choose nothing.
func changeACounter(items bool) engine.Effect { return changeCounters(items, nil) }

// changeACounterOr is changeACounter for items: "Put a counter on that
// item or remove one from it. Otherwise, …" runs otherwise on "none"
// (Playdough Cookie).
func changeACounterOr(otherwise engine.Effect) engine.Effect { return changeCounters(true, otherwise) }

func changeCounters(items bool, otherwise engine.Effect) engine.Effect {
	cards := func(g *engine.Game) []engine.ObjectID {
		var out []engine.ObjectID
		for _, id := range cardsInPlay(g) {
			o := g.Object(id)
			if items && o.Role != engine.RoleItem {
				continue
			}
			if items || o.AnyCounters() > 0 {
				out = append(out, id)
			}
		}
		return out
	}
	type change struct {
		name string
		n    int
	}
	changes := func(g *engine.Game, id engine.ObjectID) []change {
		o := g.Object(id)
		var out []change
		generic := false
		for _, ct := range o.CounterKinds() { // marks are no counters (19.270)
			out = append(out, change{ct.Name, 1}, change{ct.Name, -1})
			generic = generic || ct.Name == ""
		}
		if items && !generic {
			out = append(out, change{"", 1})
		}
		return out
	}
	// A named counter's name is a code ("gold"), not a key.
	add := func(n string) engine.Msg {
		if n == "" {
			return askCounterAdd.Msg()
		}
		return askCounterAddNamed.Msg(engine.Str("name", n))
	}
	remove := func(n string) engine.Msg {
		if n == "" {
			return askCounterRemove.Msg()
		}
		return askCounterRemoveNamed.Msg(engine.Str("name", n))
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		ids := cards(c.G)
		if a[0] < 0 || a[0] >= len(ids) || a[1] < 0 {
			if otherwise != nil {
				c.Do(otherwise)
			}
			return
		}
		ch := changes(c.G, ids[a[0]])[a[1]]
		c.G.AddNamedCounters(ids[a[0]], ch.name, ch.n)
	}, engine.Question{Text: askChangeTheCounters, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		out := labelsOf(c.G, cards(c.G))
		if items && len(out) > 0 {
			out = append(out, engine.AskNone.Msg())
		}
		return out
	}}, engine.Question{Text: askWhichChange, Options: func(c *engine.Ctx, a []int) []engine.Msg {
		ids := cards(c.G)
		if a[0] < 0 || a[0] >= len(ids) {
			return nil
		}
		var out []engine.Msg
		for _, ch := range changes(c.G, ids[a[0]]) {
			if ch.n > 0 {
				out = append(out, add(ch.name))
			} else {
				out = append(out, remove(ch.name))
			}
		}
		return out
	}})
}

// killYou kills the controller ("You die").
var killYou = engine.EffectFunc(func(c *engine.Ctx) {
	if !c.G.Players[c.Controller].Dead {
		them := *c
		them.Targets = []engine.Chosen{{Kind: engine.TargetPlayer, Player: c.Controller}}
		them.Do(engine.Kill(0))
	}
})

// discardHandLoot is "discard your hand and loot n".
func discardHandLoot(n int) engine.Effect {
	return listing(engine.EffectFunc(func(c *engine.Ctx) {
		for _, id := range append([]engine.ObjectID(nil), c.G.Players[c.Controller].Hand...) {
			c.G.DiscardFromHand(c.Controller, id)
		}
		c.Do(engine.Loot(n))
	}), engine.Loot(n))
}

// level is the name of level counters (R-MECH-41).
const level = engine.LevelCounter

// levelUp puts a level counter on this.
var levelUp = engine.EffectFunc(func(c *engine.Ctx) { c.G.AddNamedCounters(c.Source, level, 1) })

// atStartOfYourTurnAtLevel triggers at the start of the controller's turn
// while this has at least n levels.
func atStartOfYourTurnAtLevel(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvStartOfTurn, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		o := g.Object(self)
		return e.Player == o.Controller && o.CountersOf(level) >= n
	}}
}

// whenCounterReaches triggers when the nth counter is put on this; a
// counter of any kind counts (R-MECH-12, 19.270). The printed n reads
// through markers.
func whenCounterReaches(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvCounters, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		if e.Object != self || e.Amount <= 0 || engine.IsMark(e.Text) {
			return false
		}
		now, m := g.Object(self).AnyCounters(), g.Num(self, engine.NumText, n)
		return now-e.Amount < m && m <= now
	}, Numbers: []engine.Number{{Kind: engine.NumText, Value: n}}}
}

// noCombatDamageTakenOn: "You take no combat damage on attack rolls of …".
// The rolls read through markers; the card lists rollNumbers(rolls…).
func noCombatDamageTakenOn(rolls ...int) func(*engine.Game, engine.ObjectID, int, bool, int) int {
	return func(g *engine.Game, self engine.ObjectID, roll int, hit bool, n int) int {
		if !hit && slices.ContainsFunc(rolls, func(r int) bool { return roll == g.Num(self, engine.NumRoll, r) }) {
			return 0
		}
		return n
	}
}

// rollNumbers lists printed roll results as numbers: "attack rolls of 1
// or 6".
func rollNumbers(rolls ...int) []engine.Number {
	out := make([]engine.Number, len(rolls))
	for i, r := range rolls {
		out[i] = engine.Number{Kind: engine.NumRoll, Value: r}
	}
	return out
}

// numbersOf lists the printed numbers of effects as CardNumbers finds
// them, for a block that runs them inside its own closure (ADR 046).
func numbersOf(effects ...engine.Effect) []engine.Number {
	return engine.CardNumbers(engine.CardDef{Abilities: []engine.Ability{{Effects: effects}}})
}

// listing is e listing the numbers of the effects it runs in its
// closure; e is an Ask or an EffectFunc (engine.Numbered).
func listing(e engine.Effect, effects ...engine.Effect) engine.Effect {
	ns := numbersOf(effects...)
	if len(ns) == 0 {
		return e
	}
	return engine.Numbered(e, ns...)
}

// combatDamageToAMonster triggers when the controller deals combat damage
// to a monster; c.EventObject is the monster.
func combatDamageToAMonster() engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		me := g.Object(self).Controller
		return e.Text == "combat" && e.Player == engine.NoPlayer && e.Object != 0 && e.By == int(me)+1
	}}
}

// damageOtherThanEvent deals 1 damage to a monster or player other than
// the monster of the event ("another monster or player").
var damageOtherThanEvent = engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
	if ts := targetsBut(c); a[0] >= 0 && a[0] < len(ts) {
		c.G.DealDamageTo(ts[a[0]], c.Num(engine.NumDamage, 1), c.Controller, c.Source)
	}
}, engine.Question{Text: cardkit.AskDeal1DamageTo, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	var out []engine.Msg
	for _, t := range targetsBut(c) {
		if t.IsPlayer {
			out = append(out, playerLabel(c.G, t.Player))
		} else {
			out = append(out, engine.CardOption(c.G.Object(t.Object).Card))
		}
	}
	return out
}}), engine.Number{Kind: engine.NumDamage, Value: 1})

func targetsBut(c *engine.Ctx) []engine.Target {
	var out []engine.Target
	for _, id := range monstersInPlay(c.G) {
		if id != c.EventObject {
			out = append(out, engine.Target{Object: id})
		}
	}
	for _, p := range cardkit.LivingPlayers(c.G, engine.NoPlayer) {
		out = append(out, engine.Target{Player: p, IsPlayer: true})
	}
	return out
}

// soulsBehind is how many souls the player with the most souls has more
// than p.
func soulsBehind(g *engine.Game, p engine.PlayerID) int {
	most := 0
	for _, pl := range g.Players {
		most = max(most, g.SoulValue(pl.ID))
	}
	return most - g.SoulValue(p)
}

// revealTenTakeNamed reveals the top 10 loot cards; the controller takes
// those match picks, the rest go to the bottom of the loot deck.
func revealTenTakeNamed(match func(engine.CardRef) bool) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		top := c.G.DeckTop(engine.LootDeck, c.Num(engine.NumText, 10))
		for _, pl := range c.G.Players {
			c.G.LookAt(pl.ID, top...)
		}
		var rest []engine.ObjectID
		for _, id := range top {
			if match(c.G.Object(id).Card) {
				c.G.DeckToHand(engine.LootDeck, id, c.Controller)
			} else {
				rest = append(rest, id)
			}
		}
		c.G.ToBottomRandom(engine.LootDeck, rest)
	}), engine.Number{Kind: engine.NumText, Value: 10})
}

// lootDiscardToHand puts a card that match picks from the loot discard
// into the controller's hand; the controller chooses which.
func lootDiscardToHand(match func(engine.CardRef) bool) engine.Effect {
	cards := func(g *engine.Game) []engine.ObjectID {
		var out []engine.ObjectID
		for _, id := range g.Discards[engine.LootDeck] {
			if match(g.Object(id).Card) {
				out = append(out, id)
			}
		}
		return out
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if ids := cards(c.G); a[0] >= 0 && a[0] < len(ids) {
			c.G.DiscardToHand(engine.LootDeck, ids[a[0]], c.Controller)
		}
	}, engine.Question{Text: askTakeWhichCard, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		return labelsOf(c.G, cards(c.G))
	}})
}

// mayDeckQuestion asks for a deck, or "none"; check the answer with
// deckChosen before reading it with c.Deck.
func mayDeckQuestion(text engine.Key) engine.Question {
	q := engine.DeckQuestion(text)
	opts := q.Options
	q.Options = func(c *engine.Ctx, a []int) []engine.Msg { return append(opts(c, a), engine.AskNone.Msg()) }
	return q
}

// deckChosen: answer a picked a deck, not "none".
func deckChosen(c *engine.Ctx, a int) bool { return a >= 0 && a < len(c.G.DecksInPlay()) }

// othersOfActive lists the players other than the active one, in turn
// order from the active player.
func othersOfActive(g *engine.Game) []engine.PlayerID {
	return g.TurnOrderFrom(g.Turn.Active)[1:]
}

// playersCanBeAttacked: "The active player may attack other players.
// Attacked players have n+ DC" (R-ATK-20).
func playersCanBeAttacked(n int) engine.Static {
	return engine.Static{Stat: engine.StatPlayerAttackDC, Amount: n, Applies: func(*engine.Game, engine.ObjectID, engine.PlayerID, engine.ObjectID) bool {
		return true
	}}
}

// whenAttackedThis triggers when an attack is declared on this, also
// when it was revealed by an attack on the deck (R-ATK-06).
func whenAttackedThis() engine.Trigger {
	return engine.Trigger{On: engine.EvAttackTarget, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Object == self
	}}
}

// whenYouKillAPlayer triggers when another player the controller killed
// dies.
func whenYouKillAPlayer() engine.Trigger {
	return engine.Trigger{On: engine.EvDied, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		me := g.Object(self).Controller
		return e.Player != engine.NoPlayer && e.Player != me && g.Players[e.Player].KilledBy == int(me)+1
	}}
}

// markHelper remembers, till end of turn, the player this card
// chose (Sisters Vis); markedHelper reads it.
func markHelper(c *engine.Ctx, p engine.PlayerID) {
	cardkit.MarkUsedOn(c.G, c.Source, int(p)+1)
}

func markedHelper(c *engine.Ctx) (engine.PlayerID, bool) {
	for _, b := range c.G.Boosts {
		if b.Stat == engine.StatUsed && b.Object == c.Source && b.Amount > 0 {
			return engine.PlayerID(b.Amount - 1), true
		}
	}
	return engine.NoPlayer, false
}

// randomPlayerTakes: this deals n damage to a living player chosen at
// random; non-active players only if nonActive.
func randomPlayerTakes(n int, nonActive bool) engine.Effect {
	players := func(g *engine.Game) []engine.PlayerID {
		skip := engine.NoPlayer
		if nonActive {
			skip = g.Turn.Active
		}
		return cardkit.LivingPlayers(g, skip)
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if ps := players(c.G); a[0] >= 0 && a[0] < len(ps) {
			c.G.DealDamageTo(engine.Target{Player: ps[a[0]], IsPlayer: true}, c.Num(engine.NumDamage, n), engine.NoPlayer, c.Source)
		}
	}, engine.Question{Text: askAPlayerAt, Random: true, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		return playerLabels(c.G, players(c.G))
	}}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// damageActive: this deals n damage to the active player.
func damageActive(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.DealDamageTo(engine.Target{Player: c.G.Turn.Active, IsPlayer: true}, c.Num(engine.NumDamage, n), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: n})
}

// afterRewardsAnotherPlayer is the charmed monsters' "When this dies,
// after gaining rewards, choose another player. They …": the active
// player chooses; the effects run as that player's.
func afterRewardsAnotherPlayer(they string, effects ...engine.Effect) engine.Ability {
	return engine.Ability{
		Kind:    engine.Triggered,
		Text:    "When this dies, after gaining rewards, choose another player. " + they,
		Trigger: engine.AfterThisRewards(),
		Effects: []engine.Effect{listing(engine.Ask(func(c *engine.Ctx, a []int) {
			ps := othersOfActive(c.G)
			if a[0] < 0 || a[0] >= len(ps) {
				return
			}
			them := *c
			them.Controller = ps[a[0]]
			them.Do(effects...)
		}, engine.Question{Text: cardkit.AskChooseAnotherPlayer, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			return playerLabels(c.G, othersOfActive(c.G))
		}}), effects...)},
	}
}

// rechargeYourItem: the controller recharges a deactivated item they
// control; cardkit.RechargeableItems is the rule (19.146).
var rechargeYourItem = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := cardkit.RechargeableItems(c.G, c.Controller); a[0] >= 0 && a[0] < len(ids) {
		c.G.Recharge(ids[a[0]])
	}
}, engine.Question{Text: cardkit.AskRechargeWhichItem, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return labelsOf(c.G, cardkit.RechargeableItems(c.G, c.Controller))
}})

// centsEqualToRoll: the roller gains ¢ equal to the result; no result
// is printed (engine.EqualToRoll).
func centsEqualToRoll() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect { return []engine.Effect{engine.GainCents(r)} })
}

// damageNeighbour: this deals 1 damage to the player to the active
// player's left (next in turn order, R-TURN-01) or right.
func damageNeighbour(left bool) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		p := c.G.PlayerBefore(c.G.Turn.Active)
		if left {
			p = c.G.PlayerAfter(c.G.Turn.Active)
		}
		c.G.DealDamageTo(engine.Target{Player: p, IsPlayer: true}, c.Num(engine.NumDamage, 1), engine.NoPlayer, c.Source)
	}), engine.Number{Kind: engine.NumDamage, Value: 1})
}

// thisGains gives this monster n of a stat till end of turn; the
// printed n reads through markers and keeps its sign.
func thisGains(stat engine.Stat, n int) engine.Effect {
	num := engine.Number{Kind: engine.NumStat, Value: n, Stat: stat}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: stat, Player: engine.NoPlayer, Object: c.Source, Amount: c.G.NumberNow(c.Source, num)})
	}), num)
}

// killUpTo: the active player kills up to n other players, one at a
// time; "none" stops (S-YUG: up to includes none).
func killUpTo(n int) engine.Effect {
	left := func(c *engine.Ctx, a []int) []engine.PlayerID {
		ps := othersOfActive(c.G)
		for _, x := range a {
			if x < 0 || x >= len(ps) {
				return nil
			}
			ps = append(ps[:x:x], ps[x+1:]...)
		}
		return ps
	}
	// n reads through markers: a question for each kill it may come to
	// (up to 6); one past the count has no options and is never asked.
	qs := make([]engine.Question, max(n, 6))
	for i := range qs {
		qs[i] = engine.Question{Text: cardkit.AskKillPlayer, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			ps := left(c, a[:i])
			if len(ps) == 0 || i >= c.Num(engine.NumText, n) {
				return nil
			}
			return append(playerLabels(c.G, ps), engine.AskNone.Msg())
		}}
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		ps := othersOfActive(c.G)
		var picked []engine.PlayerID
		for i, x := range a {
			if x < 0 || x >= len(ps) || i >= c.Num(engine.NumText, n) {
				break
			}
			picked = append(picked, ps[x])
			ps = append(ps[:x:x], ps[x+1:]...)
		}
		for _, p := range picked {
			them := *c
			them.Targets = []engine.Chosen{{Kind: engine.TargetPlayer, Player: p}}
			them.Do(engine.Kill(0))
		}
	}, qs...), engine.Number{Kind: engine.NumText, Value: n})
}

// cursesInDeck lists the curse cards in the monster deck.
func cursesInDeck(g *engine.Game) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range g.Decks[engine.MonsterDeck] {
		if g.Def(id).Curse {
			out = append(out, id)
		}
	}
	return out
}

// slotQuestionAfterPick asks for a free monster slot once the question
// before it picked something.
func slotQuestionAfterPick(text engine.Key) engine.Question {
	q := slotQuestion(text)
	opts := q.Options
	q.Options = func(c *engine.Ctx, a []int) []engine.Msg {
		if a[len(a)-1] < 0 {
			return nil
		}
		return opts(c, a)
	}
	return q
}

// vote: each living player, in turn order from the active player, votes
// for one option (R-MECH-49); decide gets the votes per option.
func vote(question engine.Key, options []engine.Key, decide func(c *engine.Ctx, votes []int)) engine.Effect {
	voters := func(c *engine.Ctx) []engine.PlayerID { return cardkit.LivingPlayers(c.G, engine.NoPlayer) }
	inOrder := func(c *engine.Ctx) []engine.PlayerID {
		var out []engine.PlayerID
		for _, p := range c.G.TurnOrderFrom(c.G.Turn.Active) {
			if slices.Contains(voters(c), p) {
				out = append(out, p)
			}
		}
		return out
	}
	qs := make([]engine.Question, 4)
	for i := range qs {
		qs[i] = engine.Question{
			Text:   question,
			Player: func(c *engine.Ctx, _ []int) engine.PlayerID { return inOrder(c)[i] },
			Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				if i >= len(inOrder(c)) {
					return nil
				}
				return engine.Options(options...)
			},
		}
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		votes := make([]int, len(options))
		for _, x := range a {
			if x >= 0 && x < len(votes) {
				votes[x]++
			}
		}
		decide(c, votes)
	}, qs...)
}

// rerollAnyNumber: the controller rerolls any number of their
// non-eternal items, picked one at a time (up to max).
func rerollAnyNumber(most int) engine.Effect {
	items := func(c *engine.Ctx) []engine.ObjectID {
		var out []engine.ObjectID
		for _, id := range itemsOf(c.G, c.Controller) {
			if !c.G.Eternal(id) {
				out = append(out, id)
			}
		}
		return out
	}
	left := func(c *engine.Ctx, a []int) ([]engine.ObjectID, bool) {
		ids := items(c)
		for _, x := range a {
			if x < 0 || x >= len(ids) {
				return nil, true
			}
			ids = append(ids[:x:x], ids[x+1:]...)
		}
		return ids, false
	}
	qs := make([]engine.Question, most)
	for i := range qs {
		qs[i] = engine.Question{Text: cardkit.AskRerollWhichItem, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			ids, done := left(c, a[:i])
			if done || len(ids) == 0 {
				return nil
			}
			return append(labelsOf(c.G, ids), engine.AskDone.Msg())
		}}
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		ids := items(c)
		var picked []engine.ObjectID
		for _, x := range a {
			if x < 0 || x >= len(ids) {
				break
			}
			picked = append(picked, ids[x])
			ids = append(ids[:x:x], ids[x+1:]...)
		}
		for _, id := range picked {
			c.G.RerollItem(id)
		}
	}, qs...)
}

// damageAChosenPlayer is "Choose a player. They take n damage.".
func damageAChosenPlayer(n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		if ps := cardkit.LivingPlayers(c.G, engine.NoPlayer); a[0] >= 0 && a[0] < len(ps) {
			c.G.DealDamageTo(engine.Target{Player: ps[a[0]], IsPlayer: true}, c.Num(engine.NumDamage, n), c.Controller, c.Source)
		}
	}, cardkit.PickAPlayer(askChooseAPlayer)), engine.Number{Kind: engine.NumDamage, Value: n})
}

// backIntoDeck puts this event into the monster deck n cards from the
// top; its slot is refilled.
func backIntoDeck(n int) engine.Effect {
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		// The event is in discard by now (Q-78); it goes from there.
		if id := c.G.Follow(c.Source); c.G.Object(id).Zone.Kind == engine.ZoneInPlay || c.G.Object(id).Zone == engine.DiscardZone(engine.MonsterDeck) {
			c.G.PutIntoDeck(engine.MonsterDeck, id, c.Num(engine.NumText, n))
			c.G.RefillSlots()
		}
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// monstersAndPlayers lists the monsters in play and the living players,
// as chosen targets.
func monstersAndPlayers(g *engine.Game) []engine.Chosen {
	var out []engine.Chosen
	for _, id := range monstersInPlay(g) {
		out = append(out, engine.Chosen{Kind: engine.TargetMonster, Player: engine.NoPlayer, Object: id})
	}
	for _, p := range cardkit.LivingPlayers(g, engine.NoPlayer) {
		out = append(out, engine.Chosen{Kind: engine.TargetPlayer, Player: p})
	}
	return out
}

// chosenLabels names chosen targets as the prompts do.
func chosenLabels(g *engine.Game, cs []engine.Chosen) []engine.Msg {
	out := make([]engine.Msg, len(cs))
	for i, c := range cs {
		if c.Kind == engine.TargetPlayer {
			out[i] = playerLabel(g, c.Player)
		} else {
			out[i] = engine.CardOption(g.Object(c.Object).Card)
		}
	}
	return out
}

// discardN: the controller discards n loot cards of their choice.
func discardN(n int) engine.Effect {
	qs := make([]engine.Question, n)
	for i := range qs {
		qs[i] = engine.Question{Text: cardkit.AskDiscardWhich, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			return labelsOf(c.G, handLeft(c, a[:i]))
		}}
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		left := append([]engine.ObjectID(nil), c.G.Players[c.Controller].Hand...)
		for _, x := range a {
			if x < 0 || x >= len(left) {
				return
			}
			c.G.DiscardFromHand(c.Controller, left[x])
			left = append(left[:x:x], left[x+1:]...)
		}
	}, qs...)
}

// mustAttackThis is "The active player must attack this once each turn
// if able".
var mustAttackThis = engine.EffectFunc(func(c *engine.Ctx) {
	if c.G.Object(c.Source).Zone.Kind == engine.ZoneInPlay && (!c.G.Attack.Started || c.G.Attack.Target != c.Source) {
		c.G.OweAttack(c.Source)
	}
})

// lowestRollDies: each player rolls; each player who rolls the lowest or
// tied for the lowest dies (The Beast!). The last result to resolve
// compares them; results are kept as marks on this card.
var lowestRollDies = engine.EachPlayer(engine.Roll(lowestTable()))

// lowestTable prints no result: each is "the roll" (engine.EqualToRoll).
func lowestTable() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect {
		return []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) {
			cardkit.MarkUsedOn(c.G, c.Source, 100+10*r+int(c.Controller))
			results := map[engine.PlayerID]int{}
			for _, b := range c.G.Boosts {
				if b.Stat == engine.StatUsed && b.Object == c.Source && b.Amount >= 100 {
					results[engine.PlayerID((b.Amount-100)%10)] = (b.Amount - 100) / 10
				}
			}
			if len(results) < len(c.G.Players) {
				return
			}
			low := 7
			for _, v := range results {
				low = min(low, v)
			}
			// Deaths go on the stack in reverse turn order (R-MECH-28).
			order := c.G.TurnOrderFrom(c.G.Turn.Active)
			for i := len(order) - 1; i >= 0; i-- {
				if p := order[i]; results[p] == low {
					them := *c
					them.Targets = []engine.Chosen{{Kind: engine.TargetPlayer, Player: p}}
					them.Do(engine.Kill(0))
				}
			}
			clearMarks(c.G, c.Source)
		})}
	})
}

// clearMarks removes the roll marks lowestTable keeps on id.
func clearMarks(g *engine.Game, id engine.ObjectID) {
	kept := g.Boosts[:0]
	for _, b := range g.Boosts {
		if b.Stat != engine.StatUsed || b.Object != id || b.Amount < 100 {
			kept = append(kept, b)
		}
	}
	g.Boosts = kept
}

// othersOf lists the players other than p, in turn order from p.
func othersOf(g *engine.Game, p engine.PlayerID) []engine.PlayerID {
	return g.TurnOrderFrom(p)[1:]
}

// otherMonsters lists the monsters in play but m.
func otherMonsters(g *engine.Game, m engine.ObjectID) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range monstersInPlay(g) {
		if id != m {
			out = append(out, id)
		}
	}
	return out
}

// nonEternalItems lists the non-eternal items p controls.
func nonEternalItems(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range itemsOf(g, p) {
		if !g.Eternal(id) {
			out = append(out, id)
		}
	}
	return out
}

// damageUpTo deals n damage to each of up to most different monsters or
// players, picked one at a time.
func damageUpTo(most, n int) engine.Effect {
	left := func(c *engine.Ctx, a []int) ([]engine.Chosen, bool) {
		ts := monstersAndPlayers(c.G)
		for _, x := range a {
			if x < 0 || x >= len(ts) {
				return nil, true
			}
			ts = append(ts[:x:x], ts[x+1:]...)
		}
		return ts, false
	}
	// most reads through markers: a question for each target it may come
	// to (up to 6); one past the count has no options and is never asked.
	qs := make([]engine.Question, max(most, 6))
	for i := range qs {
		qs[i] = engine.Question{Text: askDealDamageTo, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			ts, done := left(c, a[:i])
			if done || len(ts) == 0 || i >= c.Num(engine.NumText, most) {
				return nil
			}
			return append(chosenLabels(c.G, ts), engine.AskDone.Msg())
		}}
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		ts := monstersAndPlayers(c.G)
		for i, x := range a {
			if x < 0 || x >= len(ts) || i >= c.Num(engine.NumText, most) {
				return
			}
			t := engine.Target{Object: ts[x].Object}
			if ts[x].Kind == engine.TargetPlayer {
				t = engine.Target{Player: ts[x].Player, IsPlayer: true}
			}
			c.G.DealDamageTo(t, c.Num(engine.NumDamage, n), c.Controller, c.Source)
			ts = append(ts[:x:x], ts[x+1:]...)
		}
	}, qs...), engine.Number{Kind: engine.NumText, Value: most}, engine.Number{Kind: engine.NumDamage, Value: n})
}

// firstTime marks a bonus soul's "the first time" ability as used; a
// mark, no counter of the card (19.270).
var firstTime = engine.Mark("first time")

// counterOnBonusSoul puts a counter on this bonus soul.
var counterOnBonusSoul = engine.EffectFunc(func(c *engine.Ctx) { c.G.AddCountersTo(c.Source, 1) })

// sixthCounterGivesSoul: when the 6th counter is put on this, the
// active player gains this soul.
var sixthCounterGivesSoul = engine.Ability{
	Kind:    engine.Triggered,
	Text:    "When the 6th counter is put on this, the active player gains this soul.",
	Trigger: whenCounterReaches(6),
	Effects: []engine.Effect{engine.EffectFunc(func(c *engine.Ctx) { c.G.GainBonusSoul(c.Source, c.G.Turn.Active) })},
}

// fewestGetsThis: the active player chooses a player with the fewest of
// count, or tied; that player gains this bonus soul. It happens once,
// gained or not (S-YUG: Soul of Envy).
func fewestGetsThis(count func(g *engine.Game, p engine.PlayerID) int) engine.Effect {
	fewest := func(g *engine.Game) []engine.PlayerID {
		low := 1 << 30
		for _, pl := range g.Players {
			low = min(low, count(g, pl.ID))
		}
		var out []engine.PlayerID
		for _, p := range g.TurnOrderFrom(g.Turn.Active) {
			if count(g, p) == low {
				out = append(out, p)
			}
		}
		return out
	}
	return engine.Ask(func(c *engine.Ctx, a []int) {
		if c.G.Object(c.Source).CountersOf(firstTime) > 0 {
			return
		}
		c.G.AddNamedCounters(c.Source, firstTime, 1)
		if ps := fewest(c.G); a[0] >= 0 && a[0] < len(ps) {
			c.G.GainBonusSoul(c.Source, ps[a[0]])
		}
	}, engine.Question{
		Text:    askWhoGainsThe,
		Player:  func(c *engine.Ctx, _ []int) engine.PlayerID { return c.G.Turn.Active },
		Options: func(c *engine.Ctx, _ []int) []engine.Msg { return playerLabels(c.G, fewest(c.G)) },
	})
}
