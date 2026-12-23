package rulesengine

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
)

// The checks of step 34.6: a load or replay that diverges is caught
// (EV-13 to EV-16, ADR 048).

// forcedSetup is a seeded game whose dice are forced (Setup.Rolls, as
// a tutorial's): more than the first steps throw.
func forcedSetup() Setup {
	rolls := make([]int, 40)
	for i := range rolls {
		rolls[i] = i%6 + 1
	}
	return Setup{Seed: 9, Players: 2, Sets: []CardSet{testSet, abilitySet}, Rolls: rolls}
}

// stepBoth steps g and l with the same allowed intent n times; after
// each step their saves must be the same bytes.
func stepBoth(t *testing.T, g, l *Game, n int) {
	t.Helper()
	for i := range n {
		if g.Over {
			return
		}
		p := g.Prompt()
		allowed := g.Allowed(p.Player)
		in := allowed[(i*7)%len(allowed)]
		if in.Kind == IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		a, err := g.Step(in)
		if err != nil {
			t.Fatal(err)
		}
		b, err := l.Step(in)
		if err != nil {
			t.Fatalf("step %d after the load: %v", i, err)
		}
		if a.Checksum != b.Checksum {
			t.Fatalf("step %d after the load: checksums differ", i)
		}
		sa, sb := savedBytes(t, g), savedBytes(t, l)
		if !bytes.Equal(sa, sb) {
			t.Fatalf("step %d after the load: the saves differ\nplayed %s\nloaded %s", i, sa, sb)
		}
	}
}

func savedBytes(t *testing.T, g *Game) []byte {
	t.Helper()
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestSaveKeepsForcedRolls: a game with forced dice, saved at step k and
// loaded, goes on as the played one (EV-13): the dice left are in the
// save. Before 34.6 the loaded game rolled from the RNG instead.
func TestSaveKeepsForcedRolls(t *testing.T) {
	for _, k := range []int{0, 3, 12} {
		g, _ := recordGame(t, forcedSetup(), k)
		left := slices.Clone(g.forcedRolls)
		if len(left) == 0 {
			t.Fatalf("k=%d: no forced dice left; the probe checks nothing", k)
		}
		data := savedBytes(t, g)
		l, err := Load(data, testSet, abilitySet)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(l.forcedRolls, left) {
			t.Fatalf("k=%d: loaded forced dice %v, saved %v (EV-13)", k, l.forcedRolls, left)
		}
		// A server restart writes the game back to the same bytes (N-20).
		if _, err := Resume(data, StateMeaning, testSet, abilitySet); err != nil {
			t.Fatalf("k=%d: %v", k, err)
		}
		stepBoth(t, g, l, 150)
		if len(g.forcedRolls) == len(left) {
			t.Errorf("k=%d: no forced die was thrown after the load; the probe checks nothing", k)
		}
	}
}

// TestSaveKeepsForcedPicks: the forced random picks left (a situation's
// setup.random, 24.30) load back like the dice (EV-13).
func TestSaveKeepsForcedPicks(t *testing.T) {
	g := newTestGame(t, 2)
	g.forcedPicks = []string{"a", "b"}
	l, err := Load(savedBytes(t, g), testSet)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.forcedPicks, g.forcedPicks) {
		t.Errorf("loaded forced picks %v, saved %v (EV-13)", l.forcedPicks, g.forcedPicks)
	}
}

// TestRegularSaveHasNoForcedKeys: a game without forced dice or picks
// saves as before (N-20): its save is the state's JSON alone.
func TestRegularSaveHasNoForcedKeys(t *testing.T) {
	g := newTestGame(t, 2)
	data := savedBytes(t, g)
	state, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, state) {
		t.Error("a regular game's save is not its state's JSON (N-20)")
	}
}

