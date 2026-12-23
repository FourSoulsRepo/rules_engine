package cards

import (
	"bytes"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// FuzzLoadState changes saves of real-set games at the JSON level and
// loads them (EV-24): a number set to an edge value or moved by one, a
// value copied from elsewhere in the save (an id, a zone, a seat), a
// field or list element removed or doubled. Load either refuses it, or
// the state passes CheckInvariants and 50 Allowed and Step calls, the
// views and a save never panic or return an *InternalError (ADR 048,
// Decision 5).
//
// base picks one of a few saves made when the target starts
// (loadBases); each change takes up to five bytes of muts.
//
//	go test -run '^$' -fuzz=FuzzLoadState -fuzztime=5m -fuzzminimizetime=5s ./cards/
func FuzzLoadState(f *testing.F) {
	bases := loadBases(f)
	for i := range bases {
		f.Add(uint8(i), []byte{})
		f.Add(uint8(i), longSeed(uint64(30+i), 40))
	}
	f.Fuzz(func(t *testing.T, base uint8, muts []byte) {
		b := bases[int(base)%len(bases)]
		data, err := mutateSave(b.data, &fuzzBytes{b: muts})
		if err != nil {
			t.Fatal(err)
		}
		g, err := engine.Load(data, b.sets...)
		if err != nil {
			return
		}
		if err := g.CheckInvariants(); err != nil {
			t.Fatalf("loaded, but: %v", err)
		}
		playLoaded(t, g)
	})
}

// loadBase is a save and the sets it loads with.
type loadBase struct {
	data []byte
	sets []engine.CardSet
}

// loadBases are saves of real-set games: early and late, 2 to 4
// players, 2 vs 2 with giving ¢, a Krampus challenge, and one made
// while a nested question waits (a save with steps to replay, 19.177).
func loadBases(f *testing.F) []loadBase {
	f.Helper()
	var out []loadBase
	add := func(s engine.Setup, steps int, nested bool) {
		g, _, err := engine.NewGame(s)
		if err != nil {
			f.Fatal(err)
		}
		rng := rand.New(rand.NewPCG(s.Seed, 5)) //nolint:gosec // test moves, not security
		for i := 0; (i < steps || nested && !g.NestedAsk()) && i < 20*steps && !g.Over; i++ {
			p := g.PromptFor(g.Prompt().Who()[0])
			in := pick(rng, g.Allowed(p.Player))
			if in.Kind == engine.IntentDiscard {
				in.Objects = in.Objects[:p.Count]
			}
			if in.Kind == engine.IntentGive {
				in.Amount = 1
			}
			if _, err = g.Step(in); err != nil {
				f.Fatal(err)
			}
		}
		data, err := g.Save()
		if err != nil {
			f.Fatal(err)
		}
		out = append(out, loadBase{data, s.Sets})
	}
	add(engine.Setup{Seed: 1, Players: 2, Sets: Sets(), BonusSouls: true}, 20, false)
	add(engine.Setup{Seed: 2, Players: 3, Sets: Sets(), BonusSouls: true, Rooms: true}, 400, false)
	add(engine.Setup{Seed: 3, Players: 4, Sets: Sets(), BonusSouls: true, Teams: []int{0, 1, 0, 1}, GiveCents: true}, 800, false)
	add(krampusSetup(4, krampusLevels[1]), 150, false)
	add(engine.Setup{Seed: 5, Players: 2, Sets: Sets(), BonusSouls: true, Rooms: true}, 100, true)
	return out
}

// playLoaded plays 50 steps of a loaded game, the first allowed intent
// or a random one, and asks for the views and a save. A refusal or an
// empty Allowed may be the changed state's own; a panic or an
// *InternalError is an engine bug.
func playLoaded(t *testing.T, g *engine.Game) {
	t.Helper()
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // test moves, not security
	for i := 0; i < 50 && !g.Over; i++ {
		who := g.Prompt().Who()
		if len(who) == 0 {
			break
		}
		p := g.PromptFor(who[0])
		allowed := g.Allowed(p.Player)
		if len(allowed) == 0 {
			break
		}
		in := pick(rng, allowed)
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:min(p.Count, len(in.Objects))]
		}
		if in.Kind == engine.IntentGive {
			in.Amount = 1
		}
		_, err := g.Step(in)
		var ie *engine.InternalError
		if errors.As(err, &ie) {
			t.Fatalf("step %d: %+v: %v\n%s", i, in, ie.Value, ie.Stack)
		}
		if err != nil {
			break
		}
	}
	_ = g.View(engine.Viewer{Kind: engine.ViewSpectator})
	_ = g.View(engine.Viewer{Kind: engine.ViewJudge})
	for p := range g.Players {
		_ = g.View(engine.Viewer{Kind: engine.ViewPlayer, Player: engine.PlayerID(p)})
	}
	if _, err := g.Save(); err != nil {
		t.Fatalf("save after the steps: %v", err)
	}
}

