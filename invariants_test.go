package rulesengine

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// invariantGame is a game of the fuzz cards some steps in, so stacks,
// hands and play areas hold cards; it passes CheckInvariants.
func invariantGame(t *testing.T) *Game {
	t.Helper()
	g, _, err := NewGame(Setup{Seed: 5, Players: 3, Sets: fuzzSets, BonusSouls: true})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 80 && !g.Over; i++ {
		p := g.PromptFor(g.Prompt().Who()[0])
		allowed := g.Allowed(p.Player)
		in := allowed[(i*7)%len(allowed)]
		if in.Kind == IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		if _, err := g.Step(in); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	if err := g.CheckInvariants(); err != nil {
		t.Fatalf("the base game: %v", err)
	}
	return g
}

// abilityCard is a card of the game with an ability and no modes.
func abilityCard(t *testing.T, g *Game) CardRef {
	t.Helper()
	for _, d := range g.cards.defs {
		if len(d.Abilities) > 0 && len(d.Abilities[0].Modes) == 0 {
			return d.Ref
		}
	}
	t.Fatal("no card with an ability")
	return ""
}

// TestCheckInvariantsCatches breaks a valid state one way per invariant;
// CheckInvariants names each (ADR 048, Decision 5). It never panics.
func TestCheckInvariantsCatches(t *testing.T) {
	base := invariantGame(t)
	data, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	card := abilityCard(t, base)
	hand := func(g *Game) PlayerID {
		for _, pl := range g.Players {
			if len(pl.Hand) > 0 {
				return pl.ID
			}
		}
		t.Fatal("no hand holds a card")
		return 0
	}
	choose := func(g *Game, c Choice, options int) {
		g.Choice = &c
		g.Waiting = Prompt{Kind: PromptChoose, Player: 0, Options: make([]Msg, options), Purpose: c.Purpose}
	}
	cases := []struct {
		name string
		brk  func(g *Game)
		want string
	}{
		// The game is for 2 to 4 (GS-09).
		{"one player", func(g *Game) { g.Players = g.Players[:1] }, "1 players"},
		{"five players", func(g *Game) {
			for len(g.Players) < 5 {
				g.Players = append(g.Players, Player{ID: PlayerID(len(g.Players))})
			}
		}, "5 players"},
		{"no players", func(g *Game) { g.Players = nil }, "0 players"},
		// Seats are in turn order (R-TURN-01): seat i is player i.
		{"seat id", func(g *Game) { g.Players[1].ID = 2 }, "seat 1 holds player 2"},
		{"seat id -1", func(g *Game) { g.Players[0].ID = -1 }, "seat 0 holds player -1"},
		// An object's id is its index (Game.Objects).
		{"object id", func(g *Game) { g.Objects[3].ID = 4 }, "object 4 sits at index 3"},
		{"object id -1", func(g *Game) { g.Objects[3].ID = -1 }, "object -1 sits at index 3"},
		{"no objects", func(g *Game) { g.Objects = nil }, "no objects"},
		// Counters are never below 0 (R-MECH-12, R-MECH-13).
		{"object counters", func(g *Game) { g.Objects[2].Extra().Counters = []Counter{{Count: -1}} }, "object 2 has -1"},
		{"player counters", func(g *Game) { g.Players[1].Counters = []Counter{{Name: "x", Count: -2}} }, "player 1 has -2"},
		{"loot played", func(g *Game) { g.Players[0].LootPlayed = -1 }, "player 0 has a count of -1"},
		{"turn loot plays", func(g *Game) { g.Turn.LootPlays = -1 }, "the turn has a count of -1"},
		{"turn attacks", func(g *Game) { g.Turn.Attacks = -1 }, "the turn has a count of -1"},
		// A 2 vs 2 game is for 4 players (R-WIN-05).
		{"teams", func(g *Game) { g.Teams = []int{0, 1, 0} }, "teams"},
		// Seats the game reads.
		{"active 9", func(g *Game) { g.Turn.Active = 9 }, "Turn.Active: names player 9"},
		{"active -1", func(g *Game) { g.Turn.Active = NoPlayer }, "active player -1"},
		{"holder 9", func(g *Game) { g.Priority.Holder = 9 }, "Priority.Holder: names player 9"},
		{"waiting 9", func(g *Game) { g.Waiting.Player = 9 }, "Waiting.Player: names player 9"},
		{"waiting -1", func(g *Game) { g.Waiting.Player = NoPlayer }, "waits on player -1"},
		{"waiting players", func(g *Game) { g.Waiting.Players = []PlayerID{0, 7} }, "Waiting.Players[1]: names player 7"},
		{"controller 99", func(g *Game) { g.Objects[5].Controller = 99 }, "state.Objects[5].Controller: names player 99"},
		{"boost player", func(g *Game) { g.Boosts = append(g.Boosts, Boost{Player: 3}) }, "state.Boosts[0].Player: names player 3"},
		// Objects the state names.
		{"hand id", func(g *Game) {
			p := hand(g)
			g.Players[p].Hand[0] = 99999
		}, "Hand[0]: names object 99999"},
		{"hand id -1", func(g *Game) {
			p := hand(g)
			g.Players[p].Hand[0] = -1
		}, "names object -1"},
		{"stack source", func(g *Game) { g.Stack = append(g.Stack, StackItem{Kind: StackAbility, Source: 99999}) }, "Source: names object 99999"},
		{"stack target", func(g *Game) {
			g.Stack = append(g.Stack, StackItem{Kind: StackAbility, Targets: []Chosen{{Object: -3}}})
		}, "Targets[0].Object: names object -3"},
		{"attack target", func(g *Game) { g.Attack.Target = ObjectID(len(g.Objects)) }, "Attack.Target: names object"},
		// Cards and abilities: every card has a definition; an ability
		// is one its card has.
		{"unknown card", func(g *Game) { g.Objects[4].Card = "no_such_card" }, `names card "no_such_card"`},
		{"unknown ability", func(g *Game) {
			g.Stack = append(g.Stack, StackItem{Kind: StackAbility, Ability: AbilityRef{Card: card, Index: 50}})
		}, "names ability 50 of"},
		// An open choice can carry out every option it lists.
		{"options", func(g *Game) { choose(g, Choice{Purpose: ChooseMonsterSlot, Slots: []int{0}}, 3) }, "lists 3 options"},
		{"choice without ask", func(g *Game) { choose(g, Choice{Purpose: ChooseAnswer}, 1) }, "lacks what its answer needs"},
		{"choice seat", func(g *Game) { choose(g, Choice{Purpose: ChooseCursed, Slots: []int{0, 8}, Objects: []ObjectID{1}}, 2) }, "lacks"},
		// A waiting Ask finds its effect after a Load (askEffectOf).
		{"ask effect", func(g *Game) {
			choose(g, Choice{Purpose: ChooseAnswer, Ask: &Asking{Ability: AbilityRef{Card: card}, Key: 999, Effect: 40}}, 1)
		}, "names effect 40"},
		{"ask roll", func(g *Game) {
			choose(g, Choice{Purpose: ChooseAnswer, Ask: &Asking{Ability: AbilityRef{Card: card}, Key: 999, RollResult: 9}}, 1)
		}, "roll result 9"},
		// The old checks still fire: no negative ¢.
		{"cents", func(g *Game) { g.Players[0].Cents = -1 }, "player 0 has -1 cents"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g, err := base.loadState(data)
			if err != nil {
				t.Fatal(err)
			}
			tc.brk(g)
			err = noPanic(g.CheckInvariants)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}

// noPanic runs f and turns a panic into an error.
func noPanic(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return f()
}

// saveTree is a save as generic JSON, for edits by path.
func saveTree(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestLoadRefusesBrokenSaves: the probe saves of the review (EV-08) are
// refused at Load with ErrInvalidState, never a panic (ADR 048,
// Decision 5).
func TestLoadRefusesBrokenSaves(t *testing.T) {
	g := invariantGame(t)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Load(data, fuzzSets...); err != nil {
		t.Fatalf("the good save: %v", err)
	}
	// obj and list read the save's shape; a wrong shape fails the test.
	obj := func(v any) map[string]any {
		m, ok := v.(map[string]any)
		if !ok {
			t.Fatalf("%v is no object", v)
		}
		return m
	}
	list := func(v any) []any {
		l, ok := v.([]any)
		if !ok {
			t.Fatalf("%v is no list", v)
		}
		return l
	}
	first := func(m map[string]any, key string) map[string]any { return obj(list(m[key])[0]) }
	cases := map[string]func(m map[string]any){
		"turn.active=9":      func(m map[string]any) { obj(m["turn"])["active"] = 9 },
		"waiting.player=9":   func(m map[string]any) { obj(m["waiting"])["player"] = 9 },
		"waiting.player=-1":  func(m map[string]any) { obj(m["waiting"])["player"] = -1 },
		"players=[]":         func(m map[string]any) { m["players"] = []any{} },
		"objects=[]":         func(m map[string]any) { m["objects"] = []any{} },
		"unknown hand id":    func(m map[string]any) { first(m, "players")["hand"] = []any{123456} },
		"controller=99":      func(m map[string]any) { first(m, "objects")["controller"] = 99 },
		"players[].id=-1":    func(m map[string]any) { first(m, "players")["id"] = -1 },
		"objects[].id=-1":    func(m map[string]any) { first(m, "objects")["id"] = -1 },
		"unknown card":       func(m map[string]any) { first(m, "objects")["card"] = "no_such_card" },
		"five players":       func(m map[string]any) { m["players"] = append(list(m["players"]), list(m["players"])[:2]...) },
		"priority.holder=-1": func(m map[string]any) { obj(m["priority"])["holder"] = -1 },
	}
	for name, brk := range cases {
		t.Run(name, func(t *testing.T) {
			m := saveTree(t, data)
			brk(m)
			bad, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			err = noPanic(func() error {
				_, lerr := Load(bad, fuzzSets...)
				return lerr
			})
			if !errors.Is(err, ErrInvalidState) {
				t.Errorf("Load: %v, want ErrInvalidState", err)
			}
			err = noPanic(func() error {
				_, rerr := Resume(bad, StateMeaning, fuzzSets...)
				return rerr
			})
			if !errors.Is(err, ErrInvalidState) {
				t.Errorf("Resume: %v, want ErrInvalidState", err)
			}
		})
	}
}

// TestLoadMutatedSaves changes one number of a real save at a time, as
// the review's probe did (EV-08): each save either fails to load, or
// loads and plays 50 allowed steps without a panic (ADR 048,
// Decision 5).
func TestLoadMutatedSaves(t *testing.T) {
	g := invariantGame(t)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var paths [][]any // the path of every number in the save
	var walk func(v any, path []any)
	walk = func(v any, path []any) {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				walk(e, append(append([]any(nil), path...), k))
			}
		case []any:
			for i, e := range x {
				walk(e, append(append([]any(nil), path...), i))
			}
		case float64:
			paths = append(paths, path)
		}
	}
	walk(saveTree(t, data), nil)
	set := func(m map[string]any, path []any, v float64) {
		var at any = m
		for i, k := range path {
			last := i == len(path)-1
			// walk made string keys for objects, int keys for lists.
			switch c := at.(type) {
			case map[string]any:
				if ks, ok := k.(string); ok {
					if last {
						c[ks] = v
					}
					at = c[ks]
				}
			case []any:
				if ki, ok := k.(int); ok {
					if last {
						c[ki] = v
					}
					at = c[ki]
				}
			}
		}
	}
	// Map order is random, so the paths are sorted for a fixed order.
	keys := make([]string, len(paths))
	byKey := map[string][]any{}
	for i, p := range paths {
		keys[i] = fmt.Sprint(p...)
		byKey[keys[i]] = p
	}
	slices.Sort(keys)
	stride := max(len(keys)/400, 1)
	loaded := 0
	for n := 0; n < len(keys); n += stride {
		path := byKey[keys[n]]
		for _, v := range []float64{-1, 9, 99999} {
			m := saveTree(t, data)
			if path[0] == "rng" {
				continue // any RNG state is valid
			}
			set(m, path, v)
			bad, err := json.Marshal(m)
			if err != nil {
				t.Fatal(err)
			}
			err = noPanic(func() error {
				l, lerr := Load(bad, fuzzSets...)
				if lerr != nil {
					return nil //nolint:nilerr // refused: fine
				}
				loaded++
				for i := 0; i < 50 && !l.Over; i++ {
					p := l.PromptFor(l.Prompt().Who()[0])
					allowed := l.Allowed(p.Player)
					if len(allowed) == 0 {
						return nil
					}
					in := allowed[(i*5+n)%len(allowed)]
					if in.Kind == IntentDiscard {
						in.Objects = in.Objects[:p.Count]
					}
					if _, serr := l.Step(in); serr != nil {
						return nil //nolint:nilerr // refused: fine
					}
				}
				return nil
			})
			if err != nil {
				t.Errorf("%v = %v: %v", path, v, err)
			}
		}
	}
	t.Logf("%d of %d mutated saves loaded", loaded, 3*((len(keys)+stride-1)/stride))
}

// TestNewGameRefusesDuplicateCharacters: each seat is dealt a character
// card (R-SETUP-07), so no more seats get one than its copies (EV-07).
func TestNewGameRefusesDuplicateCharacters(t *testing.T) {
	_, _, err := NewGame(Setup{Seed: 1, Players: 2, Sets: []CardSet{testSet}, Characters: []CardRef{"hero_a", "hero_a"}})
	if err == nil || !strings.Contains(err.Error(), "given to 2 seats") {
		t.Errorf("got %v, want a refusal", err)
	}
	if _, _, err := NewGame(Setup{Seed: 1, Players: 2, Sets: []CardSet{testSet}, Characters: []CardRef{"hero_a", "hero_b"}}); err != nil {
		t.Errorf("two characters: %v", err)
	}
}
