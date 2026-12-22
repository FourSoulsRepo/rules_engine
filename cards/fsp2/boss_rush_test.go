package fsp2

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// TestBossRushOwnSlotInvariants: a boss put in Boss Rush's own slot
// leaves a consistent state (19.61). The slots and the discard are in
// testdata/situations/boss_rush/.
func TestBossRushOwnSlotInvariants(t *testing.T) {
	tb := fight(t, "fatty", "fly")
	tb.G.PutOnDeck(engine.MonsterDeck, "widow", "dip", "monstro", "spider") // spider on top
	tb.RevealFromDeck("boss_rush", "monstro", "widow", "ask.slot 1", "ask.slot 2")
	if err := tb.G.CheckInvariants(); err != nil {
		t.Error(err)
	}
}

// TestBossRushOrderPromptIsNoDeckLook: the bosses wait at the monster
// deck's bottom while the player orders them (S-DCR #33, 19.260); the
// order prompt shows them, not a look at the deck's top cards.
func TestBossRushOrderPromptIsNoDeckLook(t *testing.T) {
	tb := fight(t, "fatty", "fly")
	tb.G.PutOnDeck(engine.MonsterDeck, "widow", "dip", "monstro", "spider", "boss_rush")
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	// Settle stops at the order prompt with an error: no answer is left.
	if _, err := tb.G.Settle("ask.deck.monster", tb.G.Plain(engine.SlotOption(1, "fatty"))); err == nil {
		t.Fatal("no order prompt stopped the settle")
	}
	w := tb.G.Prompt()
	if w.Kind != engine.PromptOrder || w.Player != 0 || w.Count != 2 {
		t.Fatalf("prompt %+v, want Isaac's order of the 2 bosses", w)
	}
	if w.Look != nil {
		t.Errorf("order prompt looks at deck %v; the bosses are no deck top", w.Look.Deck)
	}
}

// TestBossRushRefillsTheDeck: Dip and Monstro left in the monster deck,
// every other monster card in the discard. Card text: "Reveal cards …
// till you reveal 2 boss cards"; once Monstro is set aside the deck is
// empty and refills at once (R-ZONE-05), so a second boss comes from
// the old discard (19.290).
func TestBossRushRefillsTheDeck(t *testing.T) {
	tb := fight(t, "fatty", "fly")
	g := tb.G
	for len(g.Decks[engine.MonsterDeck]) > 0 {
		g.MillTop(engine.MonsterDeck)
	}
	g.PutOnDeck(engine.MonsterDeck, "monstro", "dip", "boss_rush") // boss_rush on top
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	// Settle stops at the order prompt with an error: no answer is left.
	if _, err := g.Settle("ask.deck.monster", g.Plain(engine.SlotOption(1, "fatty"))); err == nil {
		t.Fatal("no order prompt stopped the settle")
	}
	w := g.Prompt()
	if w.Kind != engine.PromptOrder || w.Count != 2 || g.Choice == nil {
		t.Fatalf("prompt %+v, want Isaac's order of 2 bosses", w)
	}
	bosses := g.Choice.Objects
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentOrder, Objects: bosses}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Settle("ask.slot 1", "ask.slot 2"); err != nil {
		t.Fatal(err)
	}
	monstro := false
	for i := range 2 {
		top, _ := g.Monsters[i].TopOf()
		d := g.Def(top)
		if d.Soul == 0 {
			t.Errorf("monster slot %d holds %s, want a boss", i+1, d.Ref)
		}
		monstro = monstro || d.Ref == "monstro"
	}
	if !monstro {
		t.Error("Monstro, the deck's own boss, is in no slot")
	}
}
