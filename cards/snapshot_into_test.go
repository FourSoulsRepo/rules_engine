package cards

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// dirtyCopy is a copy of another game, played on: the used scratch game
// a bot hands SnapshotInto. Its object list is longer than most games'.
func dirtyCopy(t testing.TB) *engine.Game {
	t.Helper()
	s := engine.Setup{Seed: 5, Players: 4, Sets: Sets(), BonusSouls: true, Rooms: true}
	g, _, err := engine.NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	playSteps(t, g, rand.New(rand.NewPCG(5, 5)), 400, nil) //nolint:gosec // test moves, not security
	return g.Snapshot()
}

// sameAsSnapshot says whether d is the game s is: the same checksum and
// the same save bytes, or the same save error. Then both take the same
// steps; they must stay the same game.
func sameAsSnapshot(t testing.TB, s, d *engine.Game, seed uint64) error {
	t.Helper()
	if err := sameSum(s, d); err != nil {
		return err
	}
	a, errA := s.Save()
	b, errB := d.Save()
	if (errA == nil) != (errB == nil) || !bytes.Equal(a, b) {
		return fmt.Errorf("save differs (%w, %w):\n%s\n%s", errA, errB, a, b)
	}
	rng := rand.New(rand.NewPCG(seed, 3)) //nolint:gosec // test moves, not security
	for step := range 8 {
		if s.Over {
			break
		}
		allowed := s.Allowed(s.Prompt().Player)
		if len(allowed) == 0 {
			break
		}
		in := pick(rng, allowed)
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:s.Prompt().Count]
		}
		_, errA := s.Apply(in)
		_, errB := d.Apply(in)
		if (errA == nil) != (errB == nil) {
			return fmt.Errorf("step %d: apply %w, copy %w", step, errA, errB)
		}
		if err := sameSum(s, d); err != nil {
			return fmt.Errorf("step %d: %w", step, err)
		}
	}
	return nil
}

// sameSum compares two games' checksums.
func sameSum(a, b *engine.Game) error {
	sa, err := a.Checksum()
	if err != nil {
		return err
	}
	sb, err := b.Checksum()
	if err != nil {
		return err
	}
	if sa != sb {
		return fmt.Errorf("checksum %x, copy %x", sa, sb)
	}
	return nil
}

// checkSnapshotInto copies g into dst and checks the copy against
// Snapshot; it returns the used dst for the next copy.
func checkSnapshotInto(t testing.TB, g, dst *engine.Game, seed uint64) *engine.Game {
	t.Helper()
	before, err := g.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	dst = g.SnapshotInto(dst)
	if err := enginetest.NoSharingSnapshot(g, dst); err != nil {
		t.Fatal(err)
	}
	if err := sameAsSnapshot(t, g.Snapshot(), dst, seed); err != nil {
		t.Fatal(err)
	}
	if after, err := g.Checksum(); err != nil || after != before {
		t.Fatalf("steps on the copy changed the game (err %v)", err)
	}
	return dst
}

// TestSnapshotIntoIsSnapshot: a copy into a used game is the game
// Snapshot gives, every 10 steps of simulated games of every set and
// challenge (GR-40): the same checksum and save bytes, nothing shared,
// and the same game after more steps. The game itself never changes.
// The first copy goes into a longer game, later ones into the copy that
// played on.
func TestSnapshotIntoIsSnapshot(t *testing.T) {
	for name, s := range cloneSetups() {
		t.Run(name, func(t *testing.T) {
			g, _, err := engine.NewGame(s)
			if err != nil {
				t.Fatal(err)
			}
			dst := dirtyCopy(t)
			dst = checkSnapshotInto(t, g, dst, 0)
			playSteps(t, g, rand.New(rand.NewPCG(s.Seed, 99)), 600, func(step int) { //nolint:gosec // test moves, not security
				if step%10 == 0 {
					dst = checkSnapshotInto(t, g, dst, uint64(step)) //nolint:gosec // step is small
				}
			})
		})
	}
}

// TestSnapshotIntoNil makes a new copy; into itself it panics.
func TestSnapshotIntoNil(t *testing.T) {
	g, _, err := engine.NewGame(engine.Setup{Seed: 1, Players: 2, Sets: Sets()[:1]})
	if err != nil {
		t.Fatal(err)
	}
	if c := g.SnapshotInto(nil); c == nil || c == g {
		t.Fatal("no new copy")
	}
	defer func() {
		if recover() == nil {
			t.Error("a copy into itself did not panic")
		}
	}()
	g.SnapshotInto(g)
}

// FuzzSnapshotInto copies a random game at a random step into a used
// game; the copy must be the game Snapshot gives (GR-40).
func FuzzSnapshotInto(f *testing.F) {
	f.Add(uint64(1), uint8(2), uint16(50), uint16(300))
	f.Add(uint64(7), uint8(4), uint16(400), uint16(10))
	f.Add(uint64(9), uint8(3), uint16(0), uint16(0))
	f.Fuzz(func(t *testing.T, seed uint64, players uint8, at, dirty uint16) {
		s := engine.Setup{Seed: seed, Players: 2 + int(players%3), Sets: Sets(), BonusSouls: true, Rooms: seed%2 == 0}
		g, _, err := engine.NewGame(s)
		if err != nil {
			t.Skip(err)
		}
		d, _, err := engine.NewGame(engine.Setup{Seed: seed + 1, Players: 4, Sets: Sets(), BonusSouls: true})
		if err != nil {
			t.Skip(err)
		}
		playSteps(t, d, rand.New(rand.NewPCG(seed, 1)), int(dirty%600), nil) //nolint:gosec // test moves, not security
		playSteps(t, g, rand.New(rand.NewPCG(seed, 2)), int(at%600), nil)    //nolint:gosec // test moves, not security
		checkSnapshotInto(t, g, d.Snapshot(), seed)
	})
}

// BenchmarkSnapshotInto is BenchmarkClone's copy into one used game, as
// a bot's playouts make it (GR-40).
func BenchmarkSnapshotInto(b *testing.B) {
	s := engine.Setup{Seed: 7, Players: 4, Sets: Sets(), BonusSouls: true, Rooms: true}
	g, _, err := engine.NewGame(s)
	if err != nil {
		b.Fatal(err)
	}
	playSteps(b, g, rand.New(rand.NewPCG(7, 99)), 300, nil) //nolint:gosec // test moves, not security
	dst := g.Snapshot()
	b.ReportAllocs()
	for b.Loop() {
		dst = g.SnapshotInto(dst)
	}
}

// BenchmarkSnapshot is the same copy by Snapshot, for comparison.
func BenchmarkSnapshot(b *testing.B) {
	s := engine.Setup{Seed: 7, Players: 4, Sets: Sets(), BonusSouls: true, Rooms: true}
	g, _, err := engine.NewGame(s)
	if err != nil {
		b.Fatal(err)
	}
	playSteps(b, g, rand.New(rand.NewPCG(7, 99)), 300, nil) //nolint:gosec // test moves, not security
	b.ReportAllocs()
	for b.Loop() {
		_ = g.Snapshot()
	}
}

// TestSnapshotIntoShallowCopy: a dst that holds g's own object list (a
// plain struct copy of g) gets a new list, not g's (GR-40).
func TestSnapshotIntoShallowCopy(t *testing.T) {
	g, _, err := engine.NewGame(engine.Setup{Seed: 1, Players: 2, Sets: Sets()[:1]})
	if err != nil {
		t.Fatal(err)
	}
	s := g.Snapshot() // its list has room, so it would be reused
	dst := *s
	checkSnapshotInto(t, s, &dst, 1)
}
