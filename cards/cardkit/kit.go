// Package cardkit holds pieces many cards share, in every set.
package cardkit

import (
	"slices"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// Shared questions and options of many cards (ADR 021, item 5.5); their
// words are in frontend/src/locales/en.json.
var (
	AskDiscardWhich            = engine.NewKey("ask.discard_which")
	AskPutBottom               = engine.NewKey("ask.put_bottom")
	AskKeepOnTop               = engine.NewKey("ask.keep_on_top")   // card: the top card
	AskPutOnBottom             = engine.NewKey("ask.put_on_bottom") // card: the top card
	AskPutInDiscard            = engine.NewKey("ask.put_into_discard")
	AskOneOnTop                = engine.NewKey("ask.one_on_top")
	AskPutBack                 = engine.NewKey("ask.put_back")
	AskChangeRollBy            = engine.NewKey("ask.change_roll_by")
	AskDamageMonster           = engine.NewKey("ask.damage_monster")
	AskDamagePlayer            = engine.NewKey("ask.damage_player")
	AskRechargeItem            = engine.NewKey("ask.recharge_item")
	AskGiveThis                = engine.NewKey("ask.give_this")
	AskGainGuppy               = engine.NewKey("ask.gain_guppy")
	AskKillPlayer              = engine.NewKey("ask.kill_player")
	AskWhoDiscards             = engine.NewKey("ask.who_discards")
	AskDamageTo                = engine.NewKey("ask.damage_to")
	AskKillMonster             = engine.NewKey("ask.kill_monster")
	AskLookTop                 = engine.NewKey("ask.look_top")
	AskPutIntoDiscard          = engine.NewKey("ask.put_it_into_discard")
	AskChooseAnotherPlayer     = engine.NewKey("ask.choose_another_player")
	AskChooseOne               = engine.NewKey("ask.choose_one")
	AskDealNDamageTo           = engine.NewKey("ask.deal_n_damage_to")
	AskDestroyWhichOfYourSouls = engine.NewKey("ask.destroy_which_of_your_souls")
	AskDestroyWhichSoul        = engine.NewKey("ask.destroy_which_soul")
	AskGiveWhichLootCard       = engine.NewKey("ask.give_which_loot_card")
	AskLookAtWhichDeck         = engine.NewKey("ask.look_at_which_deck")
	AskLookAtWhoseHand         = engine.NewKey("ask.look_at_whose_hand")
	AskPutItInWhichMonster     = engine.NewKey("ask.put_it_in_which_monster")
	AskPutWhichCardOnTop       = engine.NewKey("ask.put_which_card_on_top")
	AskPutWhichIntoDiscard     = engine.NewKey("ask.put_which_into_discard")
	AskRechargeWhichItem       = engine.NewKey("ask.recharge_which_item")
	AskRerollWhichItem         = engine.NewKey("ask.reroll_which_item")
	AskStealWhichCard          = engine.NewKey("ask.steal_which_card")
	AskStealWhichItem          = engine.NewKey("ask.steal_which_item")
	AskWhichCard               = engine.NewKey("ask.which_card")
	AskWhichMonsterSlot        = engine.NewKey("ask.which_monster_slot")
	AskWhichNumber             = engine.NewKey("ask.which_number")
	AskDontSwap                = engine.NewKey("ask.dont_swap")
	AskPlusOne                 = engine.NewKey("ask.plus_one")
	AskMinusOne                = engine.NewKey("ask.minus_one")
	// WhenFirstAttackRoll is the When of "for your first attack roll".
	WhenFirstAttackRoll = engine.NewKey("ask.when.first_attack_roll")
)

// The line of DamageAnotherThanEvent before 32.13, with no {n}: match
// records still show it.
var _ = engine.NewKey("ask.deal_1_damage_to")

// ExtraLoot is every Base Game character's ↷ ability. It can be used on
// any player's turn, in response to anything. "an additional" prints no
// number (ADR 046).
var ExtraLoot = engine.Ability{
	Kind:    engine.Activated,
	Text:    "↷: Play an additional loot card this turn.",
	Costs:   []engine.Cost{engine.Tap()},
	Effects: []engine.Effect{engine.Unprinted(engine.AddLootPlays(1))},
}

// RechargeAtEndOfTurn is "At the end of your turn, recharge this".
var RechargeAtEndOfTurn = engine.Ability{
	Kind:    engine.Triggered,
	Text:    "At the end of your turn, recharge this.",
	Trigger: engine.AtEndOfYourTurn(),
	Effects: []engine.Effect{engine.RechargeSelf()},
}

// DiscardOne is "discard a loot card" for the controller: "a" prints
// no number. A printed "Discard 1 loot card" is DiscardLoot(1), whose 1
// Magic Marker may change.
var DiscardOne = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] >= 0 {
		c.G.DiscardFromHand(c.Controller, c.HandCard(a[0]))
	}
}, engine.HandQuestion(AskDiscardWhich))