// maxSaveMutations caps the changes to one save: each one walks the
// whole decoded save.
const maxSaveMutations = 8

// mutateSave makes up to maxSaveMutations changes to a save, read from
// r. Numbers stay json.Number, so a big one keeps every digit.
func mutateSave(data []byte, r *fuzzBytes) ([]byte, error) {
	if r.done() {
		return data, nil
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	for m := 0; m < maxSaveMutations && !r.done(); m++ {
		var slots []jsonSlot
		walkJSON(root, func(v any) { root = v }, nil, &slots)
		at := func() jsonSlot { return slots[(int(r.next())<<8|int(r.next()))%len(slots)] }
		s := at()
		switch op := r.next(); op % 6 {
		case 0: // an edge value
			s.set(edgeValues[int(op/6)%len(edgeValues)])
		case 1: // a number moved by one, up or down
			if n, ok := s.get().(json.Number); ok {
				if v, err := n.Int64(); err == nil {
					d := int64(1)
					if op&8 != 0 {
						d = -1
					}
					s.set(json.Number(strconv.FormatInt(v+d, 10)))
				}
			}
		case 2, 3: // a value copied from another place
			s.set(copyJSON(at().get()))
		case 4: // removed
			if s.del != nil {
				s.del()
			}
		case 5: // a list element doubled
			if s.dup != nil {
				s.dup()
			}
		}
	}
	return json.Marshal(root)
}

// edgeValues are the values a change may put anywhere in a save.
var edgeValues = []any{
	json.Number("0"), json.Number("-1"), json.Number("1"), json.Number("2"), json.Number("7"),
	json.Number("100000"), json.Number("-9223372036854775808"), json.Number("9223372036854775807"),
	json.Number("18446744073709551615"), json.Number("0.5"),
	"", "x", "isaac", true, false, nil,
	map[string]any{},
	[]any{},
}

// copyJSON copies a decoded value, so a list copied into itself is no
// cycle.
func copyJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[k] = copyJSON(e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = copyJSON(e)
		}
		return out
	}
	return v
}

// jsonSlot is one place in a decoded save: its value, how to set it, and
// for a field or list element how to remove it; a list element can also
// be doubled.
type jsonSlot struct {
	get      func() any
	set      func(any)
	del, dup func()
}

// walkJSON lists every place in v, v itself first; set replaces v in its
// parent. Map keys are walked in order, so a change is the same each run.
func walkJSON(v any, set func(any), del func(), out *[]jsonSlot) {
	*out = append(*out, jsonSlot{get: func() any { return v }, set: set, del: del})
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			walkJSON(x[k], func(n any) { x[k] = n }, func() { delete(x, k) }, out)
		}
	case []any:
		for i := range x {
			n := len(*out)
			walkJSON(x[i], func(e any) { x[i] = e },
				func() { set(slices.Delete(slices.Clone(x), i, i+1)) }, out)
			(*out)[n].dup = func() { set(slices.Insert(slices.Clone(x), i, x[i])) }
		}
	}
}
