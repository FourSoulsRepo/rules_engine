package enginetest

import (
	"encoding/json"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/b2"
	"github.com/FourSoulsRepo/rules_engine/cards/challenge"
)

// readDump reads the recording of test name in this package's folder.
func readDump(t *testing.T, dir, name string) (Dump, map[string]any) {
	t.Helper()
	data, err := fs.ReadFile(os.DirFS(dir), "enginetest/"+name+".json")
	if err != nil {
		t.Fatal(err)
	}
	var d Dump
	var raw map[string]any
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	return d, raw
}

func hasTodo(d Dump, part string) bool {
	return slices.ContainsFunc(d.Todo, func(s string) bool { return strings.Contains(s, part) })
}

// bookOfSin: Isaac with Book of Sin, Cain; Book of Sin's roll of 5 gives
// Isaac +1 HP till end of turn.
func bookOfSin(t *testing.T) *Table {
	t.Helper()
	tb := NewSetup(t, engine.SituationSetup{Players: []engine.SituationPlayer{Seat("isaac", "book_of_sin"), Seat("cain")}}, b2.Set)
	tb.G.ForceRolls(5)
	return tb
}

// The recording holds the setup, what the test set by hand that a
// setup can say, the dice, the steps, and a todo for the rest; never
// an expect.
func TestDumpRecordsATest(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	t.Run("hand_set", func(t *testing.T) {
		tb := bookOfSin(t)
		tb.G.PutOnDeck(engine.LootDeck, "bomb")
		tb.G.Turn.Attacks = 2
		tb.G.Object(tb.Find(0, "book_of_sin")).Eternal = true
		tb.G.Players[1].SkipTurns = 1 // no setup field: Cain skips his turn
		tb.Activate(0, "book_of_sin", 0)
		tb.G.Players[0].Cents = 3 // between steps
		tb.EndTurn()
		if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentEndTurn}); err != nil {
			t.Fatal(err)
		}
	})
	d, raw := readDump(t, dir, "TestDumpRecordsATest/hand_set")
	if _, ok := raw["expect"]; ok {
		t.Error("the dump has expect; a tool never writes it (23 rule 3)")
	}
	if d.Title != "Dump Records ATest: hand set" || !slices.Equal(d.Sets, []string{"b2"}) || d.Source == nil || len(d.Source) != 0 {
		t.Errorf("title %q, sets %v, source %v; want the test name, [b2], an empty list", d.Title, d.Sets, d.Source)
	}
	s := d.Setup
	if !slices.Equal(s.Rolls, []int{5}) || !slices.Equal(s.Decks["loot"], []engine.CardRef{"bomb"}) ||
		s.Attacks == nil || *s.Attacks != 2 || !slices.Equal(s.Players[0].Eternal, []engine.CardRef{"book_of_sin"}) {
		t.Errorf("setup %+v; want rolls [5], loot deck [bomb], 2 attacks, an eternal book_of_sin", s)
	}
	if s.LootPlays != nil || s.Purchases != nil || s.Players[0].Cents != 0 {
		t.Errorf("setup %+v; want only what the test changed", s)
	}
	want := []DumpStep{{Player: seatOf(0), Kind: "activate", Card: "book_of_sin"}, {Player: seatOf(0), Kind: "end_turn"}, {Player: seatOf(0), Kind: "end_turn"}}
	if got := mustJSON(t, d.Steps); got != mustJSON(t, want) {
		t.Errorf("steps %s; want %s", got, mustJSON(t, want))
	}
	for _, part := range []string{"no setup field says it: Players[1] (the dumped setup's → the test's): SkipTurns none → 1", "before step 2: Players[0] changed outside a Table helper: Cents none → 3", "step 3 comes from a direct G.Apply"} {
		if !hasTodo(d, part) {
			t.Errorf("todo %q; want one with %q", d.Todo, part)
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A dump with todo removed and source and expect added by hand runs
// as a situation file (24.7 Done).
func TestDumpRunsWithExpect(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	t.Run("book_of_sin", func(t *testing.T) {
		bookOfSin(t).Activate(0, "book_of_sin", 0)
	})
	_, raw := readDump(t, dir, "TestDumpRunsWithExpect/book_of_sin")
	delete(raw, "todo")
	raw["source"] = []string{"card book_of_sin"}
	// Book of Sin: "5-6: Gain +1 HP till end of turn"; Isaac has 2 HP.
	raw["expect"] = map[string]any{"allowed": true, "after": []any{map[string]any{"player": 0, "hp": 3, "deactivated": []string{"book_of_sin"}}}}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	ans, err := engine.RunSituation(data, b2.Set)
	if err != nil {
		t.Fatal(err)
	}
	if ans.Matches == nil || !*ans.Matches {
		t.Errorf("mismatch %q", ans.Mismatch)
	}
}

// Without the env var a table records nothing and writes nothing.
func TestDumpOffWithoutEnv(t *testing.T) {
	t.Setenv(DumpEnv, "")
	tb := bookOfSin(t)
	tb.Activate(0, "book_of_sin", 0)
	if tb.rec != nil {
		t.Error("a table records with no " + DumpEnv)
	}
}

// State set by hand before a direct G.Apply as the first step is in
// the setup too: the game keeps its state from before its first
// applied intent (24.11; 24.8 pilot item 7.3, XX. Judgement's soul).
func TestDumpHandSetBeforeDirectApply(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	t.Run("direct", func(t *testing.T) {
		tb := bookOfSin(t)
		tb.G.Object(tb.Find(0, "book_of_sin")).Eternal = true
		tb.G.Players[1].Cents = 4
		in := engine.Intent{Player: 0, Kind: engine.IntentActivate, Objects: []engine.ObjectID{tb.Find(0, "book_of_sin")}}
		if _, err := tb.G.Apply(in); err != nil {
			t.Fatal(err)
		}
		tb.Settle()
	})
	d, _ := readDump(t, dir, "TestDumpHandSetBeforeDirectApply/direct")
	s := d.Setup
	if !slices.Equal(s.Players[0].Eternal, []engine.CardRef{"book_of_sin"}) || s.Players[1].Cents != 4 {
		t.Errorf("setup %+v; want an eternal book_of_sin and Cain's 4 cents", s)
	}
	if s.Players[0].Cents != 0 || len(s.Players[0].Deactivated) != 0 {
		t.Errorf("setup %+v; want the state before the step, not after it", s)
	}
	want := []DumpStep{{Player: seatOf(0), Kind: "activate", Card: "book_of_sin"}}
	if got := mustJSON(t, d.Steps); got != mustJSON(t, want) {
		t.Errorf("steps %s; want %s", got, mustJSON(t, want))
	}
	if hasTodo(d, "not in setup") || hasTodo(d, "no setup field says it") {
		t.Errorf("todo %q; want no hand-set state left out", d.Todo)
	}
}

// Attack duties set by hand go to the setup's duty fields (19.235), so
// they leave no todo.
func TestDumpHandSetDuties(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	t.Run("duties", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{Players: []engine.SituationPlayer{Seat("isaac", "book_of_sin"), Seat("cain")}, Monsters: []engine.CardRef{"clotty", "fly"}}, b2.Set)
		tb.G.ForceRolls(5)
		tb.G.Turn.MustAttack = tb.G.Monsters[1].Cards[0] // as Monster Manual on the Fly
		tb.G.Turn.MustAttacks, tb.G.Turn.MustAttackDeck = 2, 1
		tb.Activate(0, "book_of_sin", 0)
	})
	d, _ := readDump(t, dir, "TestDumpHandSetDuties/duties")
	if s := d.Setup; s.MustAttack != "fly" || s.MustAttacks != 2 || s.MustAttackDeck != 1 {
		t.Errorf("setup must_attack %q, must_attacks %d, must_attack_deck %d; want fly, 2, 1", s.MustAttack, s.MustAttacks, s.MustAttackDeck)
	}
	if hasTodo(d, "no setup field says it") || hasTodo(d, "does not build") {
		t.Errorf("todo %q; want the duties in the setup", d.Todo)
	}
	// Several duties of a kind: the later ones go to the *_more fields
	// (Q-82, 19.298).
	t.Run("several", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{Players: []engine.SituationPlayer{Seat("isaac", "book_of_sin"), Seat("cain")}, Monsters: []engine.CardRef{"clotty", "fly"}}, b2.Set)
		tb.G.ForceRolls(5)
		tb.G.OweAttack(tb.G.Monsters[0].Cards[0])
		tb.G.OweAttack(tb.G.Monsters[1].Cards[0])
		tb.G.ForceAttackOn(tb.G.Monsters[0].Cards[0], tb.G.Monsters[1].Cards[0])
		tb.G.ForceAttackOn(tb.G.Monsters[1].Cards[0])
		tb.Activate(0, "book_of_sin", 0)
	})
	d, _ = readDump(t, dir, "TestDumpHandSetDuties/several")
	s := d.Setup
	if s.MustAttack != "clotty" || !slices.Equal(s.MustAttackMore, []engine.CardRef{"fly"}) {
		t.Errorf("setup must_attack %q, must_attack_more %v; want clotty, [fly]", s.MustAttack, s.MustAttackMore)
	}
	if got := mustJSON(t, [][]engine.CardRef{s.MustAttackOneOf}) + mustJSON(t, s.MustAttackMoreOf); got != `[["clotty","fly"]][["fly"]]` {
		t.Errorf("setup must_attack_one_of and must_attack_more_of %s; want [[clotty fly]] and [[fly]]", got)
	}
	if hasTodo(d, "no setup field says it") || hasTodo(d, "does not build") {
		t.Errorf("several: todo %q; want the duties in the setup", d.Todo)
	}
}

