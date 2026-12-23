package rulesengine

import (
	"strings"
	"testing"
)

// TestBuildTableRefusesBrokenTables: a setup the engine could not play
// on is an error, not a table (EV-35): ¢ or damage below 0, damage past
// the player's HP (R-MECH-16 HP never goes below 0), and any other break
// CheckInvariants finds. A good table still builds.
func TestBuildTableRefusesBrokenTables(t *testing.T) {
	for _, tc := range []struct {
		name, setup, want string
	}{
		{"cents below 0", `{"players": [{"character": "hero_a", "cents": -1}, {"character": "hero_b"}]}`, "player 0 cents -1"},
		{"damage below 0", `{"players": [{"character": "hero_a"}, {"character": "hero_b", "damage": -2}]}`, "player 1 cents 0 and damage -2"},
		{"damage past the HP", `{"players": [{"character": "hero_a", "damage": 5}, {"character": "hero_b"}]}`, "player 0 damage 5 is more than their 2 HP"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := buildSetup(tc.setup)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one with %q", err, tc.want)
			}
			if g != nil {
				t.Errorf("a refused table is still returned")
			}
		})
	}
	if _, err := buildSetup(`{"players": [{"character": "hero_a", "cents": 3, "damage": 1}, {"character": "hero_b"}]}`); err != nil {
		t.Errorf("a good table fails: %v", err)
	}
}

// brokenSet has one item whose ability leaves its controller at -5¢, a
// state no rule makes: the runner must stop there (EV-35).
var brokenSet = CardSet{Name: "broken", Cards: []CardDef{
	{Ref: "minus_purse", Kind: TreasureCard, Copies: 1, Abilities: []Ability{
		{Kind: Activated, Text: "↷: Have -5¢.", Costs: []Cost{Tap()}, Effects: []Effect{EffectFunc(func(c *Ctx) { c.G.Players[c.Controller].Cents = -5 })}},
	}},
}}

// TestRunSituationChecksInvariantsEachStep: a step that breaks an
// invariant is an error that names the step, so a card bug never hides
// behind checks that still match (EV-35).
func TestRunSituationChecksInvariantsEachStep(t *testing.T) {
	data := `{"sets": ["test", "broken"],
		"setup": {"players": [{"character": "hero_a", "items": ["minus_purse"]}, {"character": "hero_b"}], "active": 0},
		"steps": [{"player": 0, "kind": "pass"}, {"player": 0, "kind": "activate", "card": "minus_purse"}],
		"expect": {"allowed": true}}`
	_, err := RunSituation([]byte(data), testSet, brokenSet)
	if err == nil || !strings.Contains(err.Error(), "step 2 (activate minus_purse)") || !strings.Contains(err.Error(), "-5 cents") {
		t.Fatalf("err = %v, want step 2's broken invariant", err)
	}
}