// DiscardLoot is "discard n loot cards" for the controller, picked one
// at a time. n is printed: it reads through markers (PickQuestions).
func DiscardLoot(n int) engine.Effect {
	return engine.Numbered(discardLoot(n, func(c *engine.Ctx) int { return c.Num(engine.NumText, n) }), engine.Number{Kind: engine.NumText, Value: n})
}

// DiscardX is "discard x loot cards" where x is no printed number, e.g.
// "where x is the number of souls you control": no marker changes it.
func DiscardX(x int) engine.Effect {
	return discardLoot(x, func(*engine.Ctx) int { return x })
}

// discardLoot is the Ask of DiscardLoot and DiscardX: count(c) cards.
func discardLoot(n int, count func(c *engine.Ctx) int) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		left := c.G.Players[c.Controller].Hand
		for _, id := range Picked(left, a) {
			c.G.DiscardFromHand(c.Controller, id)
		}
	}, PickQuestions(n, count, engine.Question{Text: AskDiscardWhich}, HandLeft)...)
}

// PickQuestions ask for cards one at a time: q once for each card. n is
// the count as printed; count(c) is the count now, e.g. n read through
// markers. There is a question for each card it may come to (up to 6);
// one past count(c) has no options, so it is never asked. left(c, a)
// lists the cards left to pick after the answers a (LeftAfter).
func PickQuestions(n int, count func(c *engine.Ctx) int, q engine.Question, left func(c *engine.Ctx, a []int) []engine.ObjectID) []engine.Question {
	qs := make([]engine.Question, max(n, 6))
	for i := range qs {
		qs[i] = q
		qs[i].Options = func(c *engine.Ctx, a []int) []engine.Msg {
			if i >= count(c) {
				return nil
			}
			return c.G.Labels(left(c, a))
		}
	}
	return qs
}

// LeftAfter is ids without the ones picked one at a time: each answer
// is an index into what is left after the answers before it. An answer
// that picked none (-1) ends the picks: nothing is left to pick.
func LeftAfter(ids []engine.ObjectID, picks []int) []engine.ObjectID {
	left := slices.Clone(ids)
	for _, i := range picks {
		if i < 0 || i >= len(left) {
			return nil
		}
		left = slices.Delete(left, i, i+1)
	}
	return left
}

// Picked lists the cards of ids the answers picked one at a time, as
// LeftAfter reads them, in the order picked.
func Picked(ids []engine.ObjectID, picks []int) []engine.ObjectID {
	left := slices.Clone(ids)
	var out []engine.ObjectID
	for _, i := range picks {
		if i < 0 || i >= len(left) {
			break
		}
		out = append(out, left[i])
		left = slices.Delete(left, i, i+1)
	}
	return out
}

// HandLeft is the controller's hand without the cards the answers a
// picked (LeftAfter).
func HandLeft(c *engine.Ctx, a []int) []engine.ObjectID {
	return LeftAfter(c.G.Players[c.Controller].Hand, a)
}

// DiscardHandThenLoot is "discard your hand, then loot n"; Loot reads
// n through markers.
func DiscardHandThenLoot(n int) engine.Effect {
	return Listing(engine.EffectFunc(func(c *engine.Ctx) {
		for _, id := range slices.Clone(c.G.Players[c.Controller].Hand) {
			c.G.DiscardFromHand(c.Controller, id)
		}
		c.Do(engine.Loot(n))
	}), engine.Loot(n))
}

