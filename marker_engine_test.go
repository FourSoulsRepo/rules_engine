package rulesengine

import "testing"

// fatigueSet has an item with Curse of Fatigue's static and its printed
// number: "You can't recharge more than 1 item during your recharge
// step." (card curse_of_fatigue, ADR 046).
var fatigueSet = CardSet{Name: "fatigue", Cards: []CardDef{{
	Ref: "fatigue", Kind: TreasureCard,
	Statics: []Static{YouHave(StatRechargeLimit, 1)},
	Numbers: []Number{{Kind: NumStat, Value: 1, Stat: StatRechargeLimit}},
}}}

// The recharge limit reads through markers (ADR 046): "more than 1
// item" asks once for the one item; marked to 2 it asks twice, and two
// of the three spent items recharge (card curse_of_fatigue).
func TestMarkedRechargeLimit(t *testing.T) {
	limit := Number{Kind: NumStat, Value: 1, Stat: StatRechargeLimit}
	for _, tc := range []struct {
		name  string
		delta int
		want  int // asks, and items recharged
	}{{"printed 1", 0, 1}, {"1 marked to 2", 1, 2}} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := BuildTable(SituationSetup{Players: []SituationPlayer{
				{Character: "hero_a", Items: []CardRef{"fatigue", "trinket", "trinket", "trinket"}},
				{Character: "hero_b"},
			}}, testSet, fatigueSet)
			if err != nil {
				t.Fatal(err)
			}
			var src ObjectID
			var spent []ObjectID
			for _, id := range g.Players[0].InPlay {
				if g.Object(id).Card == "fatigue" {
					src = id
					continue
				}
				g.Object(id).Charged = false
				spent = append(spent, id)
			}
			if tc.delta != 0 {
				g.MarkNumber(src, limit, tc.delta)
			}
			g.recharge(0)
			asks := 0
			for g.Choice != nil && g.Choice.Purpose == ChooseRecharge {
				asks++
				g.answer(0)
			}
			charged := 0
			for _, id := range spent {
				if g.Object(id).Charged {
					charged++
				}
			}
			if asks != tc.want || charged != tc.want {
				t.Errorf("%d asks and %d items recharged, want %d each", asks, charged, tc.want)
			}
		})
	}
}
