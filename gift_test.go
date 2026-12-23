package rulesengine_test

import (
	"errors"
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// giftTable is two test heroes in player 0's end phase: player 1 holds
// priority after player 0 passed (setup.priority), each with 4¢.
func giftTable(t *testing.T, giving bool) *engine.Game {
	t.Helper()
	one := 1
	g, err := engine.BuildTable(engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "hero_a", Cents: 4}, {Character: "hero_b", Cents: 4}},
		Priority: &one, Phase: "end",
		Game: &engine.SituationGame{Type: engine.GameRegular, GiveCents: giving},
	}, engine.TestSet, engine.AbilitySet)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// TestGiftAllowedNotCanAct: with giving on, Allowed lists one offer per
// other player, of all the giver's ¢ (ADR 041, item 4.1); CanAct does
// not count it, so a player with only ¢ is still skipped (item 4.2).
func TestGiftAllowedNotCanAct(t *testing.T) {
	for _, giving := range []bool{false, true} {
		g := giftTable(t, giving)
		if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 1 {
			t.Fatalf("prompt %+v; want player 1's priority", w)
		}
		var gives []engine.Intent
		for _, in := range g.Allowed(1) {
			if in.Kind == engine.IntentGive {
				gives = append(gives, in)
			}
		}
		want := []engine.Intent(nil)
		if giving {
			want = []engine.Intent{{Player: 1, Kind: engine.IntentGive, Choice: 0, Amount: 4}}
		}
		if !slices.EqualFunc(gives, want, func(a, b engine.Intent) bool {
			return a.Player == b.Player && a.Kind == b.Kind && a.Choice == b.Choice && a.Amount == b.Amount
		}) {
			t.Errorf("giving %v: gives %+v, want %+v", giving, gives, want)
		}
		if g.CanAct(1) {
			t.Errorf("giving %v: CanAct(1) is true; a hero with only ¢ can only pass", giving)
		}
	}
}

// TestGiftKeepsPriority: after the answer the giver holds priority, with
// the passes in a row kept: the offer used no stack (R-BARTER-08).
func TestGiftKeepsPriority(t *testing.T) {
	for _, answer := range []int{0, 1} {
		g := giftTable(t, true)
		passes := g.Priority.Passes
		if _, err := g.Apply(engine.Intent{Player: 1, Kind: engine.IntentGive, Choice: 0, Amount: 2}); err != nil {
			t.Fatal(err)
		}
		w := g.Prompt()
		if w.Kind != engine.PromptChoose || w.Player != 0 || w.Purpose != engine.ChooseGift || len(w.Options) != 2 {
			t.Fatalf("prompt %+v; want player 0's gift question, two options", w)
		}
		if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentChoose, Choice: answer}); err != nil {
			t.Fatal(err)
		}
		if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 1 || g.Priority.Passes != passes {
			t.Errorf("answer %d: prompt %+v, passes %d; want player 1's priority, passes %d", answer, w, g.Priority.Passes, passes)
		}
		// Option 1 accepts: 2¢ move; option 0 declines: nothing (R-BARTER-07).
		want := map[int][2]int{0: {4, 4}, 1: {6, 2}}[answer]
		if got := [2]int{g.Players[0].Cents, g.Players[1].Cents}; got != want {
			t.Errorf("answer %d: cents %v, want %v", answer, got, want)
		}
		if err := g.CheckInvariants(); err != nil {
			t.Error(err)
		}
	}
}

// TestGiftOffInAChallenge: a challenge never gives, even with the
// option set (R-BARTER-10, R-COOP-06).
func TestGiftOffInAChallenge(t *testing.T) {
	s := trialSetup(1)
	s.GiveCents = true
	g := newTrial(t, s)
	if g.Giving {
		t.Fatal("Giving is on in a challenge")
	}
	p := g.Prompt().Player
	_, err := g.Apply(engine.Intent{Player: p, Kind: engine.IntentGive, Choice: 1 - int(p), Amount: 1})
	var re *engine.RuleError
	if !errors.As(err, &re) || re.Rule != "R-BARTER-10" {
		t.Errorf("err %v; want a refusal by R-BARTER-10", err)
	}
}

