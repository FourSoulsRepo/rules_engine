package r

import (
	"reflect"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// A card question names a printed number as it reads now (32.11):
// as printed, or as Magic Marker changed it ("Change a number in the
// effect text of a card in play … by 1 till end of turn": card
// magic_marker, ADR 046).

// wantQuestion fails unless the open question is want, values too.
func wantQuestion(t *testing.T, g *engine.Game, want engine.Msg) {
	t.Helper()
	w := g.Prompt()
	if w.Kind != engine.PromptChoose {
		t.Fatalf("no question is open: %+v", w)
	}
	if !reflect.DeepEqual(w.Text, want) {
		t.Fatalf("question %s %+v, want %s %+v", w.Text.Key, w.Text.Args, want.Key, want.Args)
	}
}

// markOn changes the printed number n of id by delta, as Magic Marker
// does, and fails if nothing changed.
func markOn(t *testing.T, g *engine.Game, id engine.ObjectID, n engine.Number, delta int) {
	t.Helper()
	g.MarkNumber(id, n, delta)
	if got := g.NumberNow(id, n); got != n.Value+delta {
		t.Fatalf("%s %+v marked by %d reads %d", g.Object(id).Card, n, delta, got)
	}
}

// slotTop is the top card of slot i of slots.
func slotTop(t *testing.T, slots []engine.Slot, i int) engine.ObjectID {
	t.Helper()
	id, ok := slots[i].TopOf()
	if !ok {
		t.Fatalf("slot %d is empty", i+1)
	}
	return id
}

// untilQuestion throws and passes until a question opens.
func untilQuestion(tb *enginetest.Table) {
	tb.T.Helper()
	for range 200 {
		tb.ThrowPending()
		w := tb.G.Prompt()
		switch w.Kind {
		case engine.PromptChoose:
			return
		case engine.PromptPriority:
			tb.Pass(int(w.Player))
		default:
			tb.T.Fatalf("no question, the game waits for %+v", w)
		}
	}
	tb.T.Fatal("no question opened")
}

// endTurnUntilStack ends the active player's turn and passes until the
// next turn's start trigger waits on the stack. A marker ends at end of
// turn, so a test marks only then, as Magic Marker played in response.
func endTurnUntilStack(tb *enginetest.Table) {
	tb.T.Helper()
	if _, err := tb.G.Apply(engine.Intent{Player: tb.G.Turn.Active, Kind: engine.IntentEndTurn}); err != nil {
		tb.T.Fatal(err)
	}
	for range 200 {
		tb.ThrowPending()
		w := tb.G.Prompt()
		if len(tb.G.Stack) > 0 && w.Kind == engine.PromptPriority {
			return
		}
		if w.Kind != engine.PromptPriority {
			tb.T.Fatalf("no trigger on the stack, the game waits for %+v", w)
		}
		tb.Pass(int(w.Player))
	}
	tb.T.Fatal("no trigger came")
}

// attackUntilQuestion attacks monster with these rolls and runs to the
// first question after the monster is chosen.
func attackUntilQuestion(tb *enginetest.Table, monster engine.CardRef, rolls ...int) {
	tb.T.Helper()
	tb.G.ForceRolls(rolls...)
	if _, err := tb.G.Apply(engine.Intent{Player: tb.G.Turn.Active, Kind: engine.IntentAttack}); err != nil {
		tb.T.Fatal(err)
	}
	untilQuestion(tb)
	tb.Choose(string(monster))
	untilQuestion(tb)
}

// TestMarkedHolyGreedlingAsksGain4: Isaac plays the real Magic Marker on
// Holy Greedling's 3 ("may gain 3¢": card holy_greedling) and makes it
// a 4; he kills the Fly (1¢: card fly). The question says 4¢, and yes
// gains 4¢ more: 5¢.
func TestMarkedHolyGreedlingAsksGain4(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Hand: []engine.CardRef{"magic_marker"}}, seat("cain")},
		Monsters: []engine.CardRef{"holy_greedling", "fly"},
	})
	tb.Play(0, "magic_marker", "holy_greedling", "ask.number.cents 3", "ask.plus_one")
	attackUntilQuestion(tb, "fly", 6)
	wantQuestion(t, tb.G, holyGreedlingGainN.Msg(engine.N("n", 4)))
	tb.Settle("ask.yes")
	if got := tb.G.Players[0].Cents; got != 5 {
		t.Errorf("Isaac has %d¢, want 5 (1¢ Fly + 4¢)", got)
	}
}

// TestHolyGreedlingAsksGain3: unmarked, the question names the printed
// 3 (card holy_greedling).
func TestHolyGreedlingAsksGain3(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac"), seat("cain")},
		Monsters: []engine.CardRef{"holy_greedling", "fly"},
	})
	attackUntilQuestion(tb, "fly", 6)
	wantQuestion(t, tb.G, holyGreedlingGainN.Msg(engine.N("n", 3)))
}

