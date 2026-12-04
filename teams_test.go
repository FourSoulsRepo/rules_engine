package rulesengine_test

import (
	"slices"
	"strings"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// R-WIN-05, ADR 040 item 4.2: a team game is 4 players, two in each
// team, and no challenge; anything else is refused at setup.
func TestTeamSetupRefused(t *testing.T) {
	sets := []engine.CardSet{engine.TestSet}
	challenge := trialSetup(1)
	challenge.Teams = []int{0, 1}
	for _, c := range []struct {
		name string
		s    engine.Setup
		want string
	}{
		// R-WIN-05: 4 players.
		{"2 players", engine.Setup{Players: 2, Sets: sets, Teams: []int{0, 1}}, "2 vs 2 is for 4 players (R-WIN-05)"},
		{"3 players", engine.Setup{Players: 3, Sets: sets, Teams: []int{0, 1, 0}}, "2 vs 2 is for 4 players (R-WIN-05)"},
		// R-WIN-05: one team per seat.
		{"3 teams for 4", engine.Setup{Players: 4, Sets: sets, Teams: []int{0, 1, 0}}, "2 vs 2 is for 4 players (R-WIN-05)"},
		// R-WIN-05: two teams of two.
		{"3 and 1", engine.Setup{Players: 4, Sets: sets, Teams: []int{0, 0, 0, 1}}, "is 3 and 1; each team has 2 players (R-WIN-05)"},
		{"team 2", engine.Setup{Players: 4, Sets: sets, Teams: []int{0, 1, 2, 1}}, "seat 2 has team 2; teams are 0 and 1 (R-WIN-05)"},
		// ADR 040 item 4.2: teams and challenges never mix.
		{"challenge", challenge, "a challenge is played without teams (ADR 040)"},
	} {
		_, _, err := engine.NewGame(c.s)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.name, err, c.want)
		}
	}
}

// ADR 040 items 4.3, 4.4, 4.7: the game keeps the teams through a
// clone and a save; each seat's teammate is the other seat of its team
// (R-WIN-05); every player's view shows them. A free-for-all game has
// no teams and no teammates.
func TestTeamGame(t *testing.T) {
	teams := []int{0, 1, 0, 1} // A B A B (R-WIN-06)
	g, _, err := engine.NewGame(engine.Setup{Seed: 3, Players: 4, Sets: []engine.CardSet{engine.TestSet}, Teams: teams})
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, g *engine.Game) {
		t.Helper()
		if !slices.Equal(g.Teams, teams) {
			t.Errorf("%s: teams %v, want %v", name, g.Teams, teams)
		}
		for p, want := range []engine.PlayerID{2, 3, 0, 1} { // R-WIN-05: the other seat of the team
			if got := g.Teammate(engine.PlayerID(p)); got != want {
				t.Errorf("%s: teammate of %d is %d, want %d", name, p, got, want)
			}
		}
	}
	check("new", g)
	c, err := g.Clone()
	if err != nil {
		t.Fatal(err)
	}
	check("clone", c)
	data, err := g.Save()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := engine.Load(data, engine.TestSet)
	if err != nil {
		t.Fatal(err)
	}
	check("load", loaded)
	for p := range 4 {
		v := g.View(engine.Viewer{Kind: engine.ViewPlayer, Player: engine.PlayerID(p)})
		if !slices.Equal(v.Teams, teams) {
			t.Errorf("player %d sees teams %v, want %v", p, v.Teams, teams)
		}
	}

	free, _, err := engine.NewGame(engine.Setup{Seed: 3, Players: 4, Sets: []engine.CardSet{engine.TestSet}})
	if err != nil {
		t.Fatal(err)
	}
	if free.Teams != nil || free.Teammate(0) != engine.NoPlayer || free.View(engine.Viewer{Kind: engine.ViewJudge}).Teams != nil {
		t.Errorf("free-for-all: teams %v, teammate %d", free.Teams, free.Teammate(0))
	}
}
