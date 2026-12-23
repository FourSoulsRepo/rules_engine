package enginetest

import (
	"strings"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/b2"
)

// leakGame is a fresh two-player game and a deck card none of whose
// copies has left the decks: no viewer may see it (R-ZONE-04).
func leakGame(t *testing.T) (*engine.Game, engine.ObjectID) {
	t.Helper()
	g, _, err := engine.NewGame(engine.Setup{Seed: 5, Players: 2, Sets: []engine.CardSet{b2.Set}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range g.Decks[engine.LootDeck] {
		card, inDeck := g.Object(id).Card, true
		for i := range g.Objects {
			o := &g.Objects[i]
			if o.Card == card && o.Zone.Kind != engine.ZoneDeck && o.Zone.Kind != engine.ZoneGone {
				inDeck = false
			}
		}
		if inDeck && id != 0 {
			return g, id
		}
	}
	t.Fatal("no loot card is only in the deck")
	return nil, 0
}

// TestLeakWatchCleanGame: a game the engine plays sends no leak.
func TestLeakWatchCleanGame(t *testing.T) {
	g, _ := leakGame(t)
	w := NewLeakWatch(g)
	for step := range 200 {
		if g.Over {
			break
		}
		p := g.Prompt()
		allowed := g.Allowed(p.Player)
		in := allowed[step%len(allowed)]
		if in.Kind == engine.IntentDiscard {
			in.Objects = in.Objects[:p.Count]
		}
		ev, err := g.Apply(in)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Check(g, ev); err != nil {
			t.Fatalf("step %d: %v", step, err)
		}
	}
}

// TestLeakWatchFindsPlantedLeaks: each planted leak is found, by what
// it shows.
func TestLeakWatchFindsPlantedLeaks(t *testing.T) {
	cases := []struct {
		name  string
		plant func(g *engine.Game, hid engine.ObjectID) []engine.Event
		want  string
	}{
		{"public event shows a deck card", func(g *engine.Game, hid engine.ObjectID) []engine.Event {
			return []engine.Event{{Kind: engine.EvDiscarded, Player: 0, Object: hid, Card: g.Object(hid).Card}}
		}, "hidden deck object"},
		{"public event names a deck card's ID", func(_ *engine.Game, hid engine.ObjectID) []engine.Event {
			return []engine.Event{{Kind: engine.EvPrevented, Player: 0, Source: hid}}
		}, "names hidden deck object"},
		{"message names a hidden card", func(g *engine.Game, hid engine.ObjectID) []engine.Event {
			return []engine.Event{{Kind: engine.EvRandomPick, Player: 0, Label: engine.AskNone.Msg(engine.CardArg("card", g.Object(hid).Card))}}
		}, "hidden from this viewer"},
		{"filtered private event keeps the old ID", func(g *engine.Game, hid engine.ObjectID) []engine.Event {
			// Player 0 looted it: player 1 must get no trace (EV-22).
			return []engine.Event{{Kind: engine.EvLooted, Player: 0, Object: hid, Card: g.Object(hid).Card, Private: true, Prev: hid}}
		}, "names object"},
		{"stack item shows a deck card", func(g *engine.Game, hid engine.ObjectID) []engine.Event {
			return []engine.Event{{Kind: engine.EvStackAdded, Player: 0, Item: &engine.StackItem{Source: hid, Card: g.Object(hid).Card}}}
		}, "Item: names hidden deck object"},
		{"view shows a deck card as revealed", func(g *engine.Game, hid engine.ObjectID) []engine.Event {
			g.Attack.Revealed = hid // ViewBase shows it to all (R-ATK-08)
			return nil
		}, "view.Revealed"},
		{"prompt text names a hidden card", func(g *engine.Game, hid engine.ObjectID) []engine.Event {
			// Every viewer but the chooser and the judge checks the words.
			g.Waiting.Text = engine.AskNone.Msg(engine.CardArg("card", g.Object(hid).Card))
			return nil
		}, "view.Waiting.Text"},
		{"another seat's hand card is shown", func(g *engine.Game, _ engine.ObjectID) []engine.Event {
			h := g.Players[1].Hand[0]
			return []engine.Event{{Kind: engine.EvGainedCents, Player: 0, Object: h, Card: g.Object(h).Card}}
		}, "as its card"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g, hid := leakGame(t)
			w := NewLeakWatch(g)
			err := w.Check(g, c.plant(g, hid))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("got %v, want an error with %q", err, c.want)
			}
		})
	}
}
