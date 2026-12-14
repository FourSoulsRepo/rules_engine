package enginetest_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/b2"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// razorFile is a b2 test file: Razor Blade ("↷: Deal 1 damage to a
// player.") on Cain. source and expect are filled in per case.
func razorFile(source, expect string) string {
	return `{
		"title": "Razor Blade on Cain",` + source + `
		"sets": ["b2"],
		"setup": {"players": [{"character": "isaac", "items": ["razor_blade"]}, {"character": "cain"}], "active": 0},
		"action": {"player": 0, "kind": "activate", "card": "razor_blade", "choices": ["player 2 (cain)"]}` + expect + `
	}`
}

// check runs one file of a tree at path, with b2, and returns its problems.
func check(tree enginetest.Tree, path, data string) []string {
	files := fstest.MapFS{enginetest.SituationDir + "/" + path: {Data: []byte(data)}}
	return enginetest.CheckSituation(tree, files, path, b2.Set)
}

const (
	cardSource = `"source": ["card razor_blade"],`
	// The card text: Cain takes 1 damage.
	rightExpect = `, "expect": {"allowed": true, "after": [{"player": 1, "damage": 1}]}`
)

func TestCheckSituationPasses(t *testing.T) {
	if got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(cardSource, rightExpect)); len(got) != 0 {
		t.Errorf("problems %q; want none", got)
	}
}

// A wrong expect fails, naming the file, the step and every check.
func TestCheckSituationWrongExpect(t *testing.T) {
	wrong := `, "expect": {"allowed": true, "after": [{"player": 1, "damage": 2}, {"player": 0, "damage": 1}]}`
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(cardSource, wrong))
	if len(got) != 2 {
		t.Fatalf("problems %q; want two failed checks", got)
	}
	for i, want := range []string{"player 1 damage is 1, expected 2", "player 0 damage is 0, expected 1"} {
		for _, part := range []string{"razor_blade/hits-cain.json", "step 1 (activate razor_blade)", want} {
			if !strings.Contains(got[i], part) {
				t.Errorf("problem %q; want %q in it", got[i], part)
			}
		}
	}
}

// A test file needs source and expect; a payload needs neither, but a
// file in a tree is a test file.
func TestCheckSituationNeedsSourceAndExpect(t *testing.T) {
	for _, c := range []struct{ source, expect, want string }{
		{"", rightExpect, "needs source"},
		{`"source": [],`, rightExpect, "needs source"},
		{cardSource, "", "needs expect"},
	} {
		got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(c.source, c.expect))
		if len(got) != 1 || !strings.Contains(got[0], c.want) {
			t.Errorf("source %q, expect %q: problems %q; want one with %q", c.source, c.expect, got, c.want)
		}
	}
}

func TestCheckSituationSourceForms(t *testing.T) {
	for _, good := range []string{"card razor_blade", "R-ATK-01", "Q-07", "R-07 #4", "https://example.com/ruling"} {
		src := `"source": ["` + good + `"],`
		if got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(src, rightExpect)); len(got) != 0 {
			t.Errorf("source %q: problems %q; want none", good, got)
		}
	}
	for _, bad := range []string{"card nope", "R-ATK-99", "Q-999", "R-07 #99", "the FAQ", "http://example.com", "R-atk-01"} {
		src := `"source": ["card razor_blade", "` + bad + `"],`
		got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(src, rightExpect))
		if len(got) != 1 || !strings.Contains(got[0], bad) {
			t.Errorf("source %q: problems %q; want one naming it", bad, got)
		}
	}
}

// A file outside the layout fails before it runs (ADR 034 items 5, 6).
func TestCheckSituationLayout(t *testing.T) {
	data := razorFile(cardSource, rightExpect)
	for _, c := range []struct {
		tree enginetest.Tree
		path string
		ok   bool
	}{
		{enginetest.CardTree, "razor_blade/hits-cain.json", true},
		{enginetest.CardTree, "interactions/razor-blade-cain.json", true},
		{enginetest.CardTree, "hits-cain.json", false},
		{enginetest.CardTree, "razor_blade/more/hits-cain.json", false},
		{enginetest.CardTree, "razor_blade/hits_cain.json", false},
		{enginetest.CardTree, "razor_blade/Hits-Cain.json", false},
		{enginetest.CardTree, "razor_blade/hits-cain.txt", false},
		{enginetest.CardTree, "nope/hits-cain.json", false},
		{enginetest.CardTree, "atk/hits-cain.json", false},
		{enginetest.RuleTree, "abil/hits-cain.json", true},
		{enginetest.RuleTree, "attack/hits-cain.json", false},
		{enginetest.RuleTree, "razor_blade/hits-cain.json", false},
		{enginetest.RuleTree, "interactions/hits-cain.json", false},
		// The cross-set tree holds interactions/ only (19.238).
		{enginetest.InteractionTree, "interactions/razor-blade-cain.json", true},
		{enginetest.InteractionTree, "razor_blade/hits-cain.json", false},
		{enginetest.InteractionTree, "abil/hits-cain.json", false},
	} {
		got := check(c.tree, c.path, data)
		if c.ok != (len(got) == 0) {
			t.Errorf("%s: problems %q; want ok %v", c.path, got, c.ok)
		}
	}
}

