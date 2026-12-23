package r

// Interaction tests for S-DCR rulings that need a response mid-stack,
// which situation files can't place (ADR 034). Each test names its
// S-DCR row in docs/rules/open-questions.md.

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/b2"
	"github.com/FourSoulsRepo/rules_engine/cards/fsp2"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// driveUntil passes priority, throws dice and answers choose prompts
// with labels, in order, one move at a time, until done holds.
func driveUntil(tb *enginetest.Table, done func() bool, labels ...string) {
	tb.T.Helper()
	for range 50 {
		if done() {
			return
		}
		switch w := tb.G.Prompt(); w.Kind {
		case engine.PromptChoose:
			if len(labels) == 0 {
				tb.T.Fatalf("a question with no label left: %v", tb.Options())
			}
			tb.Choose(labels[0])
			labels = labels[1:]
		case engine.PromptPriority:
			tb.Pass(int(w.Player))
		case engine.PromptThrow:
			tb.ThrowPending()
		default:
			tb.T.Fatalf("the game waits for %v", w.Kind)
		}
	}
	tb.T.Fatal("the state never came")
}

// passTo passes priority until player p holds it.
func passTo(tb *enginetest.Table, p engine.PlayerID) {
	tb.T.Helper()
	for range 10 {
		w := tb.G.Prompt()
		if w.Kind == engine.PromptPriority && w.Player == p {
			return
		}
		if w.Kind != engine.PromptPriority {
			tb.T.Fatalf("the game waits for %v", w.Kind)
		}
		tb.Pass(int(w.Player))
	}
	tb.T.Fatalf("player %d never got priority", p)
}

// onStack reports whether a stack item matches.
func onStack(g *engine.Game, ok func(engine.StackItem) bool) bool {
	return slices.ContainsFunc(g.Stack, ok)
}

// S-DCR #85 (Yuggy): a monster at 0 HP ends the attack, so Gello can't
// choose it; healing it then would not save it anyway (S-DIS row 16).
// Isaac's 6 brings the Fly to 0 HP; with its death on the stack the
// Harlot may not use Gello on it.
func TestRulingGelloNotOnAMonsterAtZeroHP(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac"), seat("the_harlot", "gello")},
		Monsters: []engine.CardRef{"fly", "leech"},
		Rolls:    []int{6},
	})
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	death := func(it engine.StackItem) bool { return it.Kind == engine.StackDeath }
	driveUntil(tb, func() bool { return onStack(tb.G, death) }, "fly")
	passTo(tb, 1)
	tb.Refused(1, "gello", 0)
	tb.Settle()
	if !tb.G.Object(tb.Find(1, "gello")).Charged {
		t.Error("Gello was used")
	}
}

// S-DCR #88 (Sevenut): a roll ability's results are triggered abilities
// (R-ABIL-24), so Dead Weight cancels them. Cain cancels the result of
// Isaac's Mystery Sack (a 3: gain 4¢) and of Pandora's Box (a 5: gain
// 9¢); Isaac gains nothing.
func TestRulingDeadWeightCancelsARollResult(t *testing.T) {
	for _, tc := range []struct {
		item  engine.CardRef
		roll  int
		label string // the trigger's option: its card and text
	}{
		{"mystery_sack", 3, "mystery_sack: ↷: Roll- 1-2: Loot 1. 3-4: Gain 4¢."},
		{"pandoras_box", 5, "pandoras_box: ↷: Destroy this. If you do, roll- 1: Gain 1¢. 2: Gain 6¢. 3: Kill a monster. 4: Loot 3. 5: Gain 9¢. 6: This becomes a soul. Gain it."},
	} {
		t.Run(string(tc.item), func(t *testing.T) {
			tb := setup(t, engine.SituationSetup{
				Players:  []engine.SituationPlayer{seat("isaac", tc.item), seat("cain", "dead_weight")},
				Monsters: []engine.CardRef{"fly", "leech"},
				Rolls:    []int{tc.roll},
			})
			if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentActivate, Objects: []engine.ObjectID{tb.Find(0, tc.item)}}); err != nil {
				t.Fatal(err)
			}
			result := func(it engine.StackItem) bool { return it.Kind == engine.StackTrigger && it.Card == tc.item }
			driveUntil(tb, func() bool { return onStack(tb.G, result) })
			passTo(tb, 1)
			if _, err := tb.G.Apply(engine.Intent{Player: 1, Kind: engine.IntentActivate, Objects: []engine.ObjectID{tb.Find(1, "dead_weight")}}); err != nil {
				t.Fatalf("Dead Weight refused: %v", err)
			}
			tb.Settle(tc.label)
			if c := tb.G.Players[0].Cents; c != 0 {
				t.Errorf("Isaac's cents %d, want 0: the result was cancelled", c)
			}
		})
	}
}

// S-DCR #90 (Yuggy): priority does not pass in the room step, except
// for a room's triggered ability (R-TURN-17). Isaac killed the Fly and
// puts Blessing Of Greed into discard as his turn ends; Dice Room's
// "enters play" trigger goes on the stack, and Cain gets priority.
func TestRulingDiceRoomTriggerPassesPriority(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac"), seat("cain")},
		Monsters: []engine.CardRef{"fly", "leech"},
		Rooms:    []engine.CardRef{"blessing_of_greed"},
		Decks:    map[string][]engine.CardRef{"room": {"dice_room_1"}},
	})
	tb.Attack("fly", 6)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentEndTurn}); err != nil {
		t.Fatal(err)
	}
	room := func(it engine.StackItem) bool { return it.Kind == engine.StackTrigger && it.Card == "dice_room_1" }
	driveUntil(tb, func() bool { return onStack(tb.G, room) }, "blessing_of_greed")
	passTo(tb, 1)
}

