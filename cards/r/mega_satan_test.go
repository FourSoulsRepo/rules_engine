package r

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// TestMegaSatanAtSetup: Mega Satan! revealed while setup fills the
// monster slots takes a new slot, and both normal slots still fill
// (19.283).
func TestMegaSatanAtSetup(t *testing.T) {
	for _, players := range []int{2, 4} {
		g, _, err := engine.NewGame(engine.Setup{
			Seed: 1, Players: players, Sets: sets,
			Tops: map[string][]engine.CardRef{"monster": {"mega_satan", "fly", "clotty"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		// Card text: "If they would be put in a monster slot, expand
		// monster slots by 1 and put them in that new slot" (R-ABIL-23);
		// setup reveals 2 monsters into 2 slots (R-SETUP-04). So 3 slots.
		if len(g.Monsters) != 3 {
			t.Fatalf("%d players: %d monster slots, want 3", players, len(g.Monsters))
		}
		for i, want := range []engine.CardRef{"fly", "clotty", "mega_satan"} {
			s := g.Monsters[i].Cards
			if len(s) != 1 || g.Object(s[0]).Card != want {
				t.Fatalf("%d players: monster slot %d holds %v, want only %s", players, i, s, want)
			}
		}
	}
}
