package rulesengine

import (
	"errors"
	"slices"
	"testing"
)

// playRandom drives a game with intents picked from Allowed, checking on
// a clone that every allowed intent is accepted.
func TestAllowedIntentsAreAccepted(t *testing.T) {
	g, _, err := NewGame(Setup{Seed: 21, Players: 3, Sets: []CardSet{testSet, abilitySet}})
	if err != nil {
		t.Fatal(err)
	}
	giveItem(g, 0, "coin_bag")
	giveItem(g, 1, "razor")
	for step := range 400 {
		if g.Over {
			break
		}
		p := g.Prompt()
		allowed := g.Allowed(p.Player)
		if len(allowed) == 0 {
			t.Fatalf("step %d: no allowed intent for the waiting player, prompt %+v", step, p)
		}
		aims := g.Aims(allowed)
		for i, in := range allowed {
			c, err := g.Clone()
			if err != nil {
				t.Fatal(err)
			}
			if in.Kind == IntentDiscard {
				in.Objects = in.Objects[:p.Count]
			}
			if _, err := c.Apply(in); err != nil {
				t.Fatalf("step %d: allowed intent %+v refused: %v", step, in, err)
			}
			checkAim(t, c, in, aims, i)
		}
		// Others have nothing allowed while one player is asked.
		for _, pl := range g.Players {
			checkBlocked(t, g, pl.ID)
			if pl.ID != p.Player && len(g.Allowed(pl.ID)) > 0 {
				t.Fatalf("player %d has allowed intents while player %d is asked", pl.ID, p.Player)
			}
		}
		in := allowed[(step*7)%len(allowed)]
		if in.Kind == IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if _, err := g.Apply(in); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRefusalsCiteARule(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	b := g.next(a)
	cases := []Intent{
		{Player: b, Kind: IntentPass},
		{Player: b, Kind: IntentEndTurn},
		{Player: a, Kind: IntentPass},
		{Player: a, Kind: IntentDiscard},
		{Player: a, Kind: IntentChoose},
		{Player: a, Kind: IntentPlayLoot, Objects: []ObjectID{9999}},
	}
	for _, in := range cases {
		_, err := g.Apply(in)
		var re *RuleError
		if !errors.As(err, &re) || re.Rule == "" || re.Reason == "" {
			t.Errorf("%+v: refusal %v must carry a rule ID and a reason", in, err)
		}
	}
}

func TestCanAct(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	b := g.next(a)
	if !g.CanAct(a) {
		t.Error("the active player in the action phase can act")
	}
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: a})
	pass(t, g)
	if g.Prompt().Player != b {
		t.Fatal("b should have priority")
	}
	// b has no loot play and no abilities: only pass.
	if g.CanAct(b) {
		t.Errorf("b can only pass; allowed %+v", g.Allowed(b))
	}
}

// A client may send any intent; unknown objects are refused, never a
// panic that would stop the server (A-16).
func TestUnknownObjectsAreRefused(t *testing.T) {
	for k := IntentPass; k <= IntentActivate; k++ {
		for _, id := range []ObjectID{-5, 99999} {
			g := toAction(t, 2)
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("intent %d with object %d: panic %v", k, id, r)
					}
				}()
				_, err := g.Apply(Intent{Player: g.Prompt().Player, Kind: k, Objects: []ObjectID{id}, Choice: 99})
				if usesObjects := k == IntentDiscard || k == IntentPlayLoot || k == IntentActivate; usesObjects && err == nil {
					t.Errorf("intent %d with unknown object %d was applied", k, id)
				}
			}()
		}
	}
}

// checkAim: an intent has an aim exactly when applying it asks for a
// target at once, and the aim lists that prompt's targets (15.25).
func checkAim(t *testing.T, after *Game, in Intent, aims []Aim, i int) {
	t.Helper()
	var aim *Aim
	for j := range aims {
		if aims[j].Intent == i {
			aim = &aims[j]
		}
	}
	asked := in.Kind != IntentChoose && after.Choice != nil && after.Choice.Purpose == ChooseTarget
	if !asked {
		if aim != nil {
			t.Fatalf("intent %+v has aim %+v but asks no target", in, *aim)
		}
		return
	}
	if aim == nil {
		t.Fatalf("intent %+v asks a target but has no aim", in)
	}
	if aim.Reason.IsZero() {
		t.Fatalf("intent %+v: aim has no reason", in)
	}
	want := after.optionViewsOf(after.Choice, len(after.Waiting.Options))
	want = want[:len(want)-1] // the last option cancels
	if !slices.Equal(aim.Targets, want) {
		t.Fatalf("intent %+v: aim %+v, the prompt offers %+v", in, aim.Targets, want)
	}
}

// TestRefusalFormatsWhenRead: a refusal's text is made when it is read
// (EV-48): Error and Apply's error carry it; the stored one is empty
// until then.
func TestRefusalFormatsWhenRead(t *testing.T) {
	err := refuse("R-TURN-11", "discard exactly %d loot cards", 2)
	var re *RuleError
	if !errors.As(err, &re) {
		t.Fatalf("refuse returned %T", err)
	}
	if re.Reason != "" {
		t.Errorf("Reason %q before it is read", re.Reason)
	}
	if got, want := err.Error(), "discard exactly 2 loot cards (R-TURN-11)"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	if out := withReason(err); out != err || re.Reason != "discard exactly 2 loot cards" { //nolint:errorlint // the same error back
		t.Errorf("Reason %q after withReason", re.Reason)
	}
}
