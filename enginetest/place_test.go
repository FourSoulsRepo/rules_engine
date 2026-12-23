package enginetest

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/b2"
)

// TestPlaceQuietly: a loot card goes from its deck into a hand, a
// treasure card into play as a charged item; the state stays sound; a
// card out of its deck, or of the wrong kind, is refused.
func TestPlaceQuietly(t *testing.T) {
	g, _, err := engine.NewGame(engine.Setup{Seed: 3, Players: 2, Sets: []engine.CardSet{b2.Set}})
	if err != nil {
		t.Fatal(err)
	}
	loot := g.Decks[engine.LootDeck][0]
	card := g.Object(loot).Card
	hand := len(g.Players[1].Hand)
	id, err := PlaceQuietly(g, loot, 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if o := g.Object(id); o.Card != card || o.Zone.Kind != engine.ZoneHand || len(g.Players[1].Hand) != hand+1 || !slices.Contains(g.Players[1].Hand, id) {
		t.Errorf("loot: %+v, hand %v", o, g.Players[1].Hand)
	}
	if slices.Contains(g.Decks[engine.LootDeck], loot) || g.Object(loot).Zone.Kind != engine.ZoneGone {
		t.Error("the loot card is still in its deck")
	}
	treasure := g.Decks[engine.TreasureDeck][0]
	id, err = PlaceQuietly(g, treasure, 0, true)
	if err != nil {
		t.Fatal(err)
	}
	if o := g.Object(id); o.Role != engine.RoleItem || o.Controller != 0 || !slices.Contains(g.Players[0].InPlay, id) {
		t.Errorf("item: %+v", o)
	}
	if _, err := PlaceQuietly(g, treasure, 0, true); err == nil {
		t.Error("a card no longer in its deck was placed")
	}
	if _, err := PlaceQuietly(g, g.Decks[engine.TreasureDeck][0], 0, false); err == nil {
		t.Error("a treasure card went into a hand")
	}
	if err := g.CheckInvariants(); err != nil {
		t.Fatal(err)
	}
}

// TestPlaceQuietlyMaxHP: an item that raises max HP, placed quietly,
// keeps the state sound; Breakfast reads "+1{HP}" (card text, R-MECH-21).
func TestPlaceQuietlyMaxHP(t *testing.T) {
	g, _, err := engine.NewGame(engine.Setup{Seed: 3, Players: 2, Sets: []engine.CardSet{b2.Set}})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(g.Decks[engine.TreasureDeck], func(id engine.ObjectID) bool { return g.Object(id).Card == "breakfast" })
	if i < 0 {
		t.Fatal("no Breakfast in the treasure deck")
	}
	hp := g.PlayerHP(0)
	if _, err := PlaceQuietly(g, g.Decks[engine.TreasureDeck][i], 0, true); err != nil {
		t.Fatal(err)
	}
	if got := g.PlayerHP(0); got != hp+1 {
		t.Errorf("HP %d, want %d (Breakfast: +1{HP})", got, hp+1)
	}
}

// TestPlaceQuietlyIsAMove: the placement is the engine's own move. The
// old object leads to the new one (R-ZONE-01: a card that changes zone
// is a new object), and its events name every change (22.2), for a
// loot card and for an item (EV-58).
func TestPlaceQuietlyIsAMove(t *testing.T) {
	g, _, err := engine.NewGame(engine.Setup{Seed: 3, Players: 2, Sets: []engine.CardSet{b2.Set}})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		deck   engine.DeckKind
		toPlay bool
	}{{engine.LootDeck, false}, {engine.TreasureDeck, true}} {
		old := g.Decks[c.deck][0]
		snap := g.TakeSnapshot()
		id, ev, err := g.PlaceQuietly(old, 1, c.toPlay)
		if err != nil {
			t.Fatal(err)
		}
		if got := g.Follow(old); got != id {
			t.Errorf("%s: Follow(%d) = %d, want the new object %d", c.deck, old, got, id)
		}
		if err := g.CheckEvents(snap, ev); err != nil {
			t.Errorf("%s: %v", c.deck, err)
		}
	}
}
