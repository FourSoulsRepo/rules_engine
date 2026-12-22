package g2

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// toDeath plays Bomb! from Isaac on target, answering its target, and
// passes till a player's death is on top of the stack.
func toDeath(t *testing.T, tb *enginetest.Table, target string) {
	t.Helper()
	g := tb.G
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "bomb")}}); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		tb.ThrowPending()
		if n := len(g.Stack); n > 0 && g.Stack[n-1].Kind == engine.StackDeath {
			return
		}
		if w := g.Prompt(); w.Kind == engine.PromptChoose {
			tb.Choose(target)
		} else {
			tb.Pass(int(w.Player))
		}
	}
	t.Fatal("no death on the stack")
}

// TestHolyMantleInResponseToDeath: the Lost dies on Isaac's turn and uses
// Holy Mantle on herself with her death on the stack. "The next time
// that player would die this turn, prevent it" (card text); a death is
// stopped if prevented by the time it resolves (S-OFF Death, R-DEATH-02),
// and "prevent death" removes it from the stack (S-OFF Prevent,
// R-MECH-46). S-YUG (Reddit, 2021-07-05): the Lost lives (Q-80, 19.297).
func TestHolyMantleInResponseToDeath(t *testing.T) {
	tb := setup(t, engine.SituationSetup{Players: []engine.SituationPlayer{
		{Character: "isaac", Hand: []engine.CardRef{"bomb"}},
		{Character: "the_lost", Items: []engine.CardRef{"holy_mantle"}},
	}})
	toDeath(t, tb, "player 2 (the_lost)")
	for tb.G.Prompt().Player != 1 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	ev := tb.Activate(1, "holy_mantle", 0, "player 2 (the_lost)")
	g := tb.G
	if g.Players[1].Dead || enginetest.Has(ev, engine.EvDied, 1) {
		t.Error("the Lost died: the ward used in response saved nothing")
	}
	// R-MECH-46: a prevented death heals to at least 1 HP; the Lost has 1.
	if hp := g.PlayerHP(1); hp != 1 {
		t.Errorf("the Lost has %d HP, want 1", hp)
	}
	// Not her turn: nothing ends (card text "If it's their turn").
	if g.Turn.Active != 0 || enginetest.Has(ev, engine.EvTurnEndedEarly, 0) {
		t.Error("Isaac's turn ended: the ward was not on its player's turn")
	}
	for _, b := range g.Boosts {
		if b.Stat == engine.StatDeathWard {
			t.Error("the ward is still waiting: it was used on the death on the stack")
		}
	}
}

// TestHolyCardInResponseToOwnDeath: Isaac bombs himself at 1 HP and plays
// Holy Card on himself with his death on the stack. He lives and, as it is
// his turn, everything is cancelled and his turn ends (card text, R-MECH-52;
// Q-80, 19.297).
func TestHolyCardInResponseToOwnDeath(t *testing.T) {
	plays := 2 // Bomb! and Holy Card
	tb := setup(t, engine.SituationSetup{LootPlays: &plays, Players: []engine.SituationPlayer{
		{Character: "isaac", Hand: []engine.CardRef{"bomb", "holy_card"}, Damage: 1},
		seat("cain"),
	}})
	toDeath(t, tb, me)
	ev := tb.Play(0, "holy_card", me)
	g := tb.G
	if enginetest.Has(ev, engine.EvDied, 0) {
		t.Error("Isaac died: Holy Card played in response saved nothing")
	}
	if !enginetest.Has(ev, engine.EvTurnEndedEarly, 0) {
		t.Error("Isaac's turn did not end (\"If it's their turn, … end it\")")
	}
	if g.Players[0].Dead || !g.Turn.EndDeclared {
		t.Errorf("Isaac dead %v, end declared %v: want alive, his turn ending", g.Players[0].Dead, g.Turn.EndDeclared)
	}
}