func TestSituationFiles(t *testing.T) {
	files := fstest.MapFS{
		enginetest.SituationDir + "/razor_blade/hits-cain.json": {},
		enginetest.SituationDir + "/razor_blade/more/deep.json": {},
		"other/file.json": {},
	}
	got, err := enginetest.SituationFiles(files)
	if err != nil || len(got) != 2 || got[0] != "razor_blade/hits-cain.json" || got[1] != "razor_blade/more/deep.json" {
		t.Errorf("files %q, %v; want the two under %s", got, err, enginetest.SituationDir)
	}
	if _, err := enginetest.SituationFiles(fstest.MapFS{}); err == nil {
		t.Error("no error for a missing tree")
	}
}

// A test file is read strictly: a misspelt field fails, naming it; a
// payload outside the tree is read as before.
func TestCheckSituationUnknownField(t *testing.T) {
	data := strings.Replace(razorFile(cardSource, rightExpect), `"active": 0`, `"active": 0, "rols": [6]`, 1)
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", data)
	if len(got) != 2 || !strings.Contains(got[0], `setup: unknown field "rols"; did you mean "rolls"?`) || !strings.Contains(got[1], "Situation-payload.md") {
		t.Errorf("problems %q; want the field, its place, the nearest name and the field list", got)
	}
	// The 24.10 fields are known too, so a misspelt one is named.
	data = strings.Replace(razorFile(cardSource, rightExpect), `"active": 0`, `"active": 0, "phase": "action", "declarde": "attack"`, 1)
	got = check(enginetest.CardTree, "razor_blade/hits-cain.json", data)
	if len(got) != 2 || !strings.Contains(got[0], `setup: unknown field "declarde"; did you mean "declared"?`) {
		t.Errorf("problems %q; want only the misspelt declared", got)
	}
	// So are the 19.235 duty fields.
	data = strings.Replace(razorFile(cardSource, rightExpect), `"active": 0`, `"active": 0, "must_attacks": 0, "must_atack_deck": 1`, 1)
	got = check(enginetest.CardTree, "razor_blade/hits-cain.json", data)
	if len(got) != 2 || !strings.Contains(got[0], `setup: unknown field "must_atack_deck"; did you mean "must_attack_deck"?`) {
		t.Errorf("problems %q; want only the misspelt must_attack_deck", got)
	}
}

// An unknown field names its line and path; with no near name, the
// fields of that place are listed.
func TestCheckSituationUnknownFieldPlace(t *testing.T) {
	data := "{\n\"title\": \"t\",\n\"setup\": {\"players\": [{}, {\n\"centz\": 1}]},\n\"zzz\": 1}"
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", data)
	want := []string{
		`line 4, setup.players[1]: unknown field "centz"; did you mean "cents"?`,
		`line 5, top level: unknown field "zzz"; fields: title, sets, seed, setup, action, steps, expect, source`,
	}
	if len(got) != 3 {
		t.Fatalf("problems %q; want two fields and the field list", got)
	}
	for i, w := range want {
		if !strings.HasSuffix(got[i], w) {
			t.Errorf("problem %q; want it to end with %q", got[i], w)
		}
	}
}

// razorSteps is razorFile with steps: Razor Blade on Cain, then the
// end of the turn; step is the first step's extra fields.
func razorSteps(step, expect string) string {
	return `{
		"title": "Razor Blade on Cain, then end the turn",` + cardSource + `
		"sets": ["b2"],
		"setup": {"players": [{"character": "isaac", "items": ["razor_blade"]}, {"character": "cain"}], "active": 0},
		"steps": [
			{"player": 0, "kind": "activate", "card": "razor_blade", "choices": ["player 2 (cain)"]` + step + `},
			{"player": 0, "kind": "end_turn"}
		]` + expect + `
	}`
}

