package cards

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// goldenFile holds the checksums TestGolden compares against.
const goldenFile = "testdata/golden.json"

// goldenSteps caps one golden game; a game that ends sooner stops there.
const goldenSteps = 1200

// golden is the file: the engine Version it was made at and one entry
// per game.
type golden struct {
	Version string        `json:"version"`
	Games   []goldenEntry `json:"games"`
}

// goldenEntry is one game's result. Checksums are hex, so a JSON tool
// that reads numbers as floats keeps them whole.
type goldenEntry struct {
	Name  string `json:"name"`
	Steps int    `json:"steps"`
	// Chain is the last StepRecord's checksum: a hash chain over every
	// step (RP-12).
	Chain string `json:"chain"`
	// State is the full Checksum() after the last step.
	State string `json:"state"`
}

// goldenGames are the golden games (ADR 048, Decision 6): all sets;
// 2, 3 and 4 players; 2 vs 2 teams, giving ¢, rooms, bonus souls and
// deck ratios in some; one Krampus challenge.
func goldenGames() []struct {
	name  string
	setup engine.Setup
} {
	all := Sets()
	return []struct {
		name  string
		setup engine.Setup
	}{
		{"2p", engine.Setup{Seed: 1, Players: 2, Sets: all}},
		{"2p rooms bonus giving", engine.Setup{Seed: 2, Players: 2, Sets: all, Rooms: true, BonusSouls: true, GiveCents: true}},
		{"3p rooms bonus", engine.Setup{Seed: 3, Players: 3, Sets: all, Rooms: true, BonusSouls: true}},
		{"3p giving ratios", engine.Setup{Seed: 4, Players: 3, Sets: all, GiveCents: true, DeckRatios: true}},
		{"4p bonus ratios", engine.Setup{Seed: 5, Players: 4, Sets: all, BonusSouls: true, DeckRatios: true}},
		{"4p teams", engine.Setup{Seed: 6, Players: 4, Sets: all, Teams: []int{0, 1, 0, 1}}},
		{"4p teams rooms giving", engine.Setup{Seed: 7, Players: 4, Sets: all, Teams: []int{0, 0, 1, 1}, Rooms: true, GiveCents: true}},
		{"krampus hard", krampusSetup(8, engine.DifficultyHard)},
	}
}

// intner is a source of random picks for pick: *rand.Rand, or the
// engine's own RNG through engineRand.
type intner interface{ IntN(n int) int }

// engineRand gives pick the engine's own RNG. TestRNGKnownAnswer pins
// it, so the moves depend on nothing outside the engine: not on
// math/rand nor on the Go version.
type engineRand struct{ r *engine.RNG }

func (e engineRand) IntN(n int) int { return e.r.Intn(n) }

// playGolden plays one golden game with pick and returns its entry.
func playGolden(t *testing.T, name string, s engine.Setup) goldenEntry {
	t.Helper()
	g, _, err := engine.NewGame(s)
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	rng := engine.NewRNG(s.Seed ^ 0x601de4)
	moves := engineRand{&rng}
	var last engine.StepRecord
	step := 0
	for ; step < goldenSteps && !g.Over; step++ {
		p := g.Prompt()
		allowed := g.Allowed(p.Player)
		if len(allowed) == 0 {
			t.Fatalf("%s step %d: nothing allowed, prompt %+v", name, step, p)
		}
		in := pick(moves, allowed)
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if last, err = g.Step(in); err != nil {
			t.Fatalf("%s step %d: allowed %+v refused: %v", name, step, in, err)
		}
	}
	sum, err := g.Checksum()
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return goldenEntry{Name: name, Steps: step, Chain: hex(last.Checksum), State: hex(sum)}
}

func hex(v uint64) string { return fmt.Sprintf("%016x", v) }

// TestGolden plays seeded random games with the real sets and compares
// their checksums with testdata/golden.json (ADR 048, Decision 6,
// EV-10, EV-11). Records play forever: a rules change that alters any
// game must bump Version, so a replay of an older record can tell.
//
// Changed checksums at the same Version fail. After a bump,
//
//	GOLDEN=update go test -run TestGolden ./cards/
//
// rewrites the file at the new Version. At the file's own Version it
// refuses, unless only games were added or removed.
func TestGolden(t *testing.T) {
	var got []goldenEntry
	for _, c := range goldenGames() {
		got = append(got, playGolden(t, c.name, c.setup))
	}
	var file golden
	data, err := os.ReadFile(goldenFile)
	switch {
	case err == nil:
		if err = json.Unmarshal(data, &file); err != nil {
			t.Fatalf("%s: %v", goldenFile, err)
		}
	case !os.IsNotExist(err) || os.Getenv("GOLDEN") != "update":
		t.Fatalf("%s: %v", goldenFile, err)
	}
	changed := goldenChanged(file.Games, got)
	if os.Getenv("GOLDEN") == "update" {
		if file.Version == engine.Version && len(changed) > 0 {
			t.Fatalf("rules behavior changed at the file's Version %s (%v): bump Version in version.go first", file.Version, changed)
		}
		out, err := json.MarshalIndent(golden{Version: engine.Version, Games: got}, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenFile, append(out, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s at Version %s", goldenFile, engine.Version)
		return
	}
	if len(changed) > 0 {
		if file.Version == engine.Version {
			t.Fatalf("rules behavior changed: bump Version in version.go, then GOLDEN=update go test -run TestGolden ./cards/\nchanged: %v", changed)
		}
		t.Fatalf("%s was made at Version %s, the engine is %s: run GOLDEN=update go test -run TestGolden ./cards/\nchanged: %v", goldenFile, file.Version, engine.Version, changed)
	}
	if file.Version != engine.Version || !goldenSameNames(file.Games, got) {
		t.Fatalf("%s is out of date (Version %s, %d games; the engine is %s with %d): run GOLDEN=update go test -run TestGolden ./cards/", goldenFile, file.Version, len(file.Games), engine.Version, len(got))
	}
}

// goldenSameNames: both lists name the same games, in the same order.
func goldenSameNames(old, got []goldenEntry) bool {
	if len(old) != len(got) {
		return false
	}
	for i := range old {
		if old[i].Name != got[i].Name {
			return false
		}
	}
	return true
}

// goldenChanged names the games in both lists whose results differ.
func goldenChanged(old, got []goldenEntry) []string {
	byName := map[string]goldenEntry{}
	for _, e := range old {
		byName[e.Name] = e
	}
	var out []string
	for _, e := range got {
		if o, ok := byName[e.Name]; ok && o != e {
			out = append(out, fmt.Sprintf("%s: steps %d→%d, chain %s→%s, state %s→%s", e.Name, o.Steps, e.Steps, o.Chain, e.Chain, o.State, e.State))
		}
	}
	return out
}
