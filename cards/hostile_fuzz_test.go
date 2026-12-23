package cards

import (
	"bytes"
	"errors"
	"math"
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// FuzzHostile plays FuzzSets games with intents a bad client may send
// mixed in (EV-23): a random kind, unknown ones too; ids that are
// negative, past the end or twice; huge or negative Choice and Amount;
// another seat's name; an allowed intent changed a little. One step in
// four is such an intent. After each one:
//
//   - the engine does not panic and returns no *InternalError (ADR 048);
//   - a refused intent leaves the Save bytes as they were (N-04);
//   - an accepted one is in Allowed (N-04), and its record holds only the
//     fields its kind uses (ADR 048, Decision 1).
//
// One step in eight also asks the read-only questions a client may ask
// with any id (Blocked, BlockedCard, BlockedTurn, Aims, the views); they
// must not change the state.
//
//	go test -run '^$' -fuzz=FuzzHostile -fuzztime=5m -fuzzminimizetime=5s ./cards/
func FuzzHostile(f *testing.F) {
	f.Add(uint64(1), uint8(0), []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add(uint64(42), uint8(2), bytes.Repeat([]byte{4, 1, 0, 6, 2, 9, 3}, 80))
	for i, flags := range []uint8{0, 64 + 4, 64 + 16 + 2, 128 + 64 + 32 + 16 + 2} {
		f.Add(uint64(4*i), flags, longSeed(uint64(20+i), 3000)) // deepCheck seeds
	}
	f.Fuzz(func(t *testing.T, seed uint64, flags uint8, data []byte) {
		playHostile(t, setsSetup(seed, flags), shortSouls(flags), data)
	})
}

func playHostile(t *testing.T, s engine.Setup, souls int, data []byte) {
	t.Helper()
	g, _, err := engine.NewGame(s)
	if err != nil {
		t.Fatal(err)
	}
	if souls > 0 {
		g.WinSouls = souls
	}
	base, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	var steps []engine.StepRecord
	r := &fuzzBytes{b: data}
	for i := 0; i < maxFuzzSteps && !r.done() && !g.Over; i++ {
		mode := r.next()
		if mode&0x1c == 0 {
			checkReadOnly(t, g, r, i)
		}
		if mode&3 != 0 {
			p, _, in, ok := nextMove(g, r)
			if !ok {
				t.Fatalf("step %d: nothing allowed, prompt %+v", i, p)
			}
			st, err := g.Step(in)
			if err != nil {
				t.Fatalf("step %d: allowed %+v refused: %v", i, in, err)
			}
			steps = append(steps, st)
			continue
		}
		who := g.Prompt().Who()
		if len(who) == 0 {
			t.Fatalf("step %d: nobody is asked, prompt %+v", i, g.Prompt())
		}
		seat := who[int(r.next())%len(who)]
		allowed := g.Allowed(seat)
		if len(allowed) == 0 {
			t.Fatalf("step %d: nothing allowed for player %d", i, seat)
		}
		in := hostileIntent(g, r, seat, allowed)
		var legal []engine.Intent // what in's player may send
		count := 0
		if int(in.Player) >= 0 && int(in.Player) < len(g.Players) {
			legal, count = g.Allowed(in.Player), g.PromptFor(in.Player).Count
		}
		before, err := g.Save()
		if err != nil {
			t.Fatal(err)
		}
		st, err := g.Step(in)
		var ie *engine.InternalError
		switch {
		case errors.As(err, &ie):
			t.Fatalf("step %d: %+v: %v\n%s", i, in, ie.Value, ie.Stack)
		case errors.Is(err, engine.ErrBroken):
			t.Fatalf("step %d: %+v: %v", i, in, err)
		case err != nil:
			after, err := g.Save()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(before, after) {
				t.Fatalf("step %d: refused %+v changed the state (N-04)", i, in)
			}
			continue
		}
		steps = append(steps, st)
		if !inAllowed(in, legal, count) {
			t.Fatalf("step %d: %+v accepted but not allowed: %+v (N-04)", i, in, legal)
		}
		if want := canonical(in); !sameIntent(st.Intent, want) {
			t.Fatalf("step %d: recorded %+v, want %+v (ADR 048, Decision 1)", i, st.Intent, want)
		}
		if err := g.CheckInvariants(); err != nil {
			t.Fatalf("step %d after %+v: %v", i, in, err)
		}
	}
	checkTeamWin(t, g)
	if deepCheck(s.Seed) { // the clean records replay (A-08)
		if _, err := engine.ReplayFrom(base, steps, s.Sets...); err != nil {
			t.Fatalf("replay: %v (A-08)", err)
		}
	}
}

// hostileIntent makes an intent a bad client may send as seat, from the
// input: often an allowed one, changed.
func hostileIntent(g *engine.Game, r *fuzzBytes, seat engine.PlayerID, allowed []engine.Intent) engine.Intent {
	n := len(g.Objects)
	id := func() engine.ObjectID {
		switch c := r.next(); c % 8 {
		case 0:
			return engine.ObjectID(-1 - int(c>>3)%3) // negative
		case 1:
			return engine.ObjectID(n + int(c>>3)%3) // past the end
		default:
			return engine.ObjectID((int(r.next())<<8 | int(r.next())) % n)
		}
	}
	num := func() int {
		c := r.next()
		if c&3 == 0 {
			return []int{math.MinInt, math.MaxInt, -1 << 40, 1 << 40, -1, math.MaxInt32 + 1}[int(c>>2)%6]
		}
		return int(c>>2) - 16 // -16 to 47
	}
	in := allowed[int(r.next())%len(allowed)]
	in.Objects = slices.Clone(in.Objects)
	switch r.next() % 8 {
	case 0: // anything, of any kind, unknown ones too
		in = engine.Intent{Player: seat, Kind: engine.IntentKind(int(r.next())%16 - 2), Choice: num(), Amount: num()}
		for k := r.next() % 5; k > 0; k-- {
			in.Objects = append(in.Objects, id())
		}
	case 1:
		in.Choice = num()
	case 2:
		in.Amount = num()
	case 3: // one object changed
		if len(in.Objects) == 0 {
			in.Objects = []engine.ObjectID{id()}
		} else {
			in.Objects[int(r.next())%len(in.Objects)] = id()
		}
	case 4: // one object twice
		if len(in.Objects) > 0 {
			in.Objects = append(in.Objects, in.Objects[int(r.next())%len(in.Objects)])
		}
	case 5: // one object more
		in.Objects = append(in.Objects, id())
	case 6: // another kind, the same fields
		in.Kind = engine.IntentKind(int(r.next()) % 11)
	case 7: // another seat's name, or none
		in.Player = engine.PlayerID(int(r.next())%(len(g.Players)+2) - 1)
	}
	return in
}

// checkReadOnly asks what a client may ask with any id, for any seat:
// the state must stay the same.
func checkReadOnly(t *testing.T, g *engine.Game, r *fuzzBytes, step int) {
	t.Helper()
	before, err := g.Checksum()
	if err != nil {
		t.Fatal(err)
	}
	seat := engine.PlayerID(int(r.next()) % len(g.Players))
	id := engine.ObjectID((int(r.next())<<8|int(r.next()))%(len(g.Objects)+4) - 2)
	_ = g.BlockedCard(seat, id)
	_ = g.Blocked(seat)
	_ = g.BlockedTurn(seat)
	_ = g.Aims(g.Allowed(seat))
	_ = g.View(engine.Viewer{Kind: engine.ViewPlayer, Player: seat})
	_ = g.View(engine.Viewer{Kind: engine.ViewSpectator})
	if after, err := g.Checksum(); err != nil || after != before {
		t.Fatalf("step %d: a read-only call changed the state (err %v)", step, err)
	}
}

// canonical is in with only the fields its kind uses (usedFields; ADR
// 048, Decision 1); an unknown kind uses none.
func canonical(in engine.Intent) engine.Intent {
	use := usedFields[in.Kind]
	out := engine.Intent{Player: in.Player, Kind: in.Kind}
	if use.objects {
		out.Objects = in.Objects
	}
	if use.choice {
		out.Choice = in.Choice
	}
	if use.amount {
		out.Amount = in.Amount
	}
	return out
}

// inAllowed says whether in is one of legal, as Allowed's comment reads
// it: a discard sends count different cards of the template, an order
// the template's cards in any order, an offer of ¢ any Amount from 1 to
// the template's; any other intent is one of the list, its unused fields
// aside.
func inAllowed(in engine.Intent, legal []engine.Intent, count int) bool {
	in = canonical(in)
	for _, a := range legal {
		a = canonical(a)
		if a.Player != in.Player || a.Kind != in.Kind {
			continue
		}
		switch in.Kind {
		case engine.IntentDiscard:
			if len(in.Objects) == count && distinctIn(in.Objects, a.Objects) {
				return true
			}
		case engine.IntentOrder:
			x, y := slices.Clone(a.Objects), slices.Clone(in.Objects)
			slices.Sort(x)
			slices.Sort(y)
			if slices.Equal(x, y) {
				return true
			}
		case engine.IntentGive:
			if a.Choice == in.Choice && in.Amount >= 1 && in.Amount <= a.Amount {
				return true
			}
		default:
			if sameIntent(a, in) {
				return true
			}
		}
	}
	return false
}

// distinctIn says whether ids are different and all in from.
func distinctIn(ids, from []engine.ObjectID) bool {
	for i, id := range ids {
		if !slices.Contains(from, id) || slices.Contains(ids[:i], id) {
			return false
		}
	}
	return true
}