// NumbersIn lists the printed numbers of effects, as CardNumbers finds
// them in an ability's effects.
func NumbersIn(effects ...engine.Effect) []engine.Number {
	return engine.CardNumbers(engine.CardDef{Abilities: []engine.Ability{{Effects: effects}}})
}

// Listing is e listing the printed numbers of the effects it runs in
// its closure (NumbersIn); e is an Ask or an EffectFunc
// (engine.Numbered). With no numbers it is e itself.
func Listing(e engine.Effect, effects ...engine.Effect) engine.Effect {
	ns := NumbersIn(effects...)
	if len(ns) == 0 {
		return e
	}
	return engine.Numbered(e, ns...)
}

// UnprintedStatic is s whose amount the card writes in words ("an
// additional time"): its amount becomes a Value func, which has no
// number Magic Marker may change (ADR 046 item 4).
func UnprintedStatic(s engine.Static) engine.Static {
	n := s.Amount
	s.Value = func(*engine.Game, engine.ObjectID) int { return n }
	return s
}

// Additional is "you may … an additional time" as a static: YouHave(s,
// 1) whose 1 the card writes in words (UnprintedStatic).
func Additional(s engine.Stat) engine.Static {
	return UnprintedStatic(engine.YouHave(s, 1))
}

// DamageEqualToRoll deals damage equal to the roll to target 0. It
// prints no number (engine.EqualToRoll).
func DamageEqualToRoll() engine.RollTable {
	return engine.EqualToRoll(func(r int) []engine.Effect { return []engine.Effect{engine.DealDamage(r, 0)} })
}

// EndYourTurn is "If it's your turn, cancel everything that hasn't
// resolved and end it".
var EndYourTurn = engine.EffectFunc(func(c *engine.Ctx) {
	if c.Controller == c.G.Turn.Active {
		c.G.EndTurnNow()
	}
})

// LookMayBottom is "look at the top card of the deck. You may put it on
// the bottom".
func LookMayBottom(d engine.DeckKind) engine.Effect {
	return engine.Ask(func(c *engine.Ctx, a []int) {
		top := c.G.DeckTop(d, 1)
		if len(top) == 0 {
			return
		}
		c.G.LookAt(c.Controller, top...)
		c.G.KeepOrBottom(c.Controller, d, top[0], a[0] == 1)
	}, engine.Question{
		Text:    AskPutBottom,
		Subject: func(c *engine.Ctx, _ []int) engine.ObjectID { return c.G.DeckTop(d, 1)[0] },
		Peek:    true,
		Options: func(c *engine.Ctx, _ []int) []engine.Msg {
			top := c.G.DeckTop(d, 1)
			if len(top) == 0 {
				return nil
			}
			return KeepOrBottom(c.G.Object(top[0]).Card)
		},
	})
}

// OneOnTop is "Look at the top 5 cards of the deck. Put 1 on top and the
// rest on the bottom". The rest go in random order (Q-22). The 5 and the
// 1 read through markers (ADR 046): a "Put 2" asks again among the cards
// left, and the first card picked ends on top.
func OneOnTop(d engine.DeckKind) engine.Effect {
	top5 := func(c *engine.Ctx) []engine.ObjectID { return c.G.DeckTop(d, c.Num(engine.NumText, 5)) }
	left := func(c *engine.Ctx, a []int) []engine.ObjectID { return LeftAfter(top5(c), a) }
	qs := PickQuestions(1, func(c *engine.Ctx) int { return c.Num(engine.NumText, 1) }, engine.Question{Text: AskOneOnTop, Looks: left}, left)
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		top := top5(c)
		c.G.LookAt(c.Controller, top...)
		picked := Picked(top, a)
		if len(picked) == 0 {
			return
		}
		c.G.ToBottomRandom(d, LeftAfter(top, a[:len(picked)]))
		if len(picked) > 1 {
			c.G.SetDeckTop(d, picked)
		}
	}, qs...), engine.Number{Kind: engine.NumText, Value: 5}, engine.Number{Kind: engine.NumText, Value: 1})
}

// KeepOrBottom are the options "keep it on top" and "put it on the
// bottom" for a deck's top card.
func KeepOrBottom(card engine.CardRef) []engine.Msg {
	return []engine.Msg{AskKeepOnTop.Msg(engine.CardArg("card", card)), AskPutOnBottom.Msg(engine.CardArg("card", card))}
}

