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

// TestGiftDeclineLimit: accepted offers never block; after 3 of a
// player's offers are declined in a turn, a 4th is refused, Allowed stops
// listing it, and the refusal changes nothing. The block lasts through
// the turn's later steps, counts each giver apart, and ends after the end
// step: the next turn starts every count again (R-BARTER-12, owner answer
// 7 of 2026-12-23).
func TestGiftDeclineLimit(t *testing.T) {
	zero := 0
	g, err := engine.BuildTable(engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "hero_a", Cents: 20}, {Character: "hero_b", Cents: 20}},
		Priority: &zero, Phase: "start",
		Game: &engine.SituationGame{Type: engine.GameRegular, GiveCents: true},
	}, engine.TestSet, engine.AbilitySet)
	if err != nil {
		t.Fatal(err)
	}
	if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 0 || g.Turn.Step != engine.StepStartTriggers {
		t.Fatalf("prompt %+v, step %d; want player 0's priority in the start step", w, g.Turn.Step)
	}
	// Accepted offers do not count, however many (owner answer 7).
	for i := range 5 {
		if !canGive(g, 0) {
			t.Fatalf("accepted offer %d: Allowed lists no offer; accepted offers never block (R-BARTER-12)", i+1)
		}
		offerAndAnswer(t, g, 0, 1, 1)
	}
	// 3 declines are allowed; the block comes after the 3rd (R-BARTER-12).
	for i := range 3 {
		if !canGive(g, 0) {
			t.Fatalf("before decline %d: Allowed lists no offer; 3 declines are allowed (R-BARTER-12)", i+1)
		}
		offerAndAnswer(t, g, 0, 1, 0)
	}
	if canGive(g, 0) {
		t.Error("after 3 declines Allowed still lists an offer for player 0 (R-BARTER-12)")
	}
	before, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	_, err = g.Apply(engine.Intent{Player: 0, Kind: engine.IntentGive, Choice: 1, Amount: 1})
	var re *engine.RuleError
	if !errors.As(err, &re) || re.Rule != "R-BARTER-12" {
		t.Fatalf("offer after 3 declines: err %v; want a refusal by R-BARTER-12", err)
	}
	after, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Error("the refused offer changed the saved state")
	}
	// Player 1's declines count apart: player 0's do not block them.
	if _, err := g.Apply(engine.Intent{Player: 0, Kind: engine.IntentPass}); err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		if !canGive(g, 1) {
			t.Fatalf("player 1, offer %d: Allowed lists none; player 0's declines do not count for them", i+1)
		}
		offerAndAnswer(t, g, 1, 0, 0)
	}
	if !canGive(g, 1) {
		t.Error("player 1 after 2 declines: Allowed lists no offer; 3 are allowed (R-BARTER-12)")
	}
	// The block lasts the whole turn: loot step, action phase, end phase.
	for _, step := range []engine.Step{engine.StepLootWindow, engine.StepAction, engine.StepEndTriggers} {
		priorityIn(t, g, 0, 0, step)
		if canGive(g, 0) {
			t.Errorf("step %d: Allowed lists an offer for player 0; the block lasts the turn (R-BARTER-12)", step)
		}
	}
	// After the end step the next turn starts every count again.
	priorityIn(t, g, 1, 1, engine.StepStartTriggers)
	if g.Turn.Active != 1 {
		t.Fatalf("active player %d; want player 1's turn", g.Turn.Active)
	}
	if _, err := g.Apply(engine.Intent{Player: 1, Kind: engine.IntentPass}); err != nil {
		t.Fatal(err)
	}
	if w := g.Prompt(); w.Kind != engine.PromptPriority || w.Player != 0 {
		t.Fatalf("prompt %+v; want player 0's priority", w)
	}
	for i := range 3 {
		if !canGive(g, 0) {
			t.Fatalf("next turn, offer %d: Allowed lists none; the count resets after the end step (R-BARTER-12)", i+1)
		}
		offerAndAnswer(t, g, 0, 1, 0)
	}
	if canGive(g, 0) {
		t.Error("next turn: after 3 declines Allowed still lists an offer for player 0 (R-BARTER-12)")
	}
	if err := g.CheckInvariants(); err != nil {
		t.Error(err)
	}
}

// priorityIn passes, or ends the turn in an open action phase, until
// player p holds priority in step s of active player a's turn.
func priorityIn(t *testing.T, g *engine.Game, a, p engine.PlayerID, s engine.Step) {
	t.Helper()
	for range 50 {
		w := g.Prompt()
		if w.Kind != engine.PromptPriority {
			t.Fatalf("prompt %+v in step %d; want a priority window", w, g.Turn.Step)
		}
		if g.Turn.Active == a && g.Turn.Step == s && w.Player == p {
			return
		}
		in := engine.Intent{Player: w.Player, Kind: engine.IntentPass}
		if g.Turn.Step == engine.StepAction && w.Player == g.Turn.Active && slices.ContainsFunc(g.Allowed(w.Player), func(in engine.Intent) bool { return in.Kind == engine.IntentEndTurn }) {
			in.Kind = engine.IntentEndTurn
		}
		if _, err := g.Apply(in); err != nil {
			t.Fatalf("step %d, player %d: %v", g.Turn.Step, w.Player, err)
		}
	}
	t.Fatalf("player %d never got priority in step %d of player %d's turn", p, s, a)
}
