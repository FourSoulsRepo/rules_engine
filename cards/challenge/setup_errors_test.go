package challenge_test

import (
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/challenge"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// table builds a plain table with the given characters, for a
// challenge to start on.
func table(t *testing.T, chars ...engine.CardRef) *enginetest.Table {
	t.Helper()
	var seats []engine.SituationPlayer
	for _, c := range chars {
		seats = append(seats, engine.SituationPlayer{Character: c})
	}
	return enginetest.NewSetup(t, engine.SituationSetup{Players: seats, Monsters: []engine.CardRef{"leech", "fly"}}, sets()...)
}

// TestStartChallengeRefuses: a challenge starts only on a 2-player
// table that is no challenge yet, at one of its difficulties
// (R-COOP-01, ADR 028 Decision 4), with a rule card and a boss its
// level names (R-CHAL-01); each refusal is an error (EV-37).
func TestStartChallengeRefuses(t *testing.T) {
	notMonster := challenge.Krampus
	notMonster.Levels = []engine.ChallengeLevel{{Difficulty: engine.DifficultyNormal, Boss: "the_d6", Card: "how_the_krampus_stole_christmas_norm"}}
	notRules := challenge.Krampus
	notRules.Levels = []engine.ChallengeLevel{{Difficulty: engine.DifficultyNormal, Boss: "pilfering_krampus_norm", Card: "fly"}}
	for _, tc := range []struct {
		name  string
		chars []engine.CardRef
		c     *engine.ChallengeDef
		d     string
	}{
		{"3 players (R-COOP-01)", []engine.CardRef{"isaac", "cain", "maggy"}, &challenge.Krampus, engine.DifficultyNormal},
		{"no such difficulty", []engine.CardRef{"isaac", "cain"}, &challenge.TrickOrTreat, "competitive"},
		{"the boss is no monster", []engine.CardRef{"isaac", "cain"}, &notMonster, engine.DifficultyNormal},
		{"the rule card is no challenge card", []engine.CardRef{"isaac", "cain"}, &notRules, engine.DifficultyNormal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := table(t, tc.chars...)
			if err := tb.G.StartChallenge(tc.c, tc.d); err == nil {
				t.Fatal("the challenge started")
			}
			if tb.G.Challenge != nil {
				t.Error("a refused challenge left its state on the table")
			}
		})
	}
	t.Run("already a challenge", func(t *testing.T) {
		tb := table(t, "isaac", "cain")
		if err := tb.G.StartChallenge(&challenge.Krampus, engine.DifficultyNormal); err != nil {
			t.Fatal(err)
		}
		if err := tb.G.StartChallenge(&challenge.TrickOrTreat, engine.DifficultyNormal); err == nil {
			t.Fatal("a second challenge started on the same table")
		}
		if tb.G.Challenge.ID != challenge.Krampus.ID {
			t.Errorf("the challenge is %s, want krampus still", tb.G.Challenge.ID)
		}
	})
}

// TestChallengeOwnSetupRefuses: each challenge's own setup fails on a
// difficulty it has no numbers for, and Krampus fails when the treasure
// deck can't give the 4 presents (R-KRAMPUS-04); the error reaches the
// caller (EV-37).
func TestChallengeOwnSetupRefuses(t *testing.T) {
	for _, base := range []engine.ChallengeDef{challenge.Krampus, challenge.TrickOrTreat} {
		t.Run(base.ID+" without its numbers", func(t *testing.T) {
			c := base
			l := c.Levels[0]
			l.Difficulty = "competitive"
			c.Levels = []engine.ChallengeLevel{l}
			if err := table(t, "isaac", "cain").G.StartChallenge(&c, "competitive"); err == nil {
				t.Fatal("the challenge started at a difficulty its setup has no numbers for")
			}
		})
	}
	t.Run("krampus with 3 treasure cards", func(t *testing.T) {
		tb := table(t, "isaac", "cain")
		g := tb.G
		deck := g.Decks[engine.TreasureDeck]
		g.Decks[engine.TreasureDeck] = deck[len(deck)-3:]
		g.Discards[engine.TreasureDeck] = nil
		if err := g.StartChallenge(&challenge.Krampus, engine.DifficultyNormal); err == nil {
			t.Fatal("Krampus started with 3 presents")
		}
	})
}
