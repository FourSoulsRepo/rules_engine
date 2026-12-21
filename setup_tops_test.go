package rulesengine

import (
	"testing"
)

// TestSetupTops: Setup.Tops puts cards on top of their decks after the
// shuffle and before the slots fill (ADR 043, Decision 3.1), and a copy
// the deck holds moves up, so no card gains a copy. Setup.Rolls fixes
// the first-player roll's dice too (Decision 3.2).
func TestSetupTops(t *testing.T) {
	for seed := range uint64(10) {
		g, _, err := NewGame(Setup{
			Seed: seed, Players: 2, Sets: []CardSet{testSet},
			Tops:  map[string][]CardRef{"monster": {"dummy", "boss", "gaper"}},
			Rolls: []int{5, 2},
		})
		if err != nil {
			t.Fatal(err)
		}
		// Slots fill from the top, slot 0 first (R-SETUP-05).
		for i, want := range []CardRef{"dummy", "boss"} {
			if got := g.Object(g.Monsters[i].Cards[0]).Card; got != want {
				t.Fatalf("seed %d: monster slot %d is %s, want %s", seed, i, got, want)
			}
		}
		deck := g.Decks[MonsterDeck]
		if got := g.Object(deck[len(deck)-1]).Card; got != "gaper" {
			t.Fatalf("seed %d: monster deck top is %s, want gaper", seed, got)
		}
		// The test set has 1 dummy and 4 gapers: the tops moved them up.
		count := map[CardRef]int{}
		for _, id := range deck {
			count[g.Object(id).Card]++
		}
		if count["dummy"] != 0 || count["gaper"] != 4 {
			t.Fatalf("seed %d: the deck holds %d dummy and %d gaper, want 0 and 4", seed, count["dummy"], count["gaper"])
		}
		// Rolls 5 and 2: the lowest goes first (R-SETUP-11), seat 1.
		for range 2 {
			if _, err := g.Apply(Intent{Player: g.Prompt().Player, Kind: IntentThrow}); err != nil {
				t.Fatal(err)
			}
		}
		if g.Turn.Number != 1 || g.Turn.Active != 1 {
			t.Fatalf("seed %d: turn %d of player %d, want turn 1 of player 1", seed, g.Turn.Number, g.Turn.Active)
		}
	}
	if _, _, err := NewGame(Setup{Players: 2, Sets: []CardSet{testSet}, Tops: map[string][]CardRef{"shop": {"trinket"}}}); err == nil {
		t.Error("a top on no deck was taken")
	}
	if _, _, err := NewGame(Setup{Players: 2, Sets: []CardSet{testSet}, Tops: map[string][]CardRef{"loot": {"trinket"}}}); err == nil {
		t.Error("a treasure card on the loot deck was taken")
	}
}
