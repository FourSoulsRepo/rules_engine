package r

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// outcomeOf is what option card of the open replacement order gives, as
// the chooser p sees it.
func outcomeOf(t *testing.T, tb *enginetest.Table, p engine.PlayerID, card string) *engine.OutcomeView {
	t.Helper()
	w := tb.G.Prompt()
	i := slices.Index(tb.Options(), card)
	if w.Purpose != engine.ChooseReplacement || w.Player != p || i < 0 {
		t.Fatalf("prompt %+v, options %v; want player %d to order the replacements, %s among them", w, tb.Options(), p, card)
	}
	return tb.G.View(engine.Viewer{Kind: engine.ViewPlayer, Player: p}).Options[i].Outcome
}

// Equality: "instead each player gains that much ¢." Counterfeit Penny:
// "gain that much +1¢ instead", for its player only (R-ABIL-33). A Dime
// is 10¢: penny first, each gains 11; Equality first, each gains 10 and
// the penny's player 11. The outcome names who gains (37.26).
func TestOutcomeOfEqualityNamesEachPlayer(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Items: []engine.CardRef{"counterfeit_penny"}, Hand: []engine.CardRef{"a_dime"}}, seat("cain")},
		Monsters: []engine.CardRef{"fatty", "fly"},
		Rooms:    []engine.CardRef{"equality"},
	})
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "a_dime")}}); err != nil {
		t.Fatal(err)
	}
	tb.UntilChoose()
	cents := func(p engine.PlayerID, n int) engine.OutcomeAction {
		return engine.OutcomeAction{Kind: engine.ActGainCents, Player: p, Amount: n}
	}
	for card, want := range map[string][]engine.OutcomeAction{
		"counterfeit_penny": {cents(0, 11), cents(1, 11)},
		"equality":          {cents(0, 11), cents(1, 10)},
	} {
		if o := outcomeOf(t, tb, 0, card); o == nil || !slices.Equal(o.Actions, want) || o.Again || len(o.Offers) > 0 || o.Declined != nil {
			t.Errorf("%s first: outcome %+v, want %+v and nothing to decline", card, o, want)
		}
	}
}

// With Equality first, Cain orders his own two cards for his share
// (R-ABIL-33: the affected player): the view says it is his pick, not
// the chooser's (37.26).
func TestOutcomeSaysWhoOrdersTheRest(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Items: []engine.CardRef{"counterfeit_penny"}, Hand: []engine.CardRef{"a_dime"}},
			seat("cain", "counterfeit_penny", "bum_bo"),
		},
		Monsters: []engine.CardRef{"fatty", "fly"},
		Rooms:    []engine.CardRef{"equality"},
	})
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "a_dime")}}); err != nil {
		t.Fatal(err)
	}
	tb.UntilChoose()
	if o := outcomeOf(t, tb, 0, "equality"); o == nil || !o.Again || o.AgainBy == nil || *o.AgainBy != 1 {
		t.Errorf("Equality first: outcome %+v, want Cain (1) to order the rest", o)
	}
}
