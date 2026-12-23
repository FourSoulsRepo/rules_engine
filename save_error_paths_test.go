package rulesengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// cleanSave is a clean save of a short two-player game with the test
// set, and the seat that may not act now.
func cleanSave(t *testing.T) ([]byte, PlayerID) {
	t.Helper()
	g, _ := recordGame(t, Setup{Seed: 9, Players: 2, Sets: []CardSet{testSet}}, 10)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	return data, 1 - g.Prompt().Player
}

// TestLoadErrorPaths: Load refuses bytes that are no save, other card
// sets, and a save whose replay steps do not apply (EV-36). Each is an
// error, never a game.
func TestLoadErrorPaths(t *testing.T) {
	data, idle := cleanSave(t)
	bad, err := json.Marshal([]ReplayStep{{Intent: Intent{Player: idle, Kind: IntentPass}}})
	if err != nil {
		t.Fatal(err)
	}
	// The save form of a nested ask: the clean state, then "replay".
	withReplay := append(bytes.Clone(bytes.TrimSuffix(bytes.TrimSpace(data), []byte("}"))), []byte(`,"replay":`+string(bad)+`}`)...)
	for _, tc := range []struct {
		name string
		data []byte
		sets []CardSet
		want string
	}{
		{"not JSON", []byte("{"), []CardSet{testSet}, "load: "},
		{"no object", []byte(`[1, 2]`), []CardSet{testSet}, "load: "},
		{"other card sets", data, []CardSet{testSet, abilitySet}, "load: game uses sets"},
		{"no card sets", data, nil, "load: game uses sets"},
		{"a replay step that is refused", withReplay, []CardSet{testSet}, "load: replay step 0 of the save"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Load(tc.data, tc.sets...)
			if err == nil || !strings.HasPrefix(err.Error(), tc.want) {
				t.Fatalf("err = %v, want one that starts %q", err, tc.want)
			}
			if g != nil {
				t.Error("a refused load still returns a game")
			}
		})
	}
	if _, err := Load(data, testSet); err != nil {
		t.Fatalf("the good save fails: %v", err)
	}
}

// TestReplayErrorPaths: Replay refuses a setup NewGame refuses;
// ReplayFrom passes on Load's error; a recorded step this game refuses
// stops the replay at that step and names it (EV-36).
func TestReplayErrorPaths(t *testing.T) {
	if _, err := Replay(Setup{Seed: 1, Players: 9, Sets: []CardSet{testSet}}, nil); err == nil {
		t.Error("Replay with 9 players: no error")
	}
	data, idle := cleanSave(t)
	if _, err := ReplayFrom([]byte("{"), nil, testSet); err == nil || !strings.HasPrefix(err.Error(), "load: ") {
		t.Errorf("ReplayFrom of bytes that are no save: err = %v, want Load's", err)
	}
	if _, err := ReplayFrom(data, nil, testSet, abilitySet); err == nil || !strings.Contains(err.Error(), "game uses sets") {
		t.Errorf("ReplayFrom with other sets: err = %v, want Load's", err)
	}
	steps := []StepRecord{{Intent: Intent{Player: idle, Kind: IntentPass}}}
	_, err := ReplayFrom(data, steps, testSet)
	if err == nil || !strings.HasPrefix(err.Error(), "replay step 0: ") || errors.Is(err, ErrMismatch) {
		t.Errorf("ReplayFrom with a refused step: err = %v, want the step's refusal", err)
	}
}

// TestResumeErrorPaths: Resume passes on Load's error, not
// ErrIncompatible, for bytes that are no save (EV-36).
func TestResumeErrorPaths(t *testing.T) {
	_, err := Resume([]byte("{"), StateMeaning, testSet)
	if err == nil || errors.Is(err, ErrIncompatible) || !strings.HasPrefix(err.Error(), "load: ") {
		t.Errorf("Resume of bytes that are no save: err = %v, want Load's", err)
	}
}

// TestCanReplayReasons: each old version is refused with the reason of
// the first change it lacks, by the comments in version.go (EV-36). A
// version that does not parse counts as older than all. orderVersion
// (0.4.2) is older than chainVersion (0.5.0), so a record before it
// already lacks the hash chain: its own reason is never given.
func TestCanReplayReasons(t *testing.T) {
	for v, want := range map[string]string{
		"x":      "need a throw for every roll",
		"0.2.9":  "need a throw for every roll",
		"0.3.9":  "keep messages instead of text",
		"0.4.1":  "check a hash chain",
		"0.4.9":  "check a hash chain",
		"0.5.0":  "do not heal when death is prevented",
		"0.5.1":  "start the first-player roll after",
		"0.5.3":  "send an event for every state change",
		"0.5.4":  "deck_order",
		"0.5.5":  "",
		Version:  "",
		"10.0.0": "",
	} {
		err := CanReplay(v)
		switch {
		case want == "" && err != nil:
			t.Errorf("CanReplay(%q) = %v, want nil", v, err)
		case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
			t.Errorf("CanReplay(%q) = %v, want a refusal with %q", v, err, want)
		}
	}
}
