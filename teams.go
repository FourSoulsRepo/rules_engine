package rulesengine

import (
	"errors"
	"fmt"
	"slices"
)

// The 2 vs 2 game (ADR 040, R-WIN-05).
const (
	teamPlayers = 4 // R-WIN-05
	teamSize    = 2 // R-WIN-05
)

// checkTeams checks a team per seat (ADR 040, item 4.2): 4 players, two
// in team 0 and two in team 1, and no challenge. Nil teams is a
// free-for-all game.
func checkTeams(teams []int, players int, challenge bool) error {
	if teams == nil {
		return nil
	}
	if challenge {
		return errors.New("teams: a challenge is played without teams (ADR 040)")
	}
	if players != teamPlayers || len(teams) != teamPlayers {
		return fmt.Errorf("teams: %d teams for %d players; 2 vs 2 is for %d players (R-WIN-05)", len(teams), players, teamPlayers)
	}
	var count [2]int
	for seat, t := range teams {
		if t != 0 && t != 1 {
			return fmt.Errorf("teams: seat %d has team %d; teams are 0 and 1 (R-WIN-05)", seat, t)
		}
		count[t]++
	}
	if count[0] != teamSize || count[1] != teamSize {
		return fmt.Errorf("teams: %v is %d and %d; each team has %d players (R-WIN-05)", teams, count[0], count[1], teamSize)
	}
	return nil
}

// Teammate is the other player of p's team (R-WIN-05); NoPlayer in a
// game without teams.
func (g *Game) Teammate(p PlayerID) PlayerID {
	if int(p) < 0 || int(p) >= len(g.Teams) {
		return NoPlayer
	}
	for seat, t := range g.Teams {
		if PlayerID(seat) != p && t == g.Teams[p] {
			return PlayerID(seat)
		}
	}
	return NoPlayer
}

// withTeammates adds each winner's teammate, alive or dead (R-WIN-07),
// in seat order. Without teams it gives the winners as they are.
func (g *Game) withTeammates(winners []PlayerID) []PlayerID {
	if g.Teams == nil {
		return winners
	}
	out := slices.Clone(winners)
	for _, w := range winners {
		if m := g.Teammate(w); m != NoPlayer && !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	slices.Sort(out)
	return out
}