// S-DCR #104 (Blacknenko, after Yuggy's #103): nobody has priority
// after the room step (R-TURN-11), so the turn's loot play is gone once
// the room changed. Isaac killed the Fly and puts Blessing Of Greed into
// discard as his turn ends; Laser Eye!, with no "enters play" trigger,
// takes its slot, and no one gets priority before Cain's turn.
func TestRulingNoPriorityAfterTheRoomStep(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Hand: []engine.CardRef{"a_penny"}}, seat("cain")},
		Monsters: []engine.CardRef{"fly", "leech"},
		Rooms:    []engine.CardRef{"blessing_of_greed"},
		Decks:    map[string][]engine.CardRef{"room": {"laser_eye"}},
	})
	tb.Attack("fly", 6)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentEndTurn}); err != nil {
		t.Fatal(err)
	}
	labels := []string{"blessing_of_greed"}
	for range 100 {
		if tb.G.Turn.Active == 1 {
			break
		}
		switch w := tb.G.Prompt(); w.Kind {
		case engine.PromptChoose:
			if len(labels) == 0 {
				t.Fatalf("a question with no label left: %v", tb.Options())
			}
			tb.Choose(labels[0])
			labels = labels[1:]
		case engine.PromptPriority:
			if s := tb.G.Turn.Step; s == engine.StepHandSize || s == engine.StepRoom || s == engine.StepCleanup {
				t.Fatalf("player %d has priority in step %d of Isaac's turn", w.Player, s)
			}
			tb.Pass(int(w.Player))
		case engine.PromptThrow:
			tb.ThrowPending()
		default:
			t.Fatalf("the game waits for %v", w.Kind)
		}
	}
	if tb.G.Turn.Active != 1 {
		t.Fatal("Cain's turn never came")
	}
	if len(labels) != 0 {
		t.Fatal("Blessing Of Greed was never offered for the room step")
	}
	if id, ok := tb.G.Rooms[0].TopOf(); !ok || tb.G.Object(id).Card != "laser_eye" {
		t.Error("Laser Eye! is not the room")
	}
}

// S-DCR #168 (Yuggy): Red Candle creates a lasting effect whose
// triggered ability still belongs to Red Candle, so Dead Weight may
// cancel it as "the triggered ability of a non-eternal item". Isaac
// uses Red Candle on 3 and rolls a 3 with Mystery Sack; Cain cancels
// the candle's trigger: the Fly takes no damage, and the sack's 4¢
// still comes.
func TestRulingDeadWeightCancelsRedCandle(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac", "red_candle", "mystery_sack"), seat("cain", "dead_weight")},
		Monsters: []engine.CardRef{"fly", "fatty"},
		Rolls:    []int{3},
	}, b2.Set, Set, fsp2.Set)
	tb.Activate(0, "red_candle", 0, "3")
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentActivate, Objects: []engine.ObjectID{tb.Find(0, "mystery_sack")}}); err != nil {
		t.Fatal(err)
	}
	candle := func(it engine.StackItem) bool { return it.Kind == engine.StackTrigger && it.Card == "red_candle" }
	driveUntil(tb, func() bool { return onStack(tb.G, candle) }, "mystery_sack: ↷: Roll- 1-2: Loot 1. 3-4: Gain 4¢.")
	passTo(tb, 1)
	if _, err := tb.G.Apply(engine.Intent{Player: 1, Kind: engine.IntentActivate, Objects: []engine.ObjectID{tb.Find(1, "dead_weight")}}); err != nil {
		t.Fatalf("Dead Weight refused: %v", err)
	}
	tb.Settle("red_candle: Each time the chosen number is rolled, deal 1 damage to a monster or player.")
	if fly, ok := tb.G.Monsters[0].TopOf(); !ok || tb.G.Object(fly).Card != "fly" || tb.G.Object(fly).Damage() != 0 {
		t.Error("the Fly took damage: the candle's trigger was cancelled")
	}
	if c := tb.G.Players[0].Cents; c != 4 {
		t.Errorf("Isaac's cents %d, want 4 from Mystery Sack", c)
	}
}

// S-DCR #153 (Yuggy): nothing is in play before the game starts, so
// cards put in the slots at setup don't enter play: Keeper's Box dealt
// to the shop does not expand it. A real setup deals the shop at
// random, so the test looks for a seed that deals Keeper's Box there.
func TestRulingKeepersBoxDealtAtSetup(t *testing.T) {
	for seed := range uint64(5000) {
		g, _, err := engine.NewGame(engine.Setup{Seed: seed, Players: 2, Sets: sets, Characters: []engine.CardRef{"isaac", "cain"}})
		if err != nil {
			t.Fatal(err)
		}
		dealt := slices.ContainsFunc(g.Shop, func(s engine.Slot) bool {
			top, ok := s.TopOf()
			return ok && g.Object(top).Card == "keepers_box"
		})
		if !dealt {
			continue
		}
		if n := len(g.Shop); n != 2 {
			t.Errorf("seed %d: %d shop slots, want 2: Keeper's Box did not enter play", seed, n)
		}
		return
	}
	t.Fatal("no seed dealt Keeper's Box to the shop")
}
