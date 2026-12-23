package cardkit

import (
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
