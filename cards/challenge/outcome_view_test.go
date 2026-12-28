package challenge_test

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards"
	"github.com/FourSoulsRepo/rules_engine/cards/challenge"
)

// "If you would gain rewards from a monster …, you may instead forego
// the reward and put counters on the present equal to the amount
// foregone" (R-KRAMPUS-07); Lucky Toe: "instead loot that much +1". The
// Leech gives 1 loot. Either order loots 2 when the forgo is declined;
// taken, it puts 1 counter before Lucky Toe applies and 2 after it
// (situations forgo-first-declined-lucky-toe-loots-2 and
// lucky-toe-first-then-forgoes-2-loot). The outcome says both (37.26).
func TestOutcomeTellsBothAnswersOfAForgo(t *testing.T) {
	const rule = "how_the_krampus_stole_christmas_norm"
	tb := krampus(t, engine.DifficultyNormal, engine.SituationPlayer{Items: []engine.CardRef{"lucky_toe"}}, engine.SituationPlayer{})
	tb.G.ForceRolls(6)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	if _, err := tb.G.Settle("leech"); err == nil {
		t.Fatal("no order was asked")
	}
	before, err := tb.G.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	view := tb.G.View(engine.Viewer{Kind: engine.ViewPlayer, Player: 0})
	loot2 := []engine.OutcomeAction{{Kind: engine.ActLoot, Player: 0, Amount: 2}}
	for card, tc := range map[string]struct {
		counters string
		unused   []engine.CardRef // when the forgo is taken
	}{
		rule:        {"card.how_the_krampus_stole_christmas.put_loot 1", []engine.CardRef{"lucky_toe"}},
		"lucky_toe": {"card.how_the_krampus_stole_christmas.put_loot 2", nil},
	} {
		i := slices.Index(tb.Options(), card)
		if i < 0 {
			t.Fatalf("options %v, want %s", tb.Options(), card)
		}
		o := view.Options[i].Outcome
		if o == nil || len(o.Offers) != 1 || o.Declined == nil {
			t.Fatalf("%s first: outcome %+v, want one offer and what declining it gives", card, o)
		}
		if got := o.Offers[0]; got.Player != 0 || tb.G.Plain(got.Take) != tc.counters {
			t.Errorf("%s first: offer %+v, want Isaac to %s", card, got, tc.counters)
		}
		if !slices.Equal(o.Declined.Actions, loot2) || len(o.Declined.Unused) > 0 {
			t.Errorf("%s first, declined: %+v, want 2 loot", card, o.Declined)
		}
		// The older fields still take the forgo: nothing is looted.
		if len(o.Actions) > 0 || !slices.Equal(o.Unused, tc.unused) {
			t.Errorf("%s first, taken: %+v, want nothing looted, unused %v", card, o, tc.unused)
		}
	}
	after, err := tb.G.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	if before != after {
		t.Error("the view changed the game")
	}
}

// Monster Manual: "The active player must attack that monster this turn
// if able." Pilfering Krampus "can't be attacked" below 5 souls
// (R-KRAMPUS-11): nothing is owed on the boss, and the turn may end.
// With 5 souls between the players the boss is owed again (FR-78).
func TestOwedViewOfAGuardedBoss(t *testing.T) {
	tb := krampus(t, engine.DifficultyNormal, engine.SituationPlayer{}, engine.SituationPlayer{})
	boss, _ := tb.G.Bosses[0].TopOf()
	tb.G.OweManualAttack(boss)
	owed := func() *engine.OwedView { return tb.G.View(engine.Viewer{Kind: engine.ViewSpectator}).Owed }
	canEnd := func() bool {
		return slices.ContainsFunc(tb.G.Allowed(0), func(in engine.Intent) bool { return in.Kind == engine.IntentEndTurn })
	}
	if o := owed(); o == nil || len(o.Targets) > 0 || o.Random || !canEnd() {
		t.Errorf("guarded: the view owes %+v (may end the turn: %v), want an empty duty and a turn that may end", o, canEnd())
	}
	for i := range 5 {
		tb.G.MillTop(engine.MonsterDeck)
		tb.G.AddToDeck(engine.MonsterDeck, "monstro")
		tb.G.MillTop(engine.MonsterDeck)
		tb.G.SoulFromDiscard(engine.MonsterDeck, "monstro", engine.PlayerID(i%2))
	}
	if o := owed(); o == nil || !slices.Equal(o.Targets, []engine.ObjectID{boss}) || canEnd() {
		t.Errorf("5 souls: the view owes %+v (may end the turn: %v), want the boss (%d) and a turn that can't end", o, canEnd(), boss)
	}
}

// A final boss starts outside the game (R-CHAL-02): its event says so,
// so no client shows it coming from the monster deck (37.26).
func TestFinalBossComesFromOutside(t *testing.T) {
	_, ev, err := engine.NewGame(engine.Setup{Seed: 3, Players: 2, Sets: append(cards.Sets(), challenge.Set), Challenge: &challenge.Krampus, Difficulty: engine.DifficultyNormal})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(ev, func(e engine.Event) bool {
		return e.Kind == engine.EvCardRevealed && e.Card == "pilfering_krampus_norm"
	})
	if i < 0 || ev[i].Text != engine.TextOutside {
		t.Errorf("the boss's card_revealed is at %d in the setup's events, want one with text %q", i, engine.TextOutside)
	}
}