// DieFaces are the options 1 to 6, as dice values (18.27).
func DieFaces(*engine.Ctx, []int) []engine.Msg {
	out := make([]engine.Msg, 6)
	for i := range out {
		out[i] = engine.DiceOption(i + 1)
	}
	return out
}

// YesNo are the options "yes" and "no".
func YesNo(*engine.Ctx, []int) []engine.Msg { return engine.Options(engine.AskYes, engine.AskNo) }

// May asks "yes or no" and runs the effects on yes: "you may …". It
// lists the printed numbers of the effects (Listing).
func May(question engine.Key, effects ...engine.Effect) engine.Effect {
	return MayArgs(question, nil, effects...)
}

// MayArgs is May whose question has values: args, when not nil. A
// question that names a printed number passes it as it reads now
// (NumArg, 32.13): "Loot {n}, then discard a loot card?".
func MayArgs(question engine.Key, args func(c *engine.Ctx, a []int) []engine.Arg, effects ...engine.Effect) engine.Effect {
	return Listing(engine.Ask(func(c *engine.Ctx, a []int) {
		if a[0] == 0 {
			c.Do(effects...)
		}
	}, engine.Question{Text: question, Options: YesNo, Args: args}), effects...)
}

// NumArg is a question's value {n}: the printed number n of kind k as
// it reads now (c.Num, ADR 046 item 14).
func NumArg(k engine.NumberKind, n int) func(c *engine.Ctx, a []int) []engine.Arg {
	return func(c *engine.Ctx, _ []int) []engine.Arg { return []engine.Arg{engine.N("n", c.Num(k, n))} }
}

// PutBackInOrder is "look at the top n cards of the deck. Put them back in
// any order." One order question puts them back, top first (19.16).
func PutBackInOrder(d engine.DeckKind, n int) engine.Effect {
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, _ []int) {
		c.G.SetDeckTop(d, c.Order)
	}, engine.Question{
		Text:  AskPutBack,
		Order: func(c *engine.Ctx, _ []int) []engine.ObjectID { return c.G.DeckTop(d, c.Num(engine.NumText, n)) },
	}), engine.Number{Kind: engine.NumText, Value: n})
}

// ChangeRollBy asks how much to change a roll by: "Add up to 2 to a
// roll" is ChangeRollBy(1, 2), "Subtract up to 2" ChangeRollBy(-1, -2).
// The printed number is the largest; a marked "up to 3" offers 1 to 3.
func ChangeRollBy(amounts ...int) engine.Effect {
	top, sign := 0, 1
	for _, n := range amounts {
		if n < 0 {
			sign = -1
		}
		top = max(top, sign*n)
	}
	options := func(c *engine.Ctx) []int {
		m := c.Num(engine.NumText, top)
		if m == top {
			return amounts
		}
		out := make([]int, m)
		for i := range out {
			out[i] = sign * (i + 1)
		}
		return out
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		opts := options(c)
		if a[0] < 0 || a[0] >= len(opts) {
			return
		}
		if it, ok := c.G.StackItemByID(c.Targets[0].StackID); ok {
			c.G.SetRoll(it.ID, it.Roll+opts[a[0]], c.Source)
		}
	}, engine.Question{Text: AskChangeRollBy, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		var out []engine.Msg
		for _, n := range options(c) {
			out = append(out, engine.NumberOption(n))
		}
		return out
	}}), engine.Number{Kind: engine.NumText, Value: top})
}

// EndOfTurnIf triggers at the end of your turn when cond holds.
func EndOfTurnIf(cond func(g *engine.Game, p engine.PlayerID) bool) engine.Trigger {
	return engine.Trigger{On: engine.EvEndOfTurn, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		p := g.Object(self).Controller
		return e.Player == p && cond(g, p)
	}}
}

// FirstAttackRollATK is "You have +1 ATK for your first attack roll each turn".
var FirstAttackRollATK = engine.Static{
	Stat:   engine.StatPlayerATK,
	Amount: 1,
	When:   WhenFirstAttackRoll,
	Applies: func(g *engine.Game, self engine.ObjectID, p engine.PlayerID, _ engine.ObjectID) bool {
		return g.Object(self).Controller == p && p == g.Turn.Active && g.Attack.On && g.Turn.AttackRolls == 1
	},
}

