package rulesengine

import (
	"encoding/json"
	"testing"
	"unsafe"
)

// TestObjectSize keeps the inline object small (EV-51, ADR 050,
// Decision 1): a field most objects leave zero goes into ObjectExtra.
func TestObjectSize(t *testing.T) {
	if n := unsafe.Sizeof(Object{}); n > 96 {
		t.Errorf("Object is %d bytes, more than 96: put the new field into ObjectExtra (docs/wiki/Rules-engine.md, Object layout)", n)
	}
}

// TestObjectExtraNilReadsZero: an object without a rare part reads as
// zero, and taking away what is not there makes no part.
func TestObjectExtraNilReadsZero(t *testing.T) {
	var o Object
	if o.Damage() != 0 || o.Counters() != nil || o.Under() != nil || o.CopyOf() != "" || o.Killer() != NoPlayer {
		t.Errorf("a new object reads %d damage, counters %v, under %v, copy %q, killer %d", o.Damage(), o.Counters(), o.Under(), o.CopyOf(), o.Killer())
	}
	o.addCounters("x", -1)
	o.clearCounters()
	o.setGains(nil)
	o.setCopies(nil)
	if o.ObjectExtra != nil {
		t.Errorf("taking nothing away made a rare part: %+v", *o.ObjectExtra)
	}
	o.addCounters("x", 2)
	if o.ObjectExtra == nil || o.CountersOf("x") != 2 {
		t.Errorf("two counters: %d", o.CountersOf("x"))
	}
}

// TestHealMakesNoExtra: healing an object with no damage makes no part.
func TestHealMakesNoExtra(t *testing.T) {
	g, _, err := NewGame(Setup{Seed: 11, Players: 2, Sets: []CardSet{testSet, abilitySet}})
	if err != nil {
		t.Fatal(err)
	}
	id := g.Players[0].Character
	g.Object(id).ObjectExtra = nil
	g.HealObject(id, 3)
	if g.Object(id).ObjectExtra != nil {
		t.Error("healing 0 damage made a rare part")
	}
}

// TestObjectExtraEmptyIsNone: an empty part saves, loads and hashes as
// none (ADR 050): a save of it writes no field of it.
func TestObjectExtraEmptyIsNone(t *testing.T) {
	plain := Object{ID: 3, Card: "x", Controller: 1}
	empty := plain
	empty.ObjectExtra = &ObjectExtra{}
	a, err := json.Marshal(plain)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(empty)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Errorf("an empty part saves as %s, none as %s", b, a)
	}
	var back Object
	if err := json.Unmarshal(a, &back); err != nil {
		t.Fatal(err)
	}
	if back.ObjectExtra != nil {
		t.Errorf("a load made a part from %s", a)
	}
	if err := json.Unmarshal([]byte(`{"id":4,"damage":2,"under":[1]}`), &back); err != nil {
		t.Fatal(err)
	}
	if back.Damage() != 2 || len(back.Under()) != 1 {
		t.Errorf("loaded damage %d, under %v; want 2 and [1]", back.Damage(), back.Under())
	}
	sum := func(o Object) uint64 {
		g := &Game{Objects: []Object{o}}
		s, err := g.Checksum()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if sum(plain) != sum(empty) {
		t.Error("an empty part hashes unlike none")
	}
}