// TestLoadChecksTheReplaySum: a nested-ask save keeps the game's whole
// checksum; a replay that ends elsewhere is refused (EV-14). The save is
// made in the cards package's sets; here it is built by hand: a clean
// origin, its replay steps and a sum.
func TestLoadChecksTheReplaySum(t *testing.T) {
	g, _ := recordGame(t, Setup{Seed: 5, Players: 2, Sets: []CardSet{testSet}}, 6)
	origin := savedBytes(t, g)
	p := g.Prompt()
	in := g.Allowed(p.Player)[0]
	if in.Kind == IntentDiscard {
		in.Objects = in.Objects[:p.Count]
	}
	if _, err := g.Step(in); err != nil {
		t.Fatal(err)
	}
	sum, err := g.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	nested := func(t *testing.T, origin []byte, sum uint64) []byte {
		t.Helper()
		var o map[string]json.RawMessage
		if err := json.Unmarshal(origin, &o); err != nil {
			t.Fatal(err)
		}
		o["replay"] = mustJSON(t, []ReplayStep{{Intent: in}})
		if sum != 0 {
			o["sum"] = mustJSON(t, sum)
		}
		return mustJSON(t, o)
	}
	if _, err := Load(nested(t, origin, sum), testSet); err != nil {
		t.Fatalf("the replay ends in the saved game: %v", err)
	}
	// A save from before 34.6 has no sum; it loads unchecked.
	if _, err := Load(nested(t, origin, 0), testSet); err != nil {
		t.Fatalf("no sum: %v", err)
	}
	// A changed origin the replay does not notice: the sum does (EV-14).
	changed := bytes.Replace(origin, []byte(`"win_souls":4`), []byte(`"win_souls":5`), 1)
	if bytes.Equal(changed, origin) {
		t.Fatal("no win_souls in the save")
	}
	if _, err := Load(nested(t, changed, sum), testSet); !errors.Is(err, ErrIncompatible) {
		t.Fatalf("a replay that ends elsewhere: %v, want ErrIncompatible (EV-14)", err)
	}
	if _, err := Load(nested(t, origin, sum+1), testSet); !errors.Is(err, ErrIncompatible) {
		t.Fatalf("another sum: %v, want ErrIncompatible (EV-14)", err)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestReplayChecksTheFullSum: a step record with Full set is checked
// against the whole state (EV-15). A base changed where no step's events
// or dice show it passes the chain checksums before the first anchor
// (RP-12, every anchorEvery steps); Full catches it.
func TestReplayChecksTheFullSum(t *testing.T) {
	s := Setup{Seed: 77, Players: 2, Sets: []CardSet{testSet}}
	g, _, err := NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	base := savedBytes(t, g)
	_, steps := recordGame(t, s, 30)
	if len(steps) >= anchorEvery {
		t.Fatal("the steps reach an anchor; the chain alone would catch it")
	}
	played, err := Replay(s, steps)
	if err != nil {
		t.Fatal(err)
	}
	full, err := played.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	last := len(steps) - 1
	steps[last].Full = full
	if _, err = ReplayFrom(base, steps, testSet); err != nil {
		t.Fatalf("the replay ends in the played state: %v", err)
	}
	changed := bytes.Replace(base, []byte(`"win_souls":4`), []byte(`"win_souls":5`), 1)
	if bytes.Equal(changed, base) {
		t.Fatal("no win_souls in the save")
	}
	steps[last].Full = 0
	if _, err = ReplayFrom(changed, steps, testSet); err != nil {
		t.Fatalf("without Full the chain does not see the change: %v", err)
	}
	steps[last].Full = full
	_, err = ReplayFrom(changed, steps, testSet)
	if !errors.Is(err, ErrMismatch) || !strings.Contains(err.Error(), "whole state") {
		t.Fatalf("a changed whole state: %v, want ErrMismatch (EV-15)", err)
	}
}

// TestRunRefreshesMaxHP: when run stops on a prompt, a max HP that went
// down since the last check already removed its damage (R-MECH-21), so
// the last max HP is current between Apply calls (EV-16).
func TestRunRefreshesMaxHP(t *testing.T) {
	g := newTestGame(t, 2)
	g.Boosts = append(g.Boosts, Boost{Stat: StatPlayerHP, Player: 1, Amount: 2})
	g.Players[1].Damage = 1
	g.checkMaxHP()
	g.Boosts = nil // max HP 4 → 2: one damage goes (R-MECH-21)
	if g.Waiting.Kind == PromptNone {
		t.Fatal("no prompt; run would not stop at once")
	}
	if err := g.CheckInvariants(); err == nil {
		t.Fatal("a stale last max HP passes CheckInvariants (EV-16)")
	}
	g.run()
	if g.Players[1].Damage != 0 {
		t.Errorf("damage %d after run, want 0 (R-MECH-21)", g.Players[1].Damage)
	}
	if err := g.CheckInvariants(); err != nil {
		t.Errorf("after run: %v", err)
	}
}

// TestStaleMaxHPFails: CheckInvariants reports a last max HP that is not
// the current one, and one kept for an object no longer in play (EV-16).
func TestStaleMaxHPFails(t *testing.T) {
	g, _ := recordGame(t, Setup{Seed: 5, Players: 2, Sets: []CardSet{testSet}}, 10)
	if err := g.CheckInvariants(); err != nil {
		t.Fatalf("after Apply: %v", err)
	}
	g.maxHP[hpKey{p: 1}]++
	if err := g.CheckInvariants(); err == nil || !strings.Contains(err.Error(), "EV-16") {
		t.Errorf("a changed last max HP: %v, want an EV-16 error", err)
	}
	g.maxHP[hpKey{p: 1}]--
	g.maxHP[hpKey{id: g.Decks[LootDeck][0]}] = 1 // a card in a deck has no max HP
	if err := g.CheckInvariants(); err == nil || !strings.Contains(err.Error(), "EV-16") {
		t.Errorf("an extra last max HP: %v, want an EV-16 error", err)
	}
}