// MonstersInPlay lists the monsters in play: on top of the monster,
// final boss and minion slots (ADR 028, R-CHAL-03, R-CHAL-07).
func MonstersInPlay(g *engine.Game) []engine.ObjectID { return g.MonstersInPlay() }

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

// RechargeAnItem is "you may recharge an item", picked on resolution; the
// last option declines. Only engine.Rechargeable items are offered
// (19.145).
var RechargeAnItem = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := RechargeableItems(c.G, engine.NoPlayer); a[0] >= 0 && a[0] < len(ids) {
		c.G.Recharge(ids[a[0]])
	}
}, engine.Question{Text: AskRechargeItem, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return append(c.G.Labels(RechargeableItems(c.G, engine.NoPlayer)), engine.AskNone.Msg())
}})

// RechargeableItems lists the engine.Rechargeable items player p
// controls, or every player's with NoPlayer, in seat order (19.146).
func RechargeableItems(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	return itemsWhere(g, p, engine.Rechargeable)
}

// DeactivatableItems lists the engine.Deactivatable items player p
// controls, or every player's with NoPlayer, in seat order (19.146).
func DeactivatableItems(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	return itemsWhere(g, p, engine.Deactivatable)
}

func itemsWhere(g *engine.Game, p engine.PlayerID, ok func(*engine.Game, engine.ObjectID) bool) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range AllItems(g) {
		if ok(g, id) && (p == engine.NoPlayer || g.Object(id).Controller == p) {
			out = append(out, id)
		}
	}
	return out
}

// AllItems lists every item players control, in seat order.
func AllItems(g *engine.Game) []engine.ObjectID {
	var out []engine.ObjectID
	for _, pl := range g.Players {
		for _, id := range pl.InPlay {
			if g.Object(id).Role == engine.RoleItem {
				out = append(out, id)
			}
		}
	}
	return out
}

// OnYourAttackRollOf triggers when the controller's attack roll
// resolves as n.
func OnYourAttackRollOf(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Amount == g.Num(self, engine.NumRoll, n) && e.Text == "attack" && e.Player == g.Object(self).Controller
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// WhenYouDealCombatDamage triggers when the controller's attack damages
// a monster.
func WhenYouDealCombatDamage() engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Text == "combat" && e.Object != 0 && g.Turn.Active == g.Object(self).Controller
	}}
}

// GiveThisAway is "give this to another player" (the haunts).
var GiveThisAway = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] >= 0 {
		c.G.GainControl(OtherPlayers(c)[a[0]], c.Source)
	}
}, engine.Question{Text: AskGiveThis, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return PlayerLabels(c.G, OtherPlayers(c))
}})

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

// SearchGuppy is "Search the treasure deck for a Guppy item, gain it, then
// shuffle the treasure deck".
var SearchGuppy = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := guppiesInDeck(c.G); a[0] >= 0 && a[0] < len(ids) {
		c.G.TakeFromDeck(engine.TreasureDeck, ids[a[0]], c.Controller)
	}
	c.G.ShuffleDeck(engine.TreasureDeck)
}, engine.Question{Text: AskGainGuppy, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return c.G.Labels(guppiesInDeck(c.G))
}})

func guppiesInDeck(g *engine.Game) []engine.ObjectID {
	var out []engine.ObjectID
	for _, id := range g.Decks[engine.TreasureDeck] {
		if g.Def(id).Guppy {
			out = append(out, id)
		}
	}
	return out
}

// PickAPlayer asks the controller for a living player.
func PickAPlayer(text engine.Key) engine.Question {
	return engine.Question{Text: text, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
		return PlayerLabels(c.G, LivingPlayers(c.G, engine.NoPlayer))
	}}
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

// ForcedDiscardQuestions is the controller picks a player, who then picks
// n cards from their hand, one at a time. n reads through markers
// (PickQuestions). ForcedDiscardOf lists the number.
func ForcedDiscardQuestions(n int) []engine.Question {
	return append([]engine.Question{PickAPlayer(AskWhoDiscards)}, PickQuestions(n, func(c *engine.Ctx) int { return c.Num(engine.NumText, n) }, engine.Question{
		Text:   AskDiscardWhich,
		Player: func(c *engine.Ctx, a []int) engine.PlayerID { return LivingPlayers(c.G, engine.NoPlayer)[a[0]] },
	}, forcedLeft)...)
}

