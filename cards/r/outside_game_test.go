package r

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// eventOf is the only event of a kind about card in events.
func eventOf(t *testing.T, events []engine.Event, kind engine.EventKind, card engine.CardRef) engine.Event {
	t.Helper()
	var out []engine.Event
	for _, e := range events {
		if e.Kind == kind && e.Card == card {
			out = append(out, e)
		}
	}
	if len(out) != 1 {
		t.Fatalf("%d %s events of %s, want 1: %+v", len(out), kind, card, out)
	}
	return out[0]
}

// 37.26: Dogma: "put a card named The Harbingers from outside the game
// into a monster slot"; put into discard, it leaves the game (R-CARD-40,
// S-DCR #19). Both events say so, and a card of the monster deck's does
// not: the Clotty that fills a slot, Dogma in its discard.
func TestHarbingersEventsSayOutsideTheGame(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:       []engine.SituationPlayer{seat("isaac"), seat("cain")},
		Monsters:      []engine.CardRef{"dogma", "the_harbingers"},
		MonsterDamage: map[engine.CardRef]int{"dogma": 3},
	})
	tb.G.ForceRolls(6)
	ev := tb.Do(engine.Intent{Player: 0, Kind: engine.IntentAttack}, "dogma", "ask.slot 1")
	if e := eventOf(t, ev, engine.EvDiscarded, "the_harbingers"); e.Text != engine.TextOutside {
		t.Errorf("The Harbingers in discard: text %q, want %q", e.Text, engine.TextOutside)
	}
	if e := eventOf(t, ev, engine.EvCardRevealed, "the_harbingers"); e.Text != engine.TextOutside || e.Source != 0 {
		t.Errorf("The Harbingers arrives: text %q source %d, want %q and no source", e.Text, e.Source, engine.TextOutside)
	}
	if e := eventOf(t, ev, engine.EvDiscarded, "dogma"); e.Text != "" {
		t.Errorf("Dogma goes to the monster discard: text %q, want none", e.Text)
	}
	for _, e := range ev {
		if e.Kind == engine.EvCardRevealed && e.Card == "clotty" && e.Text != "" {
			t.Errorf("the Clotty comes from the monster deck: text %q, want none", e.Text)
		}
	}
}

// Emergency Contact puts The Harbingers into the monster deck (Q-79):
// from there it comes as any monster of the deck.
func TestHarbingersFromTheMonsterDeck(t *testing.T) {
	tb := setup(t, engine.SituationSetup{Players: []engine.SituationPlayer{seat("isaac"), seat("cain")}, Monsters: []engine.CardRef{"fatty", "fly"}})
	for _, e := range tb.RevealFromDeck("the_harbingers") {
		if e.Kind == engine.EvCardRevealed && e.Card == "the_harbingers" && e.Text != "" {
			t.Errorf("drawn from the deck: text %q, want none", e.Text)
		}
	}
}

// Friendly Ball: "Put a monster from under this in a monster slot." A
// card under an object is outside the game (R-ZONE-13); the event names
// the ball it comes from.
func TestFriendlyBallMonsterComesFromTheBall(t *testing.T) {
	tb := setup(t, engine.SituationSetup{Players: []engine.SituationPlayer{seat("isaac", "friendly_ball"), seat("cain")}, Monsters: []engine.CardRef{"leech", "fatty"}})
	ball := tb.Find(0, "friendly_ball")
	tb.Activate(0, "friendly_ball", 0, "leech")
	tb.G.Object(ball).Charged = true
	ev := tb.Activate(0, "friendly_ball", 1, "ask.slot 1")
	if e := eventOf(t, ev, engine.EvCardRevealed, "leech"); e.Text != engine.TextOutside || e.Source != ball {
		t.Errorf("text %q source %d, want %q from the ball (%d)", e.Text, e.Source, engine.TextOutside, ball)
	}
}
