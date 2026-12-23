package challenge_test

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// R-KRAMPUS-10, Q-40 (Normal): a present a player gained is that
// player's item; the present stays given. When the item is destroyed
// it goes to the treasure discard (R-MECH-23), so the view shows the
// present given, by its gainer, not face up and waiting (19.302).
func TestGainedPresentStaysGivenOnceDestroyed(t *testing.T) {
	tb := krampus(t, engine.DifficultyNormal, engine.SituationPlayer{Souls: souls(3)}, engine.SituationPlayer{Souls: souls(1)})
	isaac, cain := player(tb, 0), player(tb, 1)
	boost(tb, 0, 5)
	tb.G.ForceRolls(6)
	tb.RevealFromDeck("mixed_bag", keepMixedBag[0], keepMixedBag[1], keepMixedBag[2], cain, isaac, isaac, cain)
	const treasure = 2 // ¢, loot, treasure, soul (R-KRAMPUS-05)
	item := tb.G.Challenge.Presents[treasure].Object
	if tb.G.PresentToGive(engine.PresentTreasure) != 0 || tb.G.Object(item).Controller != 0 {
		t.Fatalf("the treasure present is not Isaac's item: %+v", tb.G.Object(item))
	}
	if !tb.G.DestroyObject(0, item) {
		t.Fatal("the gained present was not destroyed")
	}
	tb.Settle()
	v := tb.G.View(engine.Viewer{Kind: engine.ViewSpectator}).Challenge.Presents[treasure]
	if !v.Flipped || v.Destroyed || v.Player != 0 {
		t.Errorf("view %+v: want given by Isaac", v)
	}
	check(t, tb.G)
}
