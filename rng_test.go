package rulesengine

import (
	"slices"
	"testing"
)

// TestRNGKnownAnswer pins the first numbers of NewRNG(42) (ADR 048,
// Decision 6, EV-11).
//
// The values below are the generator's own output, written down once.
// Here that is the point, not a shortcut past the rules: records play
// forever, so the sequence itself is the spec. A change to PCG, Intn or
// Shuffle that alters it breaks every saved game and record; this test
// fails first. The golden test in cards (TestGolden) pins whole games.
func TestRNGKnownAnswer(t *testing.T) {
	r := NewRNG(42)
	var got []int
	for range 8 {
		got = append(got, r.Intn(1_000_000))
	}
	want := []int{252725, 41186, 183732, 392268, 984656, 417530, 305486, 208032}
	if !slices.Equal(got, want) {
		t.Errorf("Intn(1_000_000) × 8 = %v, want %v", got, want)
	}
	order := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	r.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	wantOrder := []int{0, 4, 2, 3, 9, 7, 8, 5, 6, 1}
	if !slices.Equal(order, wantOrder) {
		t.Errorf("Shuffle(0..9) = %v, want %v", order, wantOrder)
	}
	if d := r.D6(); d != 4 {
		t.Errorf("D6 = %d, want 4", d)
	}
}
