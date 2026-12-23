package msg

import (
	"encoding/json"
	"reflect"
	"testing"
	"unicode/utf8"
)

// TestArgsJSONMatchesStdlib checks the typed writer against json.Marshal
// for every value kind and for strings that need escapes (18.17).
func TestArgsJSONMatchesStdlib(t *testing.T) {
	strs := []string{
		"", "plain", `quote " and \ back`, "<b>&</b>", "tab\there\nnew\rcr",
		"\b\f\x00\x01\x1f", "  and  ", "bad \xff utf8", "héllo wörld 🂡",
	}
	for _, s := range strs {
		args := Args{Str("s", s), CardArg("c", CardRef(s)), N("n", -42), PlayerArg("p", 3)}
		got, err := args.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		want, err := json.Marshal(map[string]any{"s": s, "c": CardValue{Card: CardRef(s)}, "n": -42, "p": PlayerValue{Player: 3}})
		if err != nil {
			t.Fatal(err)
		}
		// The map sorts its keys; compare value by value instead.
		var a, b map[string]any
		if err := json.Unmarshal(got, &a); err != nil {
			t.Fatalf("%q: not JSON: %s", s, got)
		}
		if err := json.Unmarshal(want, &b); err != nil {
			t.Fatal(err)
		}
		for k := range b {
			if !reflect.DeepEqual(a[k], b[k]) {
				t.Errorf("%q: key %s: got %v, want %v", s, k, a[k], b[k])
			}
		}
		for _, v := range []any{s, CardValue{Card: CardRef(s)}, -42, PlayerValue{Player: 3}} {
			one, err := appendValue(nil, v)
			if err != nil {
				t.Fatal(err)
			}
			std, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			if string(one) != string(std) {
				t.Errorf("%#v: got %s, want %s", v, one, std)
			}
		}
	}
}

// FuzzArgsJSON: the typed writer gives the bytes json.Marshal gives for
// each kind of value, and what it writes reads back to the same values
// (18.17, EV-59).
func FuzzArgsJSON(f *testing.F) {
	f.Add("s", "plain", -42, 3)
	f.Add("", "<b>&</b>\u2028", 0, 0)
	f.Add("x\xff", "\x00\t\"\\", 1<<40, -1)
	f.Fuzz(func(t *testing.T, name, s string, n, p int) {
		args := Args{Str(name, s), CardArg(name+"c", CardRef(s)), N(name+"n", n), PlayerArg(name+"p", PlayerID(p))}
		for _, a := range args {
			got, err := appendValue(nil, a.Value)
			if err != nil {
				t.Fatal(err)
			}
			want, err := json.Marshal(a.Value)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(want) {
				t.Fatalf("%#v: got %s, want %s", a.Value, got, want)
			}
		}
		key, err := json.Marshal(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := appendJSONString(nil, name); string(got) != string(key) {
			t.Fatalf("name %q: got %s, want %s", name, got, key)
		}
		data, err := args.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		var back Args
		if err := json.Unmarshal(data, &back); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		if !utf8.ValidString(name) || !utf8.ValidString(s) {
			return // invalid UTF-8 reads back as U+FFFD
		}
		if !reflect.DeepEqual(back, args) {
			t.Fatalf("%s reads back as %#v, want %#v", data, back, args)
		}
	})
}
