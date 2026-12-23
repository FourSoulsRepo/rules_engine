package rulesengine

import (
	"slices"
	"sync"
	"testing"
)

// TestCardIndexShared: games with the same sets share one card index
// (EV-46): NewGame, Load, BuildTable and Clone. Other sets, or a copy
// of a set in other storage, get their own.
func TestCardIndexShared(t *testing.T) {
	s := Setup{Seed: 3, Players: 2, Sets: fuzzSets}
	a, _, err := NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	s.Seed = 4
	b, _, err := NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	if a.cards != b.cards {
		t.Fatal("two games with the same sets built two indexes")
	}
	data, err := a.Save()
	if err != nil {
		t.Fatal(err)
	}
	l, err := Load(data, fuzzSets...)
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Clone()
	if err != nil {
		t.Fatal(err)
	}
	tb, err := BuildTable(SituationSetup{Players: []SituationPlayer{{Character: "hero_a"}, {Character: "hero_b"}}}, fuzzSets...)
	if err != nil {
		t.Fatal(err)
	}
	for name, g := range map[string]*Game{"Load": l, "Clone": c, "Snapshot": a.Snapshot(), "BuildTable": tb} {
		if g.cards != a.cards {
			t.Errorf("%s built its own index", name)
		}
	}

	only, _, err := NewGame(Setup{Seed: 3, Players: 2, Sets: []CardSet{testSet}})
	if err != nil {
		t.Fatal(err)
	}
	if only.cards == a.cards {
		t.Error("a game with other sets shares the index")
	}
	// The same sets in the other order are another list: the order of
	// the definitions differs.
	swapped, _, err := NewGame(Setup{Seed: 3, Players: 2, Sets: []CardSet{abilitySet, testSet}})
	if err != nil {
		t.Fatal(err)
	}
	if swapped.cards == a.cards {
		t.Error("sets in another order share the index")
	}
	// A clone of a set may be changed; it must not get the cached index.
	changed := testSet
	changed.Cards = slices.Clone(testSet.Cards)
	changed.Cards[0].HP = 9
	ch, _, err := NewGame(Setup{Seed: 3, Players: 2, Sets: []CardSet{changed, abilitySet}})
	if err != nil {
		t.Fatal(err)
	}
	if ch.cards == a.cards {
		t.Fatal("a changed copy of a set shares the index")
	}
	if d, _ := ch.cards.find("hero_a"); d.HP != 9 {
		t.Errorf("changed hero_a HP %d, want 9 (the changed copy)", d.HP)
	}
	if d, _ := a.cards.find("hero_a"); d.HP != 2 {
		t.Errorf("hero_a HP %d, want 2 (testSet)", d.HP)
	}
}

// TestCardIndexCacheBound: the cache keeps at most maxCachedIndexes
// lists; the oldest goes first, and its sets build a new index.
func TestCardIndexCacheBound(t *testing.T) {
	first, err := cachedIndex(testSet)
	if err != nil {
		t.Fatal(err)
	}
	for range maxCachedIndexes {
		s := testSet
		s.Cards = slices.Clone(testSet.Cards)
		if _, err = cachedIndex(s); err != nil {
			t.Fatal(err)
		}
	}
	indexCache.mu.Lock()
	n := len(indexCache.entries)
	indexCache.mu.Unlock()
	if n > maxCachedIndexes {
		t.Fatalf("%d cached indexes, want at most %d", n, maxCachedIndexes)
	}
	again, err := cachedIndex(testSet)
	if err != nil {
		t.Fatal(err)
	}
	if again == first {
		t.Error("the oldest index stayed past the bound")
	}
}

// TestCardIndexConcurrent: rooms on many goroutines set up and load
// games at once (the server); each set list still gets one index. Run
// it with -race.
func TestCardIndexConcurrent(t *testing.T) {
	lists := [][]CardSet{fuzzSets, {testSet}, {abilitySet, testSet}}
	got := make([][]*cardIndex, len(lists))
	for i := range got {
		got[i] = make([]*cardIndex, 8)
	}
	var wg sync.WaitGroup
	for i, sets := range lists {
		for j := range uint64(8) {
			wg.Go(func() {
				g, _, err := NewGame(Setup{Seed: j, Players: 2, Sets: sets})
				if err != nil {
					t.Error(err)
					return
				}
				data, err := g.Save()
				if err != nil {
					t.Error(err)
					return
				}
				l, err := Load(data, sets...)
				if err != nil {
					t.Error(err)
					return
				}
				if l.cards != g.cards {
					t.Error("Load built its own index")
				}
				got[i][j] = g.cards
			})
		}
	}
	wg.Wait()
	for i := range lists {
		for j := range got[i] {
			if got[i][j] != got[i][0] {
				t.Errorf("list %d: game %d has another index", i, j)
			}
		}
	}
}
