package cards

import (
	"reflect"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// TestCardDefsReadOnly: every game with the same sets shares one card
// index (EV-46), so nothing may write into a definition. After whole
// random games with every set and both challenges, each object's
// definition is still its set's own: the same values, the same code
// and the same slices.
func TestCardDefsReadOnly(t *testing.T) {
	if testing.Short() {
		t.Skip("plays whole games")
	}
	var setups []engine.Setup
	for i := range 4 {
		seed := uint64(i + 1)
		setups = append(setups, engine.Setup{Seed: seed, Players: 2 + i%3, Sets: Sets(), BonusSouls: true, Rooms: seed%2 == 1, DeckRatios: seed%3 == 0})
	}
	setups = append(setups, krampusSetup(1, engine.DifficultyHard), trickSetup(2, engine.DifficultyHard))
	loads := newLoadCheck(nil)
	for _, s := range setups {
		g, _ := simulate(t, s, loads)
		printed := printedDefs(s.Sets)
		for id := range g.Objects {
			oid := engine.ObjectID(id)
			ref := g.CardOf(oid)
			want, ok := printed[ref]
			if !ok {
				t.Fatalf("seed %d: card %s of object %d is in no set", s.Seed, ref, id)
			}
			if path := changedField(reflect.ValueOf(g.Def(oid)), reflect.ValueOf(*want), "CardDef"); path != "" {
				t.Errorf("seed %d: card %s changed during the game: %s", s.Seed, ref, path)
			}
		}
	}
}

// printedDefs are the sets' own definitions, borrowed ones included
// (ADR 010).
func printedDefs(sets []engine.CardSet) map[engine.CardRef]*engine.CardDef {
	out := map[engine.CardRef]*engine.CardDef{}
	add := func(s *engine.CardSet) {
		for i := range s.Cards {
			if _, ok := out[s.Cards[i].Ref]; !ok {
				out[s.Cards[i].Ref] = &s.Cards[i]
			}
		}
	}
	for i := range sets {
		add(&sets[i])
	}
	for _, s := range sets {
		for _, r := range s.Reprints {
			if r.From != nil {
				add(r.From)
			}
		}
	}
	return out
}

// changedField names the first field where a and b differ, "" if none.
// It does not follow references: functions, slices, maps and pointers
// match when they are the same one, so a write into the index's copy
// of a definition shows, and a shared slice is not walked.
func changedField(a, b reflect.Value, path string) string {
	switch a.Kind() {
	case reflect.Struct:
		for i := range a.NumField() {
			if p := changedField(a.Field(i), b.Field(i), path+"."+a.Type().Field(i).Name); p != "" {
				return p
			}
		}
		return ""
	case reflect.Func, reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Chan:
		if a.Pointer() != b.Pointer() {
			return path
		}
		return ""
	case reflect.Slice:
		if a.Pointer() != b.Pointer() || a.Len() != b.Len() {
			return path
		}
		return ""
	case reflect.Interface:
		if a.IsNil() != b.IsNil() {
			return path
		}
		if a.IsNil() {
			return ""
		}
		return changedField(a.Elem(), b.Elem(), path)
	case reflect.Array:
		for i := range a.Len() {
			if p := changedField(a.Index(i), b.Index(i), path); p != "" {
				return p
			}
		}
		return ""
	default:
		if !a.Equal(b) {
			return path
		}
		return ""
	}
}