// TestGiftRecordReplays: a game with offers, accepted and declined,
// replays with the same checksums (A-08), and a save loads the option.
func TestGiftRecordReplays(t *testing.T) {
	s := engine.Setup{Seed: 11, Players: 3, Sets: []engine.CardSet{engine.TestSet, engine.AbilitySet}, GiveCents: true}
	g, _, err := engine.NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	var steps []engine.StepRecord
	seen := map[engine.EventKind]int{}
	for i := range 400 {
		if g.Over {
			break
		}
		p := g.PromptFor(g.Prompt().Who()[0])
		allowed := g.Allowed(p.Player)
		in := allowed[(i*7)%len(allowed)]
		// Offer every fifth step when one is allowed: half of the ¢,
		// at least 1 (the template holds the most, ADR 041, item 4.1).
		if k := slices.IndexFunc(allowed, func(x engine.Intent) bool { return x.Kind == engine.IntentGive }); k >= 0 && i%5 == 0 {
			in = allowed[k]
			in.Amount = max(1, in.Amount/2)
		}
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		st, serr := g.Step(in)
		if serr != nil {
			t.Fatalf("step %d: %+v: %v", i, in, serr)
		}
		for _, e := range st.Events {
			seen[e.Kind]++
		}
		steps = append(steps, st)
	}
	if seen[engine.EvGiftOffered] == 0 || seen[engine.EvGaveCents] == 0 || seen[engine.EvGiftDeclined] == 0 {
		t.Fatalf("offers %d, accepts %d, declines %d; the game needs each", seen[engine.EvGiftOffered], seen[engine.EvGaveCents], seen[engine.EvGiftDeclined])
	}
	r, err := engine.Replay(s, steps)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	a, errA := g.Checksum()
	b, errB := r.Checksum()
	if errA != nil || errB != nil || a != b {
		t.Fatalf("the replay ends in a different state (%v, %v)", errA, errB)
	}
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	h, err := engine.Load(data, engine.TestSet, engine.AbilitySet)
	if err != nil || !h.Giving {
		t.Fatalf("load: giving %v, err %v; want it kept", h != nil && h.Giving, err)
	}
}

// offerAndAnswer has from offer 1¢ to to, who answers with option answer.
func offerAndAnswer(t *testing.T, g *engine.Game, from, to engine.PlayerID, answer int) {
	t.Helper()
	if _, err := g.Apply(engine.Intent{Player: from, Kind: engine.IntentGive, Choice: int(to), Amount: 1}); err != nil {
		t.Fatalf("offer by %d: %v", from, err)
	}
	if _, err := g.Apply(engine.Intent{Player: to, Kind: engine.IntentChoose, Choice: answer}); err != nil {
		t.Fatalf("answer by %d: %v", to, err)
	}
}

// canGive is true when Allowed lists an offer of ¢ for p.
func canGive(g *engine.Game, p engine.PlayerID) bool {
	return slices.ContainsFunc(g.Allowed(p), func(in engine.Intent) bool { return in.Kind == engine.IntentGive })
}

// TestGiftLimitPerStep: a player makes at most 3 offers in one turn
// step, accepted or declined; the 4th is refused, Allowed stops listing
// it, and a refusal changes nothing. Another player's offers count
// apart, and the next turn step starts every count again (R-BARTER-12,
// owner 2026-12-23).
func TestGiftLimitPerStep(t *testing.T) {
	zero := 0
	g, err := engine.BuildTable(engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "hero_a", Cents: 9}, {Character: "hero_b", Cents: 9}},
		Priority: &zero, Phase: "start",
		Game: &engine.SituationGame{Type: engine.GameRegular, GiveCents: true},
	}, engine.TestSet, engine.AbilitySet)
	if err != nil {
		t.Fatal(err)
	}
	if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 0 || g.Turn.Step != engine.StepStartTriggers {
		t.Fatalf("prompt %+v, step %d; want player 0's priority in the start step", w, g.Turn.Step)
	}
	// Accepted and declined offers both count (R-BARTER-12).
	for i, answer := range []int{1, 0, 1} {
		if !canGive(g, 0) {
			t.Fatalf("offer %d: Allowed lists no offer for player 0; 3 are allowed in a step (R-BARTER-12)", i+1)
		}
		offerAndAnswer(t, g, 0, 1, answer)
	}
	if canGive(g, 0) {
		t.Error("after 3 offers Allowed still lists one for player 0; the 4th is refused (R-BARTER-12)")
	}
	before, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Apply(engine.Intent{Player: 0, Kind: engine.IntentGive, Choice: 1, Amount: 1})
	var re *engine.RuleError
	if !errors.As(err, &re) || re.Rule != "R-BARTER-12" {
		t.Fatalf("4th offer: err %v; want a refusal by R-BARTER-12", err)
	}
	after, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("the refused offer changed the saved state")
	}
	// Player 1's offers count apart: they still have all 3 (R-BARTER-12).
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentPass}); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		if !canGive(g, 1) {
			t.Fatalf("player 1, offer %d: Allowed lists none; player 0's offers do not count for them", i+1)
		}
		offerAndAnswer(t, g, 1, 0, 0)
	}
	if canGive(g, 1) {
		t.Error("after 3 offers Allowed still lists one for player 1 (R-BARTER-12)")
	}
	// All passed: the loot step comes, then its window (R-TURN-04), a
	// new turn step with every count reset (R-BARTER-12).
	if _, err := g.Apply(engine.Intent{Player: 1, Kind: engine.IntentPass}); err != nil {
		t.Fatal(err)
	}
	if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 0 || g.Turn.Step != engine.StepLootWindow {
		t.Fatalf("prompt %+v, step %d; want player 0's priority in the loot step", w, g.Turn.Step)
	}
	for i := range 3 {
		if !canGive(g, 0) {
			t.Fatalf("loot step, offer %d: Allowed lists none; a new step resets the count (R-BARTER-12)", i+1)
		}
		offerAndAnswer(t, g, 0, 1, 0)
	}
	if canGive(g, 0) {
		t.Error("loot step: after 3 offers Allowed still lists one for player 0 (R-BARTER-12)")
	}
	if err := g.CheckInvariants(); err != nil {
		t.Error(err)
	}
}
