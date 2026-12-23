package rulesengine

import (
	"strconv"

	"github.com/FourSoulsRepo/rules_engine/msg"
)

// The message types live in package msg (EV-59); these names keep every
// engine.Msg, engine.Key and engine.CardRef in card code and the game.
type (
	// Key names a line the player reads; see msg.Key.
	Key = msg.Key
	// Msg is a line for the player: a key and its values; see msg.Msg.
	Msg = msg.Msg
	// Arg is one value of a Msg; see msg.Arg.
	Arg = msg.Arg
	// Args are a message's values in order; see msg.Args.
	Args = msg.Args
	// CardValue is a card in a message; see msg.CardValue.
	CardValue = msg.CardValue
	// PlayerValue is a player in a message; see msg.PlayerValue.
	PlayerValue = msg.PlayerValue
	// PlayerID is a seat; seats are in turn order (R-TURN-01).
	PlayerID = msg.PlayerID
	// CardRef names a card version, e.g. "the_d6" or "the_d6@2" (ADR 004).
	CardRef = msg.CardRef
)

// NewKey declares a key; see msg.NewKey.
func NewKey(name string) Key { return msg.NewKey(name) }

// Keys lists every declared key, sorted; see msg.Keys.
func Keys() []Key { return msg.Keys() }

// Declared reports whether k was declared with NewKey.
func Declared(k Key) bool { return msg.Declared(k) }

// N is a number value; n also picks a plural form.
func N(name string, n int) Arg { return msg.N(name, n) }

// Str is a plain string value, shown as it is.
func Str(name, s string) Arg { return msg.Str(name, s) }

// CardArg is a card value.
func CardArg(name string, ref CardRef) Arg { return msg.CardArg(name, ref) }

// PlayerArg is a player value.
func PlayerArg(name string, p PlayerID) Arg { return msg.PlayerArg(name, p) }

// CardOption is an option that is a card.
func CardOption(ref CardRef) Msg { return msg.CardOption(ref) }

// PlayerOption is an option that is a player.
func PlayerOption(p PlayerID) Msg { return msg.PlayerOption(p) }

// NumberOption is an option that is a number.
func NumberOption(n int) Msg { return msg.NumberOption(n) }

// DiceOption is an option that is a dice value (18.27).
func DiceOption(n int) Msg { return msg.DiceOption(n) }

// SlotOption is a monster slot by number (from 1), with its top card if
// it has one.
func SlotOption(n int, top CardRef) Msg { return msg.SlotOption(n, top) }

// Options turns keys into options with no values.
func Options(ks ...Key) []Msg { return msg.Options(ks...) }

// Shared option and question keys (ADR 021, item 5.5); see package msg.
var (
	AskCard               = msg.AskCard
	AskPlayer             = msg.AskPlayer
	AskNumber             = msg.AskNumber
	AskDice               = msg.AskDice
	AskYes                = msg.AskYes
	AskNo                 = msg.AskNo
	AskNone               = msg.AskNone
	AskDone               = msg.AskDone
	AskCancel             = msg.AskCancel
	AskKeep               = msg.AskKeep
	AskCounterRemove      = msg.AskCounterRemove
	AskCounterRemoveNamed = msg.AskCounterRemoveNamed
	AskSlot               = msg.AskSlot
	AskSlotCard           = msg.AskSlotCard
	AskAbility            = msg.AskAbility
	AskWords              = msg.AskWords
)

// The pile keys need DeckKind, so they stay here.
var (
	// The decks by kind, e.g. "treasure deck"; see DeckOption.
	askDecks = [deckCount]Key{
		NewKey("ask.deck.treasure"), NewKey("ask.deck.loot"),
		NewKey("ask.deck.monster"), NewKey("ask.deck.room"),
	}
	// The discard piles by kind, e.g. "loot discard"; see DiscardOption.
	askDiscards = [deckCount]Key{
		NewKey("ask.discard.treasure"), NewKey("ask.discard.loot"),
		NewKey("ask.discard.monster"), NewKey("ask.discard.room"),
	}
)

// DeckOption is a deck: "treasure deck".
func DeckOption(d DeckKind) Msg { return askDecks[d].Msg() }

// DiscardOption is a discard pile: "loot discard".
func DiscardOption(d DeckKind) Msg { return askDiscards[d].Msg() }

// Plain is how tests and situation payloads name an option of a choose
// prompt, with no language: a card option is its ref ("bomb"), a
// player option "player 2 (cain)", a number option its digits, a
// card's own words (a "choose one-" option) the words, an ability
// "card: words"; any other line
// is its key, then each value ("ask.slot_card 1 fly").
func (g *Game) Plain(m Msg) string {
	return msg.PlainWith(m, func(p PlayerID) string {
		if p < 0 || int(p) >= len(g.Players) {
			return "player " + strconv.Itoa(int(p)+1)
		}
		return "player " + strconv.Itoa(int(p)+1) + " (" + string(g.Object(g.Players[p].Character).Card) + ")"
	})
}

// PlainOptions are the options of the open prompt in their plain form.
func (g *Game) PlainOptions() []string {
	out := make([]string, len(g.Waiting.Options))
	for i, o := range g.Waiting.Options {
		out[i] = g.Plain(o)
	}
	return out
}

// OptionIndex is the first option of the open prompt whose plain form
// is label, or -1.
func (g *Game) OptionIndex(label string) int {
	for i, o := range g.Waiting.Options {
		if g.Plain(o) == label {
			return i
		}
	}
	return -1
}