// A step's mismatch names the file and the step; the end's names the end.
func TestCheckSituationStepMismatch(t *testing.T) {
	// The card text: Cain takes 1 damage. R-TURN-13: it heals as the turn passes.
	right := razorSteps(`, "expect": {"allowed": true, "after": [{"player": 1, "damage": 1}]}`, `, "expect": {"allowed": true, "after": [{"player": 1, "damage": 0}]}`)
	if got := check(enginetest.CardTree, "razor_blade/hits-cain.json", right); len(got) != 0 {
		t.Fatalf("problems %q; want none", got)
	}
	wrong := razorSteps(`, "expect": {"allowed": true, "after": [{"player": 1, "damage": 2}]}`, `, "expect": {"allowed": true, "after": [{"player": 1, "damage": 1}]}`)
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", wrong)
	want := []string{
		"razor_blade/hits-cain.json, step 1 (activate razor_blade): player 1 damage is 1, expected 2",
		"razor_blade/hits-cain.json, end: player 1 damage is 0, expected 1",
	}
	if len(got) != len(want) {
		t.Fatalf("problems %q; want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("problem %q; want %q", got[i], want[i])
		}
	}
}

// The strict reader walks steps too: a typo names the step's path.
func TestCheckSituationStepUnknownField(t *testing.T) {
	data := razorSteps(`, "choises": []`, `, "expect": {"allowed": true}`)
	data = strings.Replace(data, `{"player": 0, "kind": "end_turn"}`, `{"player": 0, "kind": "end_turn", "zzz": 1}`, 1)
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", data)
	want := []string{
		`steps[0]: unknown field "choises"; did you mean "choices"?`,
		`steps[1]: unknown field "zzz"; fields: player, kind, card, ability, choices, to, amount, expect`,
	}
	if len(got) != 3 {
		t.Fatalf("problems %q; want two fields and the field list", got)
	}
	for i, w := range want {
		if !strings.HasSuffix(got[i], w) {
			t.Errorf("problem %q; want it to end with %q", got[i], w)
		}
	}
}

// The strict reader covers the 24.5 checks: a typo in a player, a
// monster or a counter check names its place and the nearest field.
func TestCheckSituationExpectUnknownField(t *testing.T) {
	expect := `, "expect": {"allowed": true, "after": [{"player": 1, "hand_card": []}],
		"monsters": [{"card": "fly", "evasoin": 2}], "counters": [{"card": "fly", "cont": 1}], "winer": [0]}`
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(cardSource, expect))
	want := []string{
		`expect.after[0]: unknown field "hand_card"; did you mean "hand_cards"?`,
		`expect.monsters[0]: unknown field "evasoin"; did you mean "evasion"?`,
		`expect.counters[0]: unknown field "cont"; did you mean "count"?`,
		`expect: unknown field "winer"; did you mean "winners"?`,
	}
	if len(got) != len(want)+1 {
		t.Fatalf("problems %q; want %d fields and the field list", got, len(want))
	}
	for i, w := range want {
		if !strings.HasSuffix(got[i], w) {
			t.Errorf("problem %q; want it to end with %q", got[i], w)
		}
	}
}

// The strict reader covers the 24.6 checks: prompt, resolved, events.
func TestCheckSituationOrderUnknownField(t *testing.T) {
	expect := `, "expect": {"allowed": true, "prompt": {"player": 0, "optons": []},
		"resolved": ["razor_blade"], "events": [{"kind": "damaged", "plyer": 1}], "resolve": []}`
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(cardSource, expect))
	want := []string{
		`expect.prompt: unknown field "optons"; did you mean "options"?`,
		`expect.events[0]: unknown field "plyer"; did you mean "player"?`,
		`expect: unknown field "resolve"; did you mean "resolved"?`,
	}
	if len(got) != len(want)+1 {
		t.Fatalf("problems %q; want %d fields and the field list", got, len(want))
	}
	for i, w := range want {
		if !strings.HasSuffix(got[i], w) {
			t.Errorf("problem %q; want it to end with %q", got[i], w)
		}
	}
}

// The strict reader covers the 24.11 checks: deck bottoms, roll values.
func TestCheckSituationBottomAndRollsUnknownField(t *testing.T) {
	expect := `, "expect": {"allowed": true, "deck_bottom": {"loot": []}, "resolved_roll": [3]}`
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", razorFile(cardSource, expect))
	want := []string{
		`expect: unknown field "deck_bottom"; did you mean "deck_bottoms"?`,
		`expect: unknown field "resolved_roll"; did you mean "resolved_rolls"?`,
	}
	if len(got) != len(want)+1 {
		t.Fatalf("problems %q; want %d fields and the field list", got, len(want))
	}
	for i, w := range want {
		if !strings.HasSuffix(got[i], w) {
			t.Errorf("problem %q; want it to end with %q", got[i], w)
		}
	}
}

