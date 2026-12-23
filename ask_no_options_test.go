package rulesengine

import (
	"slices"
	"testing"
)

// gotAnswers are the answers the "asker" card's effect was given.
var gotAnswers []int

// askerSet has an item with three questions: one with no options, one
// picked at random with no options, then one with two options.
var askerSet = CardSet{Name: "asker", Cards: []CardDef{
	{Ref: "asker", Kind: TreasureCard, Outside: true, Tap: true, Abilities: []Ability{{
		Kind: Activated, Text: "↷: Ask three questions.",
		Costs: []Cost{Tap()},
		Effects: []Effect{Ask(func(_ *Ctx, a []int) { gotAnswers = slices.Clone(a) },
			Question{Options: func(*Ctx, []int) []Msg { return nil }},
			Question{Random: true, Options: func(*Ctx, []int) []Msg { return nil }},
			Question{Options: func(*Ctx, []int) []Msg { return []Msg{PlayerOption(0), PlayerOption(1)} }},
		)},
	}}},
}}

// TestAskAnswerIsNegativeOnlyWithNoOptions pins when an effect sees a
// negative answer (EV-38): a question with no options is skipped and its
// answer is -1, a random one too; it is not asked, so the next question
// is. A player's answer is always an option's index: Apply refuses any
// other (prompt.go, IntentChoose). So the cards' `a[i] < 0` guards run
// exactly when a question had nothing to offer, e.g. "steal an item"
// from a player with none.
func TestAskAnswerIsNegativeOnlyWithNoOptions(t *testing.T) {
	gotAnswers = nil
	g, err := BuildTable(SituationSetup{Players: []SituationPlayer{{Character: "hero_a", Items: []CardRef{"asker"}}, {Character: "hero_b"}}}, testSet, askerSet)
	if err != nil {
		t.Fatal(err)
	}
	var asker ObjectID
	for _, id := range g.Players[0].InPlay {
		if g.Object(id).Card == "asker" {
			asker = id
		}
	}
	if _, err := g.Apply(Intent{Player: 0, Kind: IntentActivate, Objects: []ObjectID{asker}}); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		if w := g.Prompt(); w.Kind == PromptChoose {
			break
		}
		if _, err := g.Apply(Intent{Player: g.Prompt().Player, Kind: IntentPass}); err != nil {
			t.Fatal(err)
		}
	}
	w := g.Prompt()
	if w.Kind != PromptChoose || len(w.Options) != 2 {
		t.Fatalf("prompt %+v, want the third question with its 2 options", w)
	}
	for _, bad := range []int{-1, 2} {
		if _, err := g.Apply(Intent{Player: w.Player, Kind: IntentChoose, Choice: bad}); err == nil {
			t.Errorf("answer %d was accepted", bad)
		}
	}
	if _, err := g.Apply(Intent{Player: w.Player, Kind: IntentChoose, Choice: 1}); err != nil {
		t.Fatal(err)
	}
	if want := []int{-1, -1, 1}; !slices.Equal(gotAnswers, want) {
		t.Errorf("answers %v, want %v", gotAnswers, want)
	}
}