// Every random pick the test made goes to setup.random by its label, so
// the file picks the same (24.30); a hidden card's pick has no label,
// so it stays a todo.
func TestDumpRecordsRandomPicks(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	var picked []string
	t.Run("tooth", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{
			Players: []engine.SituationPlayer{Seat("isaac", "monstros_tooth", "breakfast"), Seat("cain", "breakfast")}, Active: 1,
		}, b2.Set)
		for _, e := range tb.EndTurn("breakfast") {
			if e.Kind == engine.EvRandomPick {
				picked = append(picked, tb.G.Plain(e.Label))
			}
		}
	})
	d, _ := readDump(t, dir, "TestDumpRecordsRandomPicks/tooth")
	if len(picked) != 1 || !slices.Equal(d.Setup.Random, picked) || !hasTodo(d, "setup.random are every random pick") {
		t.Errorf("setup.random %q, todo %q; want the pick %q", d.Setup.Random, d.Todo, picked)
	}
	t.Run("boomerang", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{
			Players: []engine.SituationPlayer{Seat("isaac", "boomerang"), {Character: "cain", Hand: []engine.CardRef{"bomb", "a_penny"}}},
		}, b2.Set)
		tb.Activate(0, "boomerang", 0, "player 2 (cain)")
	})
	d, _ = readDump(t, dir, "TestDumpRecordsRandomPicks/boomerang")
	if d.Setup.Random != nil || !hasTodo(d, "random pick 1 has no label") {
		t.Errorf("setup.random %q, todo %q; want none and a todo", d.Setup.Random, d.Todo)
	}
}

