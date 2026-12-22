package cardkit

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// TestPicks: cards picked one at a time, each answer an index into what
// is left after the answers before it (PickQuestions). An answer that
// picked none ends the picks.
func TestPicks(t *testing.T) {
	ids := []engine.ObjectID{10, 20, 30, 40}
	for _, tc := range []struct {
		picks        []int
		picked, left []engine.ObjectID
	}{
		{nil, nil, []engine.ObjectID{10, 20, 30, 40}},
		{[]int{1}, []engine.ObjectID{20}, []engine.ObjectID{10, 30, 40}},
		{[]int{1, 1}, []engine.ObjectID{20, 30}, []engine.ObjectID{10, 40}},
		{[]int{3, 0, -1, -1}, []engine.ObjectID{40, 10}, nil},
		{[]int{-1, 0}, nil, nil},
	} {
		if got := Picked(ids, tc.picks); !slices.Equal(got, tc.picked) {
			t.Errorf("Picked(%v) = %v, want %v", tc.picks, got, tc.picked)
		}
		if got := LeftAfter(ids, tc.picks); !slices.Equal(got, tc.left) {
			t.Errorf("LeftAfter(%v) = %v, want %v", tc.picks, got, tc.left)
		}
	}
	if !slices.Equal(ids, []engine.ObjectID{10, 20, 30, 40}) {
		t.Errorf("ids changed to %v", ids)
	}
}

// TestListing: May and ForRoller list the printed numbers of the
// effects they run in their closures (ADR 046); with none they list
// nothing. "you may gain 3¢" prints a 3; "they loot 1" a 1.
func TestListing(t *testing.T) {
	q := AskPutBottom // any question
	for _, tc := range []struct {
		name string
		e    engine.Effect
		want []engine.Number
	}{
		{"may gain 3¢", May(q, engine.GainCents(3)), []engine.Number{{Kind: engine.NumCents, Value: 3}}},
		{"they loot 1", ForRoller(engine.Loot(1)), []engine.Number{{Kind: engine.NumLoot, Value: 1}}},
		{"they discard a loot card", RollerDiscards, nil},
		{"may, an additional loot", May(q, engine.Unprinted(engine.AddLootPlays(1))), nil},
		{"discard 2 loot cards", DiscardLoot(2), []engine.Number{{Kind: engine.NumText, Value: 2}}},
		{"discard x loot cards", DiscardX(2), nil},
	} {
		if got := NumbersIn(tc.e); !slices.Equal(got, tc.want) {
			t.Errorf("%s: numbers %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// TestAdditional: "an additional time" prints no number, so the static
// lists none, yet still gives 1 (ADR 046 item 4).
func TestAdditional(t *testing.T) {
	d := engine.CardDef{Statics: []engine.Static{Additional(engine.StatAttacks)}}
	if got := engine.CardNumbers(d); len(got) != 0 {
		t.Errorf("CardNumbers = %+v, want none", got)
	}
	if v := d.Statics[0].Value(nil, 0); v != 1 {
		t.Errorf("Value = %d, want 1", v)
	}
}
