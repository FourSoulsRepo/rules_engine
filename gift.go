package rulesengine

// Giving ¢ (ADR 041, R-BARTER-05 to R-BARTER-11): a player holding
// priority offers n¢ to another player, who accepts or declines.

// The options of the receiver's question, in order (ADR 041, item 3.3):
// the response timer and a kicked seat take option 0, so they decline.
const (
	giftDecline = 0
	giftAccept  = 1
)

// maxGiftOffers is how many offers of ¢ one player may make in one turn
// step, accepted or declined (R-BARTER-12, owner 2026-12-23): without
// it, a player could hold the table with offers (EV-04).
const maxGiftOffers = 3

// checkGift says why in, an IntentGive, is not allowed at prompt w.
func (g *Game) checkGift(in Intent, w Prompt) error {
	if !g.Giving {
		return deny("R-BARTER-10", refuseGiveOff.Msg(), "giving ¢ is off in this game")
	}
	if w.Kind != PromptPriority || w.Player != in.Player {
		return deny("R-BARTER-06", g.waitSay(in.Player), "a player offers ¢ only while holding priority")
	}
	if g.Players[in.Player].GiftOffers >= maxGiftOffers {
		return deny("R-BARTER-12", refuseGiveLimit.Msg(N("n", maxGiftOffers)), "at most %d offers of ¢ in one turn step", maxGiftOffers)
	}
	if in.Choice < 0 || in.Choice >= len(g.Players) || PlayerID(in.Choice) == in.Player {
		return deny("R-BARTER-05", refuseGiveOther.Msg(), "offer ¢ to one other player, not seat %d", in.Choice)
	}
	cents := g.Players[in.Player].Cents
	if cents < 1 {
		return deny("R-BARTER-05", refuseGiveNoCents.Msg(), "no ¢ to give")
	}
	if in.Amount < 1 || in.Amount > cents {
		return deny("R-BARTER-05", refuseGiveAmount.Msg(N("n", cents)), "offer from 1 to %d¢, not %d", cents, in.Amount)
	}
	return nil
}

// offerGift asks to, alive or dead, whether they take n¢ from from
// (R-BARTER-07, R-BARTER-09). Nothing else can happen until they answer,
// so from's ¢ stay as they are.
func (g *Game) offerGift(from, to PlayerID, n int) {
	g.Players[from].GiftOffers++ // R-BARTER-12
	g.emit(Event{Kind: EvGiftOffered, Player: from, Amount: n, By: int(to) + 1})
	g.ask(Choice{
		Purpose: ChooseGift, Player: to, Rule: "R-BARTER-07", Owner: from, To: to, Amount: n,
		Question: promptGift.Msg(PlayerArg("player", from), N("n", n)),
	}, giftOptions())
}

// giftOptions are the receiver's options, in their fixed order.
func giftOptions() []Msg {
	out := make([]Msg, 2)
	out[giftDecline], out[giftAccept] = askDecline.Msg(), askAccept.Msg()
	return out
}

// answerGift carries out the receiver's answer i to the offer c: an
// accept gives the ¢ (R-BARTER-11), a decline changes nothing. The giver
// then holds priority again (R-BARTER-08). The passes in a row stay: the
// offer put nothing on the stack. Triggers of the gift (Social Goals) go
// on the stack first, as after any event (R-ABIL-14).
func (g *Game) answerGift(c Choice, i int) {
	if i == giftAccept {
		g.GiveCents(c.Owner, c.Player, c.Amount)
	} else {
		g.emit(Event{Kind: EvGiftDeclined, Player: c.Owner, Amount: c.Amount, By: int(c.Player) + 1})
	}
	if len(g.PendingTriggers) > 0 || len(g.Queue) > 0 {
		g.openWindow(c.Owner)
		return
	}
	g.Waiting = Prompt{Kind: PromptPriority, Player: c.Owner}
}

// newGiftStep starts a turn step: every player may offer ¢ again
// (R-BARTER-12).
func (g *Game) newGiftStep() {
	for i := range g.Players {
		g.Players[i].GiftOffers = 0
	}
}