// forcedLeft is the chosen player's hand without the cards picked so far.
func forcedLeft(c *engine.Ctx, a []int) []engine.ObjectID {
	if a[0] < 0 {
		return nil
	}
	return LeftAfter(c.G.Players[LivingPlayers(c.G, engine.NoPlayer)[a[0]]].Hand, a[1:])
}

// ForcedDiscard discards the cards picked by ForcedDiscardQuestions.
func ForcedDiscard(n int) func(c *engine.Ctx, a []int) {
	return func(c *engine.Ctx, a []int) {
		if a[0] < 0 {
			return
		}
		p := LivingPlayers(c.G, engine.NoPlayer)[a[0]]
		for _, id := range Picked(c.G.Players[p].Hand, a[1:min(c.Num(engine.NumText, n)+1, len(a))]) {
			c.G.DiscardFromHand(p, id)
		}
	}
}

// ForcedDiscardOf is "force a player to discard n loot cards":
// ForcedDiscard and ForcedDiscardQuestions in one Ask that lists n.
func ForcedDiscardOf(n int) engine.Effect {
	return engine.Numbered(engine.Ask(ForcedDiscard(n), ForcedDiscardQuestions(n)...), engine.Number{Kind: engine.NumText, Value: n})
}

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

// AttackRollOnThis triggers when the attacking player's attack roll
// against this monster resolves as n.
func AttackRollOnThis(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Amount == g.Num(self, engine.NumRoll, n) && e.Text == "attack" && g.Attack.Target == self
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// PlayerRollOf triggers when a player's roll resolves as n.
func PlayerRollOf(n int) engine.Trigger {
	return engine.Trigger{On: engine.EvRollResolved, Match: func(g *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Amount == g.Num(self, engine.NumRoll, n) && e.Player != engine.NoPlayer
	}, Numbers: []engine.Number{{Kind: engine.NumRoll, Value: n}}}
}

// WhenThisTakesDamage triggers when this monster takes damage; combat
// only, if set.
func WhenThisTakesDamage(combat bool) engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Object == self && (!combat || e.Text == "combat")
	}}
}

// WhenThisDealsDamage triggers when this monster damages a player;
// combat only, if set. c.EventPlayer is the player.
func WhenThisDealsDamage(combat bool) engine.Trigger {
	return engine.Trigger{On: engine.EvDamaged, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Source == self && e.Player != engine.NoPlayer && (!combat || e.Text == "combat")
	}}
}

// ForRoller runs effects as if the event's player controlled them: "they
// gain 1¢" on a monster card. It lists the printed numbers of the
// effects (Listing); they read through the markers of this card.
func ForRoller(effects ...engine.Effect) engine.Effect {
	return Listing(engine.EffectFunc(func(c *engine.Ctx) {
		if c.EventPlayer == engine.NoPlayer {
			return
		}
		them := *c
		them.Controller = c.EventPlayer
		them.Do(effects...)
	}), effects...)
}

// RollerDiscards is "they discard a loot card".
var RollerDiscards = ForRoller(DiscardOne)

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
// living players.
func targetsButEvent(c *engine.Ctx) []engine.Target {
	var out []engine.Target
	for _, id := range MonstersInPlay(c.G) {
		if id != c.EventObject {
			out = append(out, engine.Target{Object: id})
		}
	}
	for _, p := range LivingPlayers(c.G, engine.NoPlayer) {
		out = append(out, engine.Target{Player: p, IsPlayer: true})
	}
	return out
}

// EachMonsterGains gives each monster +1 of a stat till end of turn.
func EachMonsterGains(stat engine.Stat) engine.Effect {
	num := engine.Number{Kind: engine.NumStat, Value: 1, Stat: stat}
	return engine.Numbered(engine.EffectFunc(func(c *engine.Ctx) {
		n := c.G.NumberNow(c.Source, num)
		for _, id := range MonstersInPlay(c.G) {
			c.G.Boosts = append(c.G.Boosts, engine.Boost{Source: c.Source, Stat: stat, Player: engine.NoPlayer, Object: id, Amount: n})
		}
	}), num)
}

