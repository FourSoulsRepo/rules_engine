package rulesengine

import (
	"fmt"
	"reflect"
	"slices"
)

// The trigger scan as it was before 34.13: every event lists the cards
// in play and every face of each, and reads every ability, with no index
// by event kind (EV-44). TriggersMatch compares it with collectTriggers
// and the "as" abilities' scan (trigger_index_test.go).

// TriggersMatch reports how the triggers and "as" abilities e finds now
// differ from the full scan, or nil. The game is left as it was.
func TriggersMatch(g *Game, e Event) error {
	was := g.PendingTriggers
	g.PendingTriggers = nil
	g.collectTriggers(e)
	got := g.PendingTriggers
	g.PendingTriggers = was
	if want := g.slowCollectTriggers(e); !reflect.DeepEqual(got, want) {
		return fmt.Errorf("%s: triggers\n%+v\nfull scan\n%+v", e.Kind, got, want)
	}
	var gotAs []PendingTrigger
	if g.cards.anyOn[e.Kind] {
		g.eachWorking(func(id ObjectID) { gotAs = g.appendMatches(gotAs, id, AsAbility, e) })
	}
	var wantAs []PendingTrigger
	for _, id := range g.slowWorking() {
		wantAs = g.slowAppendMatches(wantAs, id, AsAbility, e)
	}
	if !reflect.DeepEqual(gotAs, wantAs) {
		return fmt.Errorf("%s: as abilities\n%+v\nfull scan\n%+v", e.Kind, gotAs, wantAs)
	}
	return nil
}

// TriggerKinds lists every event kind some card of g waits for.
func TriggerKinds(g *Game) []EventKind {
	var out []EventKind
	for k := range g.cards.anyOn {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// MaxHPCheckChanges runs checkMaxHP on a copy of g and reports whether it
// changed anything.
func MaxHPCheckChanges(g *Game) bool {
	return g.clone(false).checkMaxHP()
}

func (g *Game) slowCollectTriggers(e Event) []PendingTrigger {
	var out []PendingTrigger
	check := func(id ObjectID) { out = g.slowAppendMatches(out, id, Triggered, e) }
	for _, id := range g.slowWorking() {
		check(id)
	}
	if e.Prev != 0 && g.Object(e.Prev).Zone.Kind != ZoneInPlay {
		check(e.Prev)
	}
	if e.Kind == EvGainedSoul && e.Object != 0 && g.kindOf(e.Object) != BonusSoulCard {
		check(e.Object)
	}
	if e.Kind == EvEnteredPlay && e.Object != 0 && slices.Contains(g.ShopItems(), e.Object) {
		check(e.Object)
	}
	for _, l := range g.Lingering {
		a := g.ability(l.Ability)
		if a.Trigger.On == e.Kind && a.Trigger.Match != nil && a.Trigger.Match(g, l.Source, e) {
			out = append(out, PendingTrigger{
				Ability: l.Ability, Source: l.Source, Controller: l.Controller,
				On: e.Kind, EventPlayer: e.Player, EventAmount: e.Amount, EventStack: e.StackID, EventObject: e.Object, EventSource: e.Source, EventBy: e.By,
			})
		}
	}
	return out
}

func (g *Game) slowWorking() []ObjectID {
	out := g.inPlay()
	for _, id := range g.BonusSouls {
		if g.Object(id).Zone.Kind == ZoneOutside {
			out = append(out, id)
		}
	}
	return out
}

func (g *Game) slowAppendMatches(dst []PendingTrigger, id ObjectID, kind AbilityKind, e Event) []PendingTrigger {
	for _, face := range g.facesOf(id) {
		def, ok := g.cards.find(face)
		if !ok {
			continue
		}
		for i, a := range def.Abilities {
			if a.Kind == kind && a.Trigger.On == e.Kind && a.Trigger.Match != nil && a.Trigger.Match(g, id, e) {
				dst = append(dst, PendingTrigger{
					Ability: AbilityRef{Card: face, Index: i}, Source: id, Controller: g.abilityController(id),
					On: e.Kind, EventPlayer: e.Player, EventAmount: e.Amount, EventStack: e.StackID, EventObject: e.Object, EventSource: e.Source, EventBy: e.By,
				})
			}
		}
	}
	return dst
}
