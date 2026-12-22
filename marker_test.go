package rulesengine

import (
	"reflect"
	"testing"
)

// CardNumbers lists what a card prints (ADR 046 items 3, 4, 6): the
// expected lists are the numbers of each made-up card's text.
func TestCardNumbers(t *testing.T) {
	cases := []struct {
		name string
		d    CardDef
		want []Number
	}{{
		// "+1 ATK. Each time you deal combat damage, deal 1 damage."
		name: "a stat and a block",
		d: CardDef{
			Statics:   []Static{YouHave(StatPlayerATK, 1)},
			Abilities: []Ability{{Kind: Triggered, Effects: []Effect{DealDamage(1, 0)}}},
		},
		want: []Number{{Kind: NumDamage, Value: 1}, {Kind: NumStat, Value: 1, Stat: StatPlayerATK}},
	}, {
		// "-1 DC": the number is 1, its sign stays on the card.
		name: "a minus stat",
		d:    CardDef{Statics: []Static{MonstersHave(StatMonsterDC, -1)}},
		want: []Number{{Kind: NumStat, Value: 1, Stat: StatMonsterDC}},
	}, {
		// A flag stat prints no number: "others can't play loot".
		name: "a flag stat",
		d:    CardDef{Statics: []Static{YouHave(StatLockOthers, 1)}},
	}, {
		// "1-3: Loot 1. 4-6: Gain 3¢.": 2 and 5 sit inside ranges.
		name: "roll ranges",
		d: CardDef{Abilities: []Ability{{Kind: Activated, Effects: []Effect{
			Roll(RollTable{}.Results(1, 3, Loot(1)).Results(4, 6, GainCents(3))),
		}}}},
		want: []Number{
			{Kind: NumRoll, Value: 1},
			{Kind: NumLoot, Value: 1},
			{Kind: NumRoll, Value: 3},
			{Kind: NumRoll, Value: 4},
			{Kind: NumCents, Value: 3},
			{Kind: NumRoll, Value: 6},
		},
	}, {
		// "Roll: deal damage equal to the result." prints no number.
		name: "equal to the roll",
		d: CardDef{Abilities: []Ability{{Kind: Activated, Effects: []Effect{
			Roll(EqualToRoll(func(r int) []Effect { return []Effect{DealDamage(r, 0)} })),
		}}}},
	}, {
		// "Pay 3¢: play an additional loot card.": "an additional" is no 3.
		name: "a cost and an unprinted block",
		d:    CardDef{Abilities: []Ability{{Kind: Activated, Costs: []Cost{PayCents(3)}, Effects: []Effect{Unprinted(AddLootPlays(1))}}}},
		want: []Number{{Kind: NumText, Value: 3}},
	}, {
		// "Each time a player rolls a 6, …" and a number the code reads.
		name: "a trigger and the card's own",
		d: CardDef{
			Abilities: []Ability{{Kind: Triggered, Trigger: OnRollOf(6)}},
			Numbers:   []Number{{Kind: NumText, Value: 2}},
		},
		want: []Number{{Kind: NumRoll, Value: 6}, {Kind: NumText, Value: 2}},
	}}
	for _, tc := range cases {
		if got := CardNumbers(tc.d); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: CardNumbers %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// A marker changes a number by its kind, stat and value; a minus
// number keeps its sign (ADR 046 item 4).
func TestNumberNow(t *testing.T) {
	g := &Game{Markers: []Marker{{Object: 5, Kind: NumStat, Stat: StatMonsterDC, From: 1, To: 2}}}
	dc := Number{Kind: NumStat, Value: -1, Stat: StatMonsterDC}
	if got := g.NumberNow(5, dc); got != -2 {
		t.Errorf("-1 DC marked 1 to 2 reads %d, want -2", got)
	}
	if got := g.NumberNow(5, Number{Kind: NumStat, Value: 1, Stat: StatPlayerATK}); got != 1 {
		t.Errorf("+1 ATK, another stat, reads %d, want 1", got)
	}
	if got := g.Num(6, NumStat, 1); got != 1 {
		t.Errorf("another object reads %d, want 1", got)
	}
}
