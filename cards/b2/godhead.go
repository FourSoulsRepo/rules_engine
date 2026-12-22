package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// The card's own lines; their words are in en.json (ADR 021).
var (
	godheadChangeItTo = engine.NewKey("card.godhead.change_it_to")
)

// Godhead (Active Treasure Card)
//
//	{Tap Effect}Change the result of a dice roll to a 1 or 6.
var godhead = engine.CardDef{
	Ref:     "godhead",
	Kind:    engine.TreasureCard,
	Copies:  1,
	Tap:     true,
	Numbers: []engine.Number{{Kind: engine.NumText, Value: 1}, {Kind: engine.NumText, Value: 6}},
	Abilities: []engine.Ability{
		{
			Kind:    engine.Activated,
			Text:    "↷: Change the result of a dice roll to a 1 or 6.",
			Costs:   []engine.Cost{engine.Tap()},
			Targets: []engine.TargetSpec{engine.Choose(engine.TargetDiceRoll)},
			Effects: []engine.Effect{engine.Ask(func(c *engine.Ctx, a []int) {
				c.G.SetRoll(c.Targets[0].StackID, godheadResults(c)[a[0]], c.Source)
			}, engine.Question{Text: godheadChangeItTo, Options: func(c *engine.Ctx, _ []int) []engine.Msg {
				r := godheadResults(c)
				return []engine.Msg{engine.DiceOption(r[0]), engine.DiceOption(r[1])}
			}})},
		},
	},
}

// godheadResults are the "1 or 6" as markers change them now (ADR 046).
func godheadResults(c *engine.Ctx) [2]int {
	return [2]int{c.Num(engine.NumText, 1), c.Num(engine.NumText, 6)}
}
