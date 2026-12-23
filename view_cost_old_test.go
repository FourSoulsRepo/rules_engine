package rulesengine

import (
	"fmt"
	"reflect"
)

// The view's stat reads as they were before 34.11: every stat scans the
// cards in play, and each player's ATK copies the game. ViewStatsMatch
// compares them with the view's own reads (view_cost_test.go).

// ViewStatsMatch reports how the view's stat sources, ATK and attack
// odds differ from the scanning reads, or nil.
func ViewStatsMatch(g *Game) error {
	vs := g.viewStats()
	for _, pl := range g.Players {
		p := pl.ID
		if got, want := vs.atkGame().PlayerATK(p), g.slowATKGame().PlayerATK(p); got != want {
			return fmt.Errorf("player %d ATK %d, scanning %d", p, got, want)
		}
		if got, want := g.playerSources(vs, p), g.slowPlayerSources(p); !reflect.DeepEqual(got, want) {
			return fmt.Errorf("player %d sources\n%+v\nscanning\n%+v", p, got, want)
		}
	}
	for id := range g.Objects {
		oid := ObjectID(id)
		if o := g.Object(oid); oid == 0 || o.Role != RoleMonster || o.Zone.Kind != ZoneInPlay {
			continue
		}
		if got, want := g.monsterSources(vs, oid), g.slowMonsterSources(oid); !reflect.DeepEqual(got, want) {
			return fmt.Errorf("monster %d sources\n%+v\nscanning\n%+v", oid, got, want)
		}
		if got, want := g.monsterSources(nil, oid), g.slowMonsterSources(oid); !reflect.DeepEqual(got, want) {
			return fmt.Errorf("monster %d sources without a view\n%+v\nscanning\n%+v", oid, got, want)
		}
	}
	if g.Attack.On {
		if got, want := g.attackOdds(vs), g.slowAttackOdds(); !reflect.DeepEqual(got, want) {
			return fmt.Errorf("attack odds\n%+v\nscanning\n%+v", got, want)
		}
	}
	return nil
}

func (g *Game) slowATKGame() *Game {
	for _, it := range g.Stack {
		if it.Kind == StackDamage && it.Attack && it.Controller == g.Turn.Active {
			return g
		}
	}
	next := *g
	next.Turn.AttackRolls++
	next.Attack.On = true
	return &next
}

func (g *Game) slowPlayerSources(p PlayerID) []StatSourceView {
	parts := g.Parts(StatPlayerHP, p, 0)
	parts = append(parts, g.slowATKGame().Parts(StatPlayerATK, p, 0)...)
	for s := range numStats {
		if notPlayerStats[s] {
			continue
		}
		for _, pt := range g.Parts(s, p, 0) {
			if flagStats[s] && pt.Amount > 0 {
				pt.Amount = 1
			}
			parts = append(parts, pt)
		}
	}
	if pt, ok := g.playerAttackDCPart(p); ok {
		parts = append(parts, pt)
	}
	out := append(g.sourceViews(append(parts, g.nextAttackRollParts(p)...)), g.shieldViews(p)...)
	return append(out, g.hiddenViews(p)...)
}

func (g *Game) slowMonsterSources(id ObjectID) []StatSourceView {
	var parts []Part
	for _, s := range []Stat{StatMonsterHP, StatMonsterDC, StatMonsterATK} {
		parts = append(parts, g.Parts(s, NoPlayer, id)...)
	}
	if g.Attack.On && g.Attack.Target == id {
		for _, pt := range g.Parts(StatAttackedDC, g.Turn.Active, 0) {
			pt.Stat = StatMonsterDC
			parts = append(parts, pt)
		}
	}
	return g.sourceViews(parts)
}

func (g *Game) slowAttackOdds() *OddsView {
	target := g.Attack.Target
	if target <= 0 || int(target) >= len(g.Objects) || g.Object(target).Zone.Kind != ZoneInPlay {
		return nil
	}
	p := g.Turn.Active
	dc := g.Evasion(target)
	parts := g.rollParts(p, true)
	bonus := sumParts(parts)
	hits := []int{}
	for d := 1; d <= 6; d++ {
		if g.rollResult(d, bonus) >= dc {
			hits = append(hits, d)
		}
	}
	next := *g
	next.Turn.AttackRolls++
	parts = append(parts, next.Parts(StatPlayerATK, p, 0)...)
	return &OddsView{DC: dc, Hits: hits, ATK: next.PlayerATK(p), Sources: g.sourceViews(parts)}
}