// TestMarkedLodestoneAsksMinus2DC: Lodestone's "-1 DC" (card lodestone)
// made a -2: the question says -2.
func TestMarkedLodestoneAsksMinus2DC(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Items: []engine.CardRef{"lodestone"}}, seat("cain")},
		Monsters: []engine.CardRef{"leech", "fly"},
		Stack:    []engine.SituationStack{{DiceRoll: 3, Owner: 0}},
	})
	markOn(t, tb.G, tb.Find(0, "lodestone"), engine.Number{Kind: engine.NumStat, Value: 1, Stat: engine.StatMonsterDC}, 1)
	tb.UntilChoose()
	wantQuestion(t, tb.G, lodestoneWhichMonsterGains.Msg(engine.N("n", -2)))
}

// TestMarkedRedGhostAsks2Damage: Red Ghost's "takes 1 damage" (card
// red_ghost) made a 2: the question says 2, and Samson takes 2.
func TestMarkedRedGhostAsks2Damage(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac"), seat("cain"), seat("samson")},
		Monsters: []engine.CardRef{"red_ghost"},
	})
	ghost := slotTop(t, tb.G.Monsters, 0)
	markOn(t, tb.G, ghost, engine.Number{Kind: engine.NumDamage, Value: 1}, 1)
	tb.G.DealDamageTo(engine.Target{Object: ghost}, 1, 0, 0)
	tb.UntilChoose()
	wantQuestion(t, tb.G, redGhostWhichPlayerTakes.Msg(engine.N("n", 2)))
	tb.Settle("player 3 (samson)")
	if got := tb.G.Players[2].Damage; got != 2 {
		t.Errorf("Samson has %d damage, want 2", got)
	}
}

// TestMarkedKeepersBargainAsksGain2: "Each other player may choose to
// gain 1¢" (card keepers_bargain) with its 1 made a 2: Cain is asked
// about 2¢.
func TestMarkedKeepersBargainAsksGain2(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "isaac", Items: []engine.CardRef{"keepers_bargain"}}, seat("cain")},
	})
	markOn(t, tb.G, tb.Find(0, "keepers_bargain"), engine.Number{Kind: engine.NumCents, Value: 1}, 1)
	tb.Start(0, "keepers_bargain", 0)
	tb.UntilChoose()
	wantQuestion(t, tb.G, keepersBargainGainNThey.Msg(engine.N("n", 2)))
}

// TestMarkedHandMeDownsAsksLoot2: "Each other player may choose to loot
// 1" (card hand_me_downs) with its 1 made a 2: Cain is asked about 2.
func TestMarkedHandMeDownsAsksLoot2(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "isaac", Items: []engine.CardRef{"hand_me_downs"}}, seat("cain")},
	})
	markOn(t, tb.G, tb.Find(0, "hand_me_downs"), engine.Number{Kind: engine.NumLoot, Value: 1}, 1)
	tb.Start(0, "hand_me_downs", 0)
	tb.UntilChoose()
	wantQuestion(t, tb.G, handMeDownsLootNIf.Msg(engine.N("n", 2)))
}

// TestMarkedSpelunkerHatAsksTop2: "look at the top 3 cards" (card
// spelunker_hat) made a 2: the question says 2.
func TestMarkedSpelunkerHatAsksTop2(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{seat("cain"), {Character: "isaac", Items: []engine.CardRef{"spelunker_hat"}}},
	})
	endTurnUntilStack(tb)
	markOn(t, tb.G, tb.Find(1, "spelunker_hat"), engine.Number{Kind: engine.NumText, Value: 3}, -1)
	untilQuestion(tb)
	wantQuestion(t, tb.G, spelunkerHatLookAtThe.Msg(engine.N("n", 2)))
}

// TestMarkedPlanetariumAsksGain2: "may gain +1 treasure" (card
// planetarium) made a 2: Cain is asked about 2.
func TestMarkedPlanetariumAsksGain2(t *testing.T) {
	tb := roomTable(t, "planetarium")
	endTurnUntilStack(tb)
	markOn(t, tb.G, slotTop(t, tb.G.Rooms, 0), engine.Number{Kind: engine.NumText, Value: 1}, 1)
	untilQuestion(tb)
	wantQuestion(t, tb.G, planetariumGainNTreasure.Msg(engine.N("n", 2)))
}

// TestMarkedMirrorPaysDownTo2: "pay HP until they have 1 HP" (card
// the_mirror) made a 2: Cain is asked about 2, and keeps his 2 HP
// (card cain: 2 HP) where the printed 1 takes him to 1.
func TestMarkedMirrorPaysDownTo2(t *testing.T) {
	tb := roomTable(t, "the_mirror")
	endTurnUntilStack(tb)
	markOn(t, tb.G, slotTop(t, tb.G.Rooms, 0), engine.Number{Kind: engine.NumText, Value: 1}, 1)
	untilQuestion(tb)
	wantQuestion(t, tb.G, theMirrorPayHpDown.Msg(engine.N("n", 2)))
	tb.Settle("ask.yes")
	if got := tb.G.PlayerHP(1); got != 2 {
		t.Errorf("Cain has %d HP, want 2", got)
	}
}
