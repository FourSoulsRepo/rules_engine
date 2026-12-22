package b2

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/cardkit"
)

// Pieces many Base Game cards share; they live in cardkit for every set.
var (
	allItems                = cardkit.AllItems
	attackRollOnThis        = cardkit.AttackRollOnThis
	changeRollBy            = cardkit.ChangeRollBy
	damageAMonster          = cardkit.DamageAMonster
	damageAPlayer           = cardkit.DamageAPlayer
	damageEqualToRoll       = cardkit.DamageEqualToRoll
	discardOne              = cardkit.DiscardOne
	eachMonsterGains        = cardkit.EachMonsterGains
	endOfTurnIf             = cardkit.EndOfTurnIf
	endYourTurn             = cardkit.EndYourTurn
	extraLoot               = cardkit.ExtraLoot
	firstAttackRollATK      = cardkit.FirstAttackRollATK
	forRoller               = cardkit.ForRoller
	forcedDiscardOf         = cardkit.ForcedDiscardOf
	giveThisAway            = cardkit.GiveThisAway
	guppyItems              = cardkit.GuppyItems
	killAMonster            = cardkit.KillAMonster
	killAPlayer             = cardkit.KillAPlayer
	livingPlayers           = cardkit.LivingPlayers
	lookMayBottom           = cardkit.LookMayBottom
	may                     = cardkit.May
	monstersInPlay          = cardkit.MonstersInPlay
	onYourAttackRollOf      = cardkit.OnYourAttackRollOf
	oneOnTop                = cardkit.OneOnTop
	otherPlayers            = cardkit.OtherPlayers
	pickAPlayer             = cardkit.PickAPlayer
	playerLabel             = cardkit.PlayerLabel
	playerRollOf            = cardkit.PlayerRollOf
	putBackInOrder          = cardkit.PutBackInOrder
	rechargeAnItem          = cardkit.RechargeAnItem
	rechargeAtEndOfTurn     = cardkit.RechargeAtEndOfTurn
	rollerDiscards          = cardkit.RollerDiscards
	searchGuppy             = cardkit.SearchGuppy
	whenThisDealsDamage     = cardkit.WhenThisDealsDamage
	whenThisTakesDamage     = cardkit.WhenThisTakesDamage
	whenYouDealCombatDamage = cardkit.WhenYouDealCombatDamage
)

// additional is "you may … an additional time" as a static: YouHave(s,
// 1) whose 1 the card writes in words. A Value func has no printed
// number, so Magic Marker does not offer it (ADR 046 item 4).
func additional(s engine.Stat) engine.Static {
	st := engine.YouHave(s, 1)
	st.Value = func(*engine.Game, engine.ObjectID) int { return 1 }
	return st
}

// anyNumber is "any number of times" as a static's amount; no number is
// printed (ADR 046 item 4).
func anyNumber(*engine.Game, engine.ObjectID) int { return 99 }

// discardLoot is "discard n loot cards": the controller picks them one
// at a time. n reads through markers (ADR 046): a question for each
// card it may come to (up to 6); one past the count has no options and
// is never asked.
func discardLoot(n int) engine.Effect {
	var qs []engine.Question
	for i := range max(n, 6) {
		qs = append(qs, engine.Question{Text: cardkit.AskDiscardWhich, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			if i >= c.Num(engine.NumText, n) {
				return nil
			}
			return c.G.Labels(handLeft(c, a))
		}})
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		left := handLeft(c, nil)
		for _, i := range a {
			if i < 0 || i >= len(left) {
				break
			}
			c.G.DiscardFromHand(c.Controller, left[i])
			left = append(left[:i:i], left[i+1:]...)
		}
	}, qs...), engine.Number{Kind: engine.NumText, Value: n})
}

// handLeft is the controller's hand without the cards a picked.
func handLeft(c *engine.Ctx, a []int) []engine.ObjectID {
	left := append([]engine.ObjectID(nil), c.G.Players[c.Controller].Hand...)
	for _, i := range a {
		if i < 0 || i >= len(left) {
			break
		}
		left = append(left[:i:i], left[i+1:]...)
	}
	return left
}