// GuppyItems counts the Guppy items p controls; a gained -Guppy-
// counts too (S-DCR #58).
func GuppyItems(g *engine.Game, p engine.PlayerID) int {
	n := 0
	for _, id := range g.Players[p].InPlay {
		if g.Object(id).Role == engine.RoleItem && g.Guppy(id) {
			n++
		}
	}
	return n
}

// KillAMonster is "Kill a monster", picked on resolution.
var KillAMonster = engine.Ask(func(c *engine.Ctx, a []int) {
	if ids := MonstersInPlay(c.G); a[0] >= 0 && a[0] < len(ids) {
		c.G.KillObject(ids[a[0]])
	}
}, engine.Question{Text: AskKillMonster, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
	return c.G.Labels(MonstersInPlay(c.G))
}})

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
	g.Boosts = append(g.Boosts, engine.Boost{Stat: engine.StatUsed, Player: engine.NoPlayer, Object: id, Amount: 1})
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
	g.Boosts = append(g.Boosts, engine.Boost{Stat: engine.StatUsed, Player: engine.NoPlayer, Object: id, Amount: n})
}

// MarkChosenNumber marks n as the number the object's ability chose
// this turn "before a dice is rolled" (Red Candle): a used mark that
// counts only dice thrown after it (ThrowMark, R-DICE-02, 19.291).
func MarkChosenNumber(g *engine.Game, id engine.ObjectID, n int) {
	g.Boosts = append(g.Boosts, engine.Boost{Stat: engine.StatUsed, Player: engine.NoPlayer, Object: id, Amount: n, Since: g.ThrowMark()})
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

// ItemsOf lists the items p controls, or every player's for NoPlayer.
func ItemsOf(g *engine.Game, p engine.PlayerID) []engine.ObjectID {
	var out []engine.ObjectID
	for _, pl := range g.Players {
		if p != engine.NoPlayer && pl.ID != p {
			continue
		}
		for _, id := range pl.InPlay {
			if g.Object(id).Role == engine.RoleItem {
				out = append(out, id)
			}
		}
	}
	return out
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

// WhenYouGainThis triggers when the controller gains this item: from the
// treasure deck, by a purchase, or by a search; not when it is given or
// stolen (R-MECH-35: "When you gain or purchase this").
func WhenYouGainThis() engine.Trigger {
	return engine.Trigger{On: engine.EvGainedItem, Match: func(_ *engine.Game, self engine.ObjectID, e engine.Event) bool {
		return e.Object == self
	}}
}

// WhenAPlayerGainsATreasure triggers when a player gains a treasure: a card
// from the treasure deck, bought from it too; not a shop item (R-CARD-37).
func WhenAPlayerGainsATreasure() engine.Trigger {
	return engine.Trigger{On: engine.EvGainedTreasure, Match: func(_ *engine.Game, _ engine.ObjectID, e engine.Event) bool {
		return e.Text == "" || e.Text == "searched"
	}}
}

// LookMayDiscard is "Look at the top card of a deck. You may put it into
// discard or put it back on top".
var LookMayDiscard = engine.Ask(func(c *engine.Ctx, a []int) {
	if a[0] < 0 {
		return
	}
	d := c.Deck(a[0])
	c.G.LookAt(c.Controller, c.G.DeckTop(d, 1)...)
	if a[1] == 1 {
		c.G.MillTop(d)
	}
}, engine.DeckQuestion(AskLookTop), engine.Question{
	Text: AskPutIntoDiscard,
	Subject: func(c *engine.Ctx, a []int) engine.ObjectID {
		return c.G.DeckTop(c.Deck(a[0]), 1)[0]
	},
	Options: func(c *engine.Ctx, a []int) []engine.Msg {
		if a[0] < 0 || len(c.G.DeckTop(c.Deck(a[0]), 1)) == 0 {
			return nil
		}
		card := engine.CardArg("card", c.G.Object(c.G.DeckTop(c.Deck(a[0]), 1)[0]).Card)
		return []engine.Msg{AskKeepOnTop.Msg(card), AskPutInDiscard.Msg(card)}
	},
})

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