// flyFile is a b2 test file: Isaac attacks the Fly (1 HP, reward 1¢)
// with the dice rolls given; the first, a 6, kills it.
func flyFile(rolls string) string {
	return `{
		"title": "Isaac kills the Fly",
		"source": ["card fly", "R-ATK-12"],
		"sets": ["b2"],
		"setup": {"players": [{"character": "isaac"}, {"character": "cain"}], "active": 0, "monsters": ["fly"], "rolls": [` + rolls + `]},
		"action": {"player": 0, "kind": "attack", "choices": ["fly"]},
		"expect": {"allowed": true, "monsters": [{"card": "fly", "dead": true}], "after": [{"player": 0, "cents": 1}]}
	}`
}

// toothFile is a b2 test file: Monstro's Tooth ("At the start of your
// turn, choose a player at random. That player destroys an item they
// control.") picks Cain, who destroys his only item, a Breakfast.
const toothFile = `{
	"title": "Monstro's Tooth picks Cain",
	"source": ["card monstros_tooth", "R-TURN-03"],
	"sets": ["b2"],
	"setup": {"players": [{"character": "isaac", "items": ["monstros_tooth", "breakfast"]}, {"character": "cain", "items": ["breakfast"]}],
		"active": 1, "random": ["player 2 (cain)"]},
	"steps": [{"player": 1, "kind": "end_turn", "choices": ["breakfast"]}],
	"expect": {"allowed": true, "active": 0, "after": [{"player": 0, "items": ["monstros_tooth", "breakfast"]}, {"player": 1, "items": []}]}
}`

// Every listed roll and pick used: the file passes (24.32).
func TestCheckSituationAllRollsAndPicksUsed(t *testing.T) {
	if got := check(enginetest.CardTree, "fly/dies-to-a-6.json", flyFile("6")); len(got) != 0 {
		t.Errorf("fly: problems %q; want none", got)
	}
	if got := check(enginetest.CardTree, "monstros_tooth/picks-cain.json", toothFile); len(got) != 0 {
		t.Errorf("tooth: problems %q; want none", got)
	}
}

// A roll no step used fails the file, naming the field and the rolls
// left; the checks still pass, so it is the only problem (24.32).
func TestCheckSituationLeftoverRoll(t *testing.T) {
	got := check(enginetest.CardTree, "fly/dies-to-a-6.json", flyFile("6, 4, 1"))
	want := []string{"fly/dies-to-a-6.json, end: setup.rolls: 2 left unused: [4, 1]"}
	if !slices.Equal(got, want) {
		t.Errorf("problems %q; want %q", got, want)
	}
}

// A pick no step used fails the file the same way (24.32): Razor
// Blade picks nothing at random.
func TestCheckSituationLeftoverPick(t *testing.T) {
	file := strings.Replace(razorFile(cardSource, rightExpect), `"active": 0}`, `"active": 0, "random": ["player 2 (cain)"], "rolls": [3]}`, 1)
	got := check(enginetest.CardTree, "razor_blade/hits-cain.json", file)
	want := []string{
		"razor_blade/hits-cain.json, end: setup.rolls: 1 left unused: [3]",
		`razor_blade/hits-cain.json, end: setup.random: 1 left unused: ["player 2 (cain)"]`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("problems %q; want %q", got, want)
	}
}

// A payload may leave rolls and picks: it is only being explored, so
// it still matches, and the answer it sends names none (24.32).
func TestPayloadLeftoversDoNotFail(t *testing.T) {
	ans, err := engine.RunSituation([]byte(flyFile("6, 4, 1")), b2.Set)
	if err != nil {
		t.Fatal(err)
	}
	if ans.Matches == nil || !*ans.Matches {
		t.Errorf("matches %v, mismatch %q; want a match", ans.Matches, ans.Mismatch)
	}
	if want := []string{"setup.rolls: 2 left unused: [4, 1]"}; !slices.Equal(ans.Unused, want) {
		t.Errorf("unused %q; want %q", ans.Unused, want)
	}
	data, err := json.Marshal(ans)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "unused") {
		t.Errorf("answer %s; want no unused field sent", data)
	}
}
