package rulesengine

import (
	"encoding/binary"
	"hash/fnv"
	"reflect"
	"strings"
	"testing"

	"github.com/FourSoulsRepo/rules_engine/msg"
)

// The inline hash is FNV-64a, as ADR 050 Decision 2 names it: the same
// sum as hash/fnv over the bytes hash.go describes.
func TestHasherIsFNV64a(t *testing.T) {
	h := newHasher()
	h.int(-2)
	h.int(300)
	h.bool(true)
	h.str("the_d6")
	h.u64(1 << 40)

	b := binary.AppendVarint(nil, -2)
	b = binary.AppendVarint(b, 300)
	b = append(b, 1) // true
	b = binary.AppendVarint(b, 6)
	b = append(b, "the_d6"...)
	b = binary.LittleEndian.AppendUint64(b, 1<<40)
	want := fnv.New64a()
	if _, err := want.Write(b); err != nil {
		t.Fatal(err)
	}
	if h.sum != want.Sum64() {
		t.Fatalf("sum %x, hash/fnv %x", h.sum, want.Sum64())
	}
}

// TestHashCoversEveryField is the guard of ADR 050 (Decision 2, item 4):
// every field the saved state holds is in its checksum, and every field
// of an intent and an event is in the step chain. For each field, by
// reflection over the types, it changes only that field and requires
// the sum to change; a slice gets one element and a pointer a value
// first, so the fields inside are checked too. A field added later and
// not written in hash.go fails here with its path.
func TestHashCoversEveryField(t *testing.T) {
	t.Run("checksum", func(t *testing.T) {
		g := new(Game)
		coverFields(t, reflect.ValueOf(g).Elem(), "Game", func() uint64 {
			sum, err := g.Checksum()
			if err != nil {
				t.Fatal(err)
			}
			return sum
		})
	})
	t.Run("chain", func(t *testing.T) {
		g := new(Game)
		var in Intent
		ev := make([]Event, 1)
		sum := func() uint64 {
			s, err := g.chainWith(in, ev)
			if err != nil {
				t.Fatal(err)
			}
			return s
		}
		coverFields(t, reflect.ValueOf(&in).Elem(), "Intent", sum)
		coverFields(t, reflect.ValueOf(&ev[0]).Elem(), "Event", sum)
		coverFields(t, reflect.ValueOf(&g.RNG).Elem(), "RNG", sum)
		coverFields(t, reflect.ValueOf(&g.Chain).Elem(), "Chain", sum)
	})
}

var (
	keyType   = reflect.TypeFor[msg.Key]()
	extraType = reflect.TypeFor[*ObjectExtra]()
)

// coverFields changes v and everything in it, one field at a time, and
// fails each change that leaves sum unchanged. It puts each field back.
func coverFields(t *testing.T, v reflect.Value, path string, sum func() uint64) {
	t.Helper()
	changes := func(what string, change func()) {
		t.Helper()
		before := sum()
		change()
		if sum() == before {
			t.Errorf("%s: %s does not change the hash; write it in hash.go", path, what)
		}
	}
	old := reflect.New(v.Type()).Elem()
	old.Set(v)
	defer v.Set(old)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		changes("a new value", func() { v.SetInt(v.Int() + 7) })
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		changes("a new value", func() { v.SetUint(v.Uint() + 7) })
	case reflect.Bool:
		changes("a new value", func() { v.SetBool(!v.Bool()) })
	case reflect.String:
		changes("a new value", func() { v.SetString(v.String() + "x") })
	case reflect.Interface:
		// The four kinds of message value (msg.Arg).
		for _, x := range []any{1, 2, "1", CardValue{Card: "1"}, PlayerValue{Player: 1}} {
			changes(reflect.TypeOf(x).String(), func() { v.Set(reflect.ValueOf(x)) })
		}
	case reflect.Pointer:
		if v.Type() == extraType {
			// An empty rare part is none: a save writes none of it (ADR 050).
			before := sum()
			v.Set(reflect.New(v.Type().Elem()))
			if sum() != before {
				t.Errorf("%s: an empty ObjectExtra changes the hash; it must hash as nil", path)
			}
			// From empty, each field alone must make it count (empty).
			coverFields(t, v.Elem(), path+"*", sum)
			// From a part that counts, each field must be hashed too.
			x, ok := v.Interface().(*ObjectExtra)
			if !ok {
				t.Fatalf("%s: not an *ObjectExtra", path)
			}
			x.Damage = 1
			coverFields(t, v.Elem(), path+"*(damage 1)", sum)
			return
		}
		changes("a value instead of nil", func() { v.Set(reflect.New(v.Type().Elem())) })
		coverFields(t, v.Elem(), path+"*", sum)
	case reflect.Slice:
		changes("one element", func() { v.Set(reflect.MakeSlice(v.Type(), 1, 1)) })
		coverFields(t, v.Index(0), path+"[0]", sum)
	case reflect.Array:
		for i := range v.Len() {
			coverFields(t, v.Index(i), path+"["+string(rune('0'+i))+"]", sum)
		}
	case reflect.Struct:
		if v.Type() == keyType {
			changes("a new key", func() {
				k, ok := v.Addr().Interface().(*msg.Key)
				if !ok {
					t.Fatalf("%s: not a msg.Key", path)
				}
				if err := k.UnmarshalText([]byte(k.String() + "x")); err != nil {
					t.Fatal(err)
				}
			})
			return
		}
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if !f.IsExported() || f.Tag.Get("json") == "-" {
				continue // not saved, so not hashed
			}
			if strings.Count(path, ".") > 12 {
				t.Fatalf("%s: nested too deep; a type inside itself?", path)
			}
			coverFields(t, v.Field(i), path+"."+f.Name, sum)
		}
	default:
		t.Errorf("%s: no hash test for a %s; add one here and write it in hash.go", path, v.Kind())
	}
}

// A message value of another kind would not read back from a save, so
// the checksum refuses it instead of hashing it some way.
func TestChecksumRefusesUnknownMessageValue(t *testing.T) {
	g := new(Game)
	g.Waiting.Text = msg.Msg{Args: msg.Args{{Name: "x", Value: 1.5}}}
	if _, err := g.Checksum(); err == nil || !strings.Contains(err.Error(), "float64") {
		t.Fatalf("err %v, want one naming the float64 value", err)
	}
	if _, err := g.chainWith(Intent{}, []Event{{Label: g.Waiting.Text}}); err == nil {
		t.Fatal("the chain hashed an unknown message value")
	}
}