// A response to an attack roll of a deck attack stays a todo, which
// names the stacked attack roll with from_deck and its slot (24.33).
func TestDumpNotesADeckAttackRoll(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	t.Run("deck", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{
			Players:  []engine.SituationPlayer{Seat("isaac", "book_of_sin"), Seat("cain")},
			Monsters: []engine.CardRef{"leech", "fly"},
		}, b2.Set)
		tb.G.PutOnDeck(engine.MonsterDeck, "pooter")
		tb.G.ForceRolls(1, 5)
		if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
			t.Fatal(err)
		}
		tb.Pass(0)
		tb.Pass(1)
		tb.Choose("ask.deck.monster")
		tb.Choose("ask.slot_card 1 leech")
		tb.ThrowPending() // the attack roll waits on the stack
		tb.Activate(0, "book_of_sin", 0)
	})
	d, _ := readDump(t, dir, "TestDumpNotesADeckAttackRoll/deck")
	want := `{"kind": "attack_roll", "dice_roll": 1, "card": "pooter", "owner": 0, "from_deck": true, "slot": 1}`
	if !hasTodo(d, "responds to the stack") || !hasTodo(d, want) {
		t.Errorf("todo %q; want a response note and %s", d.Todo, want)
	}
}

// A challenge a Go test started is setup.game, with what the test
// changed on it: presents, the rule card's side, the boss's counters
// and fear on a player (24.34). The boss is no setup.bosses entry.
func TestDumpRecordsAChallenge(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(DumpEnv, dir)
	sets := append([]engine.CardSet{b2.Set}, challenge.Set)
	seats := []engine.SituationPlayer{Seat("isaac", "book_of_sin"), Seat("cain")}
	t.Run("krampus", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{Players: seats, Monsters: []engine.CardRef{"leech", "fly"}}, sets...)
		if err := tb.G.StartChallenge(&challenge.Krampus, engine.DifficultyNormal); err != nil {
			t.Fatal(err)
		}
		tb.G.AddPresentCounters(engine.PresentLoot, -1, engine.NoPlayer)
		tb.G.DestroyPresent(engine.PresentTreasure)
		tb.G.AddPlayerCounters(1, challenge.FearCounter, 2)
		tb.G.ForceRolls(5)
		tb.Activate(0, "book_of_sin", 0)
	})
	d, _ := readDump(t, dir, "TestDumpRecordsAChallenge/krampus")
	want := &engine.SituationGame{Type: "challenge", ID: "krampus", Difficulty: "normal", Presents: []engine.SituationPresent{
		{Kind: "loot", Counters: 1}, {Kind: "treasure", Destroyed: true},
	}}
	fear := []engine.SituationCounter{{Card: "player", Name: "fear", Count: 2}}
	if !reflect.DeepEqual(d.Setup.Game, want) || d.Setup.Bosses != nil || !reflect.DeepEqual(d.Setup.Players[1].Counters, fear) {
		t.Errorf("game %+v, bosses %v, Cain's counters %v; want %+v, none, %v", d.Setup.Game, d.Setup.Bosses, d.Setup.Players[1].Counters, want, fear)
	}
	if hasTodo(d, "no setup field says it") {
		t.Errorf("todo %q; want the challenge said in full", d.Todo)
	}
	t.Run("trick", func(t *testing.T) {
		tb := NewSetup(t, engine.SituationSetup{Players: seats, Monsters: []engine.CardRef{"leech", "fly"}}, sets...)
		if err := tb.G.StartChallenge(&challenge.TrickOrTreat, engine.DifficultyHard); err != nil {
			t.Fatal(err)
		}
		tb.G.Flip(tb.G.Challenge.Card)
		boss, _ := tb.G.Bosses[0].TopOf()
		tb.G.AddNamedCounters(boss, challenge.TrickCounter, -10)
		tb.G.ForceRolls(5)
		tb.Activate(0, "book_of_sin", 0)
	})
	d, _ = readDump(t, dir, "TestDumpRecordsAChallenge/trick")
	want = &engine.SituationGame{Type: "challenge", ID: "trick_or_treat", Difficulty: "hard", RuleCard: "treat_normhardultra"}
	tricks := []engine.SituationCounter{{Card: "mischievous_the_haunt_hard", Name: "trick", Count: 4}}
	if !reflect.DeepEqual(d.Setup.Game, want) || !reflect.DeepEqual(d.Setup.Counters, tricks) || hasTodo(d, "no setup field says it") {
		t.Errorf("game %+v, counters %v, todo %q; want %+v and %v", d.Setup.Game, d.Setup.Counters, d.Todo, want, tricks)
	}
}
