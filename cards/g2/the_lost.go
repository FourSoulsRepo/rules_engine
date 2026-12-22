package g2

import engine "github.com/FourSoulsRepo/rules_engine"

// The card's own lines; their words are in en.json (ADR 021).
var (
	theLostRechargeWhichCharacter = engine.NewKey("card.the_lost.recharge_which_character")
)

// The Lost (Character Card)
//
//	{Tap Effect}Play an additional loot card this turn.
//	At the end of your turn, recharge up to 1 character.
var theLost = engine.CardDef{
	Ref:          "the_lost",
	Kind:         engine.CharacterCard,
	Copies:       1,
	HP:           1,
	ATK:          1,
	Soul:         1,
	StartingItem: "holy_mantle",
	Tap:          true,
	Abilities: []engine.Ability{
		extraLoot,
		{
			Kind:    engine.Triggered,
			Text:    "At the end of your turn, recharge up to 1 character.",
			Trigger: engine.AtEndOfYourTurn(),
			Effects: []engine.Effect{rechargeUpToCharacters(1)},
		},
	},
}

// rechargeUpToCharacters: "recharge up to n characters", one at a time.
// The n reads through markers: a question for each character it may
// come to (up to 6); one past the count, or after "none", has no
// options and is never asked.
func rechargeUpToCharacters(n int) engine.Effect {
	qs := make([]engine.Question, max(n, 6))
	for i := range qs {
		qs[i] = engine.Question{Text: theLostRechargeWhichCharacter, Options: func(c *engine.Ctx, a []int) []engine.Msg {
			left, ok := charactersLeft(c.G, a[:i])
			if !ok || i >= c.Num(engine.NumText, n) {
				return nil
			}
			var out []engine.Msg
			for _, id := range left {
				out = append(out, engine.CardOption(c.G.Object(id).Card))
			}
			return append(out, engine.AskNone.Msg())
		}}
	}
	return engine.Numbered(engine.Ask(func(c *engine.Ctx, a []int) {
		for j := range a {
			left, ok := charactersLeft(c.G, a[:j])
			if !ok || a[j] < 0 || a[j] >= len(left) {
				return
			}
			c.G.Recharge(left[a[j]])
		}
	}, qs...), engine.Number{Kind: engine.NumText, Value: n})
}

// charactersLeft lists the living players' characters not picked by
// the answers so far; false once an answer picked none.
func charactersLeft(g *engine.Game, a []int) ([]engine.ObjectID, bool) {
	var left []engine.ObjectID
	for _, p := range livingPlayers(g, engine.NoPlayer) {
		left = append(left, g.Players[p].Character)
	}
	for _, i := range a {
		if i < 0 || i >= len(left) {
			return nil, false
		}
		left = append(left[:i:i], left[i+1:]...)
	}
	return left, true
}
