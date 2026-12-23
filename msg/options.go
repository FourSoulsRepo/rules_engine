package msg

// Shared option and question keys (ADR 021, item 5.5).
var (
	AskCard   = NewKey("ask.card")   // an option that is a card: {card}
	AskPlayer = NewKey("ask.player") // an option that is a player: {player}
	AskNumber = NewKey("ask.number") // an option that is a number: {n}
	AskDice   = NewKey("ask.dice")   // an option that is a dice value, 1 to 6: {n} (18.27)
	AskYes    = NewKey("ask.yes")
	AskNo     = NewKey("ask.no")
	AskNone   = NewKey("ask.none")
	AskDone   = NewKey("ask.done")
	AskCancel = NewKey("ask.cancel")
	AskKeep   = NewKey("ask.keep")
	// AskCounterRemove removes a general counter; AskCounterRemoveNamed
	// one of a kind: {name}, the kind's code, e.g. gold.
	AskCounterRemove      = NewKey("ask.counter.remove")
	AskCounterRemoveNamed = NewKey("ask.counter.remove_named")
	// AskSlot is a monster slot by number: {n}; AskSlotCard with its
	// top card: {n}, {card}.
	AskSlot     = NewKey("ask.slot")
	AskSlotCard = NewKey("ask.slot_card")
	// AskAbility is an ability by its card and words: {card}, {text}.
	AskAbility = NewKey("ask.ability")
	// AskWords is a card's own words, e.g. a "choose one-" option: {text}.
	AskWords = NewKey("ask.words")
)

// CardOption is an option that is a card.
func CardOption(ref CardRef) Msg { return AskCard.Msg(CardArg("card", ref)) }

// PlayerOption is an option that is a player.
func PlayerOption(p PlayerID) Msg { return AskPlayer.Msg(PlayerArg("player", p)) }

// NumberOption is an option that is a number.
func NumberOption(n int) Msg { return AskNumber.Msg(N("n", n)) }

// DiceOption is an option that is a dice value: the client draws it as
// a die (18.27). An amount stays a NumberOption.
func DiceOption(n int) Msg { return AskDice.Msg(N("n", n)) }

// SlotOption is a monster slot by number (from 1), with its top card if
// it has one.
func SlotOption(n int, top CardRef) Msg {
	if top == "" {
		return AskSlot.Msg(N("n", n))
	}
	return AskSlotCard.Msg(N("n", n), CardArg("card", top))
}

// Options turns keys into options with no values.
func Options(ks ...Key) []Msg {
	out := make([]Msg, len(ks))
	for i, k := range ks {
		out[i] = k.Msg()
	}
	return out
}
