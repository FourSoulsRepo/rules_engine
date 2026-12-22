package rulesengine

import "testing"

// monsterPiles sets the monster deck (bottom first) and its discard to
// these cards only; every other monster card leaves the game.
func monsterPiles(g *Game, deck, discard []CardRef) {
	for _, id := range append(g.Decks[MonsterDeck], g.Discards[MonsterDeck]...) {
		g.move(id, Zone{Kind: ZoneOutside}, NoPlayer)
	}
	g.Decks[MonsterDeck], g.Discards[MonsterDeck] = nil, nil
	for _, c := range deck {
		g.Decks[MonsterDeck] = append(g.Decks[MonsterDeck], g.newObject(c, DeckZone(MonsterDeck), NoPlayer))
	}
	for _, c := range discard {
		g.Discards[MonsterDeck] = append(g.Discards[MonsterDeck], g.newObject(c, DiscardZone(MonsterDeck), NoPlayer))
	}
}

func isBoss(g *Game) func(ObjectID) bool {
	return func(id ObjectID) bool { return g.def(id).Soul > 0 }
}

// TestRevealTillRefills: one boss in the deck, one in the discard. Set
// aside, the first boss leaves the deck empty, so it refills from the
// discard at once and the second boss is found (R-ZONE-05, 19.290).
func TestRevealTillRefills(t *testing.T) {
	g := newTestGame(t, 2)
	monsterPiles(g, []CardRef{"boss", "gaper"}, []CardRef{"dummy", "boss", "gaper"})
	found := g.RevealTill(MonsterDeck, 2, isBoss(g))
	if len(found) != 2 {
		t.Fatalf("found %d bosses, want 2 (R-ZONE-05)", len(found))
	}
	// Both wait at the deck's bottom for the caller to place them.
	deck := g.Decks[MonsterDeck]
	for i, id := range found {
		if g.Object(id).Card != "boss" || !contains(deck[:2], id) {
			t.Errorf("match %d is %s, want a boss set aside at the deck's bottom", i, g.Object(id).Card)
		}
	}
	if err := g.CheckInvariants(); err != nil {
		t.Error(err)
	}
}

// TestRevealTillStops: no second boss in deck or discard. The deck
// refills once; when it runs out again every card was revealed, so the
// reveal stops with the one boss (Q-81, main session default).
func TestRevealTillStops(t *testing.T) {
	for _, discard := range [][]CardRef{{"dummy", "gaper"}, nil} {
		g := newTestGame(t, 2)
		monsterPiles(g, []CardRef{"boss", "gaper"}, discard)
		found := g.RevealTill(MonsterDeck, 2, isBoss(g))
		if len(found) != 1 {
			t.Fatalf("discard %v: found %d bosses, want 1", discard, len(found))
		}
		// Every other card ends in the discard; the boss alone is left.
		if n := len(g.Decks[MonsterDeck]); n != 1 {
			t.Errorf("discard %v: the deck holds %d cards, want only the boss", discard, n)
		}
		if n := len(g.Discards[MonsterDeck]); n != 1+len(discard) {
			t.Errorf("discard %v: the discard holds %d cards, want %d", discard, n, 1+len(discard))
		}
	}
}
