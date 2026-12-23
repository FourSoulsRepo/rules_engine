package b2

import (
	"reflect"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// A card question names a printed number as it reads now (32.11):
// as printed, or as Magic Marker changed it ("Change a number in the
// effect text of a card in play … by 1 till end of turn": card
// magic_marker, ADR 046). Magic Marker is a Requiem card, so these
// tests change the number with Game.MarkNumber, as its effect does.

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

// TestMarkedSacredHeartAsksTheNewNumbers: "When you would roll a 1, you
// may change the result to a 6" (card sacred_heart) with its 1 made a
// 2 and its 6 a 5: a roll of 2 asks "Change the 2 to a 5?".
func TestMarkedSacredHeartAsksTheNewNumbers(t *testing.T) {
	tb := ownRoll(t, 2, seat("isaac", "sacred_heart"), seat("cain"))
	heart := tb.Find(0, "sacred_heart")
	mark(t, tb, heart, engine.Number{Kind: engine.NumRoll, Value: 1}, 1)
	mark(t, tb, heart, engine.Number{Kind: engine.NumText, Value: 6}, -1)
	untilQuestion(tb)
	wantQuestion(t, tb.G, sacredHeartChangeTheN.Msg(engine.N("roll", 2), engine.N("n", 5)))
}

// TestSacredHeartAsksThePrintedNumbers: unmarked, a roll of 1 asks
// "Change the 1 to a 6?" (card sacred_heart), as before 32.11.
func TestSacredHeartAsksThePrintedNumbers(t *testing.T) {
	tb := ownRoll(t, 1, seat("isaac", "sacred_heart"), seat("cain"))
	untilQuestion(tb)
	wantQuestion(t, tb.G, sacredHeartChangeTheN.Msg(engine.N("roll", 1), engine.N("n", 6)))
}

// TestMarkedMomsBoxAsksLoot2: "you may loot 1" (card moms_box) made a 2.
func TestMarkedMomsBoxAsksLoot2(t *testing.T) {
	tb := ownRoll(t, 4, seat("isaac", "moms_box"), seat("cain"))
	mark(t, tb, tb.Find(0, "moms_box"), engine.Number{Kind: engine.NumLoot, Value: 1}, 1)
	untilQuestion(tb)
	wantQuestion(t, tb.G, momsBoxLootNThen.Msg(engine.N("n", 2)))
}

// TestMarkedMomsRazorAsks2Damage: "you may deal 1 damage to them" (card
// moms_razor) made a 2.
func TestMarkedMomsRazorAsks2Damage(t *testing.T) {
	tb := ownRoll(t, 6, seat("isaac", "moms_razor"), seat("cain"))
	mark(t, tb, tb.Find(0, "moms_razor"), engine.Number{Kind: engine.NumDamage, Value: 1}, 1)
	untilQuestion(tb)
	wantQuestion(t, tb.G, momsRazorDealNDamage.Msg(engine.N("n", 2)))
}

// TestMarkedSleightOfHandAsksTop4: "Look at the top 5 cards of a deck"
// (card sleight_of_hand) made a 4.
func TestMarkedSleightOfHandAsksTop4(t *testing.T) {
	tb := itemTable(t, items("sleight_of_hand"))
	mark(t, tb, tb.Find(0, "sleight_of_hand"), engine.Number{Kind: engine.NumText, Value: sleightCards}, -1)
	tb.Start(0, "sleight_of_hand", 0)
	untilQuestion(tb)
	wantQuestion(t, tb.G, sleightOfHandLookAtThe.Msg(engine.N("n", 4)))
}

// TestGreedlingAsksWhoLoses7: Greedling's 7 (card greedling) is above 6,
// so Magic Marker can't change it (R-ABIL-39, 19.285); the question
// names the 7.
// Isaac (1 ATK) hits it twice (HP 2, DC 5: card greedling).
func TestGreedlingAsksWhoLoses7(t *testing.T) {
	tb := monsterTable(t, []engine.CardRef{"greedling", "fly"}, seat("isaac"), seat("cain"))
	tb.G.ForceRolls(6, 6)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	untilQuestion(tb)
	tb.Choose("greedling")
	untilQuestion(tb)
	wantQuestion(t, tb.G, greedlingWhoLosesN.Msg(engine.N("n", 7)))
}
