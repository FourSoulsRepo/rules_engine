package challenge_test

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// Magic Marker's choices reach no rule card yet (the card lists only
// cards in play), so these mark the rule card's number directly: its
// code reads the number through the markers (ADR 046 item 5).

// What's in the Box? (Normal): "Put the top 3 cards of the monster deck
// in minion slots"; with its 3 marked to a 2, two minions come, the
// top card first (R-KRAMPUS-08, R-ABIL-39).
func TestMarkedWhatsInTheBoxBringsTwoMinions(t *testing.T) {
	tb := krampus(t, engine.DifficultyNormal, engine.SituationPlayer{}, engine.SituationPlayer{})
	tb.G.MarkNumber(tb.G.Challenge.Card, engine.Number{Kind: engine.NumText, Value: 3}, -1)
	tb.G.PutOnDeck(engine.MonsterDeck, "pooter", "dip", "squirt")
	tb.G.AddPresentCounters(engine.PresentCents, -20, engine.NoPlayer)
	tb.G.Run()
	tb.Settle()
	if got := minionCards(tb.G); !slices.Equal(got, []engine.CardRef{"squirt", "dip"}) {
		t.Errorf("minions %v, want squirt and dip", got)
	}
	check(t, tb.G)
}

// Happy Holidays! (Normal): "The first time there are 5 or more souls";
// with its 5 marked to a 4, the fourth soul flips the presents; no
// forgo: ¢, loot and the soul are kept (R-KRAMPUS-10, R-ABIL-39).
func TestMarkedHappyHolidaysAtFourSouls(t *testing.T) {
	tb := krampus(t, engine.DifficultyNormal, engine.SituationPlayer{Souls: souls(2)}, engine.SituationPlayer{Souls: souls(1)})
	tb.G.MarkNumber(tb.G.Challenge.Card, engine.Number{Kind: engine.NumText, Value: 5}, -1)
	boost(tb, 0, 5)
	tb.G.ForceRolls(6)
	isaac := player(tb, 0)
	tb.RevealFromDeck("mixed_bag", keepMixedBag[0], keepMixedBag[1], keepMixedBag[2], isaac, isaac, isaac, isaac)
	if !tb.G.Challenge.Holidays {
		t.Fatalf("no Happy Holidays! at %d souls", tb.G.SoulsInPlay())
	}
	check(t, tb.G)
}
