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
