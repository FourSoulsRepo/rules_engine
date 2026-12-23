package cards

import (
	"bytes"
	"reflect"
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// usedFields are the fields each intent kind carries besides Player and
// Kind, from the kind's meaning (prompt.go, IntentKind) and ADR 048,
// Decision 1. The rest is junk a client may send; Apply clears it.
var usedFields = map[engine.IntentKind]struct{ objects, choice, amount bool }{
	engine.IntentPass:     {},
	engine.IntentEndTurn:  {},
	engine.IntentDiscard:  {objects: true},               // the chosen loot cards
	engine.IntentPlayLoot: {objects: true},               // the loot card in Objects[0]
	engine.IntentChoose:   {choice: true},                // option Choice
	engine.IntentAttack:   {},                            // the target is asked after (R-ATK-01)
	engine.IntentPurchase: {},                            // the item is asked after (R-SHOP-01)
	engine.IntentActivate: {objects: true, choice: true}, // ability Choice of Objects[0]
	engine.IntentOrder:    {objects: true},               // the cards, top first
	engine.IntentThrow:    {},                            // the die of the throw prompt
	engine.IntentGive:     {choice: true, amount: true},  // Amount¢ to seat Choice (ADR 041)
}

// withJunk fills every field in's kind does not use with junk: many
// object ids and huge numbers, as the hostile client of EV-01 sent.
func withJunk(in engine.Intent) engine.Intent {
	use := usedFields[in.Kind]
	if !use.objects {
		in.Objects = make([]engine.ObjectID, 3000)
		for i := range in.Objects {
			in.Objects[i] = engine.ObjectID(i * 7)
		}
	}
	if !use.choice {
		in.Choice = 1 << 40
	}
	if !use.amount {
		in.Amount = 1 << 62
	}
	return in
}

// sample is a game waiting where the honest intent in is allowed.
type sample struct {
	g  *engine.Game
	in engine.Intent
}

// kindSamples keeps one sample for each intent kind. Seeded random games
// reach every kind but a discard; that comes from a table (discardSample).
func kindSamples(t *testing.T) map[engine.IntentKind]sample {
	t.Helper()
	out := map[engine.IntentKind]sample{engine.IntentDiscard: discardSample(t)}
	for seed := uint64(1); seed <= 400 && len(out) < len(usedFields); seed++ {
		g, _, err := engine.NewGame(engine.Setup{Seed: seed, Players: 2 + int(seed%3), Sets: Sets(), GiveCents: true})
		if err != nil {
			t.Fatal(err)
		}
		r := engine.NewRNG(seed)
		for step := 0; step < 400 && !g.Over; step++ {
			who := g.Prompt().Who()
			p := g.PromptFor(who[r.Intn(len(who))])
			allowed := g.Allowed(p.Player)
			for _, in := range allowed {
				if _, ok := out[in.Kind]; ok {
					continue
				}
				c, err := g.Clone()
				if err != nil {
					t.Fatal(err)
				}
				out[in.Kind] = sample{c, in}
			}
			in := allowed[r.Intn(len(allowed))]
			if in.Kind == engine.IntentDiscard {
				in.Objects = in.Objects[:p.Count]
			}
			if _, err := g.Step(in); err != nil {
				t.Fatalf("seed %d step %d: allowed %+v refused: %v", seed, step, in, err)
			}
		}
	}
	return out
}

// discardSample ends the turn of a player with 12 loot cards: the hand
// size step asks for a discard down to 10 (R-TURN-11).
func discardSample(t *testing.T) sample {
	t.Helper()
	hand := slices.Repeat([]engine.CardRef{"a_penny"}, 12)
	g, err := engine.BuildTable(engine.SituationSetup{Players: []engine.SituationPlayer{
		{Character: "isaac", Hand: hand}, {Character: "cain"},
	}}, Sets()...)
	if err != nil {
		t.Fatal(err)
	}
	in := engine.Intent{Player: 0, Kind: engine.IntentEndTurn}
	for range 50 {
		if _, err := g.Step(in); err != nil {
			t.Fatalf("%+v refused: %v", in, err)
		}
		w := g.Prompt()
		if w.Kind == engine.PromptDiscard {
			return sample{g, engine.Intent{Player: w.Player, Kind: engine.IntentDiscard, Objects: g.Players[w.Player].Hand[:w.Count]}}
		}
		in = engine.Intent{Player: w.Player, Kind: engine.IntentPass}
	}
	t.Fatalf("no discard asked; prompt %+v", g.Prompt())
	return sample{}
}

// TestCanonicalIntents: an intent with junk in the fields its kind does
// not use is accepted as the bare intent and recorded clean (ADR 048,
// Decision 1, items 1 to 5).
func TestCanonicalIntents(t *testing.T) {
	samples := kindSamples(t)
	for kind := range usedFields {
		t.Run(kindName(kind), func(t *testing.T) {
			s, ok := samples[kind]
			if !ok {
				t.Fatalf("no random game reached an allowed intent of kind %d", kind)
			}
			bare := s.in
			junk := withJunk(bare)
			sent := withJunk(bare) // to see Apply leaves the caller's value alone
			a, errA := s.g.Clone()
			b, errB := s.g.Clone()
			if errA != nil || errB != nil {
				t.Fatal(errA, errB)
			}
			ra, err := a.Step(junk)
			if err != nil {
				t.Fatalf("junk %+v refused: %v; the bare intent is allowed (ADR 048, option 1)", bare, err)
			}
			rb, err := b.Step(bare)
			if err != nil {
				t.Fatalf("bare %+v refused: %v", bare, err)
			}
			// Decision 1.4: the record holds the clean intent, which is
			// the bare one: Player, Kind and the used fields (1.2, 1.3).
			if !reflect.DeepEqual(ra.Intent, rb.Intent) || !sameIntent(ra.Intent, bare) {
				t.Errorf("record intent %+v, want the bare %+v", ra.Intent, bare)
			}
			// Decision 1.4: the chain sees the clean intent.
			if ra.Checksum != rb.Checksum {
				t.Errorf("step checksum %x with junk, %x bare", ra.Checksum, rb.Checksum)
			}
			ca, errA := a.Checksum()
			cb, errB := b.Checksum()
			if errA != nil || errB != nil || ca != cb {
				t.Errorf("state checksum %x with junk, %x bare (%v, %v)", ca, cb, errA, errB)
			}
			// Decision 1.4: the save log holds the clean intent too.
			sa, errA := a.Save()
			sb, errB := b.Save()
			if errA != nil || errB != nil || !bytes.Equal(sa, sb) {
				t.Errorf("saves differ with junk (%v, %v)", errA, errB)
			}
			// Decision 1.5: the caller's value is not changed.
			if !reflect.DeepEqual(junk, sent) {
				t.Errorf("Step changed the caller's intent")
			}
		})
	}
}

// sameIntent compares intents with nil and empty Objects alike: JSON
// leaves both out.
func sameIntent(a, b engine.Intent) bool {
	return a.Player == b.Player && a.Kind == b.Kind && a.Choice == b.Choice &&
		a.Amount == b.Amount && slices.Equal(a.Objects, b.Objects)
}

func kindName(k engine.IntentKind) string {
	names := [...]string{"pass", "end_turn", "discard", "play_loot", "choose", "attack", "purchase", "activate", "order", "throw", "give"}
	return names[k]
}
