package b2

import engine "github.com/FourSoulsRepo/rules_engine"

// The Dead Cat (Passive Treasure Card)
//
//	This item starts with 9 counters on it.
//	If you would take damage while this has counters on it, remove that many counters and prevent that much damage.
//	-Guppy- The first player to control 2 or more Guppy items gains the Soul of Guppy.
var theDeadCat = engine.CardDef{
	Ref:                "the_dead_cat",
	Kind:               engine.TreasureCard,
	Copies:             1,
	Guppy:              true,
	EntersWithCounters: 9,
	DamageMod: func(g *engine.Game, self engine.ObjectID, t engine.Target, n int, _ bool) int {
		o := g.Object(self)
		// Counters of any kind (R-MECH-12, 19.270). A prevention can't
		// ask, so general ones go first and a gold one last.
		if !t.IsPlayer || t.Player != o.Controller || o.AnyCounters() == 0 {
			return n
		}
		used := min(n, o.AnyCounters())
		g.RemoveAnyCounters(self, used)
		return n - used
	},
}
