package rulesengine

import "slices"

// Damage replacements (19.286). A shield ("prevent the next …") and a
// card's DamageMod ("damage you would take is reduced to 1") both
// replace the damage event (R-ABIL-29, R-ABIL-30). When more than one
// would change it, the player who takes it picks their order
// (R-ABIL-33); each applies at most once (R-ABIL-32).
//
// "Damage you would take is increased" (StatDamageTaken) keeps its
// place: after a shield that went first, before any DamageMod (step 14,
// "More damage"). With no shield first, it comes before everything.

// DamageStep is one replacement of a damage event: the target's next
// shield (Object is the card that made it), or the DamageMod of the
// card Object.
type DamageStep struct {
	Shield bool     `json:"shield,omitempty"`
	Object ObjectID `json:"object,omitempty"`
}

// PendingDamage is damage whose replacements are being applied. Done
// are the steps applied; Increased says the StatDamageTaken bonus is in
// Item.Amount.
type PendingDamage struct {
	Item      StackItem    `json:"item,omitzero"`
	Done      []DamageStep `json:"done,omitempty"`
	Increased bool         `json:"increased,omitempty"`
}

// done reports whether s was applied: a shield step by any shield, a
// card's step by that card.
func (d PendingDamage) done(s DamageStep) bool {
	return slices.ContainsFunc(d.Done, func(x DamageStep) bool {
		return x.Shield == s.Shield && (s.Shield || x.Object == s.Object)
	})
}

// replaceDamage applies d's replacements, asks for their order when
// several apply, and marks what is left.
func (g *Game) replaceDamage(d PendingDamage) {
	steps, gone := g.settleDamage(&d)
	switch {
	case gone:
	case len(steps) > 1:
		g.askDamageOrder(d, steps)
	default:
		g.markDamage(d.Item)
	}
}

// settleDamage applies d's replacements while at most one applies. It
// returns the steps to order when several apply, or gone when no damage
// is left.
func (g *Game) settleDamage(d *PendingDamage) (steps []DamageStep, gone bool) {
	for {
		steps := g.damageSteps(*d)
		switch len(steps) {
		case 0:
			g.increaseDamage(d)
			return nil, d.Item.Amount <= 0
		case 1:
			if !g.applyDamageStep(d, steps[0]) {
				return nil, true
			}
		default:
			return steps, false
		}
	}
}

// damageSteps lists the replacements not yet applied to d. With more
// than one, only those that change the damage now count: Dry Baby does
// nothing to 1 damage, Callus nothing to combat damage. A shield always
// counts: it is used up.
func (g *Game) damageSteps(d PendingDamage) []DamageStep {
	var out []DamageStep
	t := d.Item.Target
	if s, ok := g.shieldOf(t); ok && !d.done(DamageStep{Shield: true}) {
		out = append(out, DamageStep{Shield: true, Object: s.Source})
	}
	for _, id := range g.inPlay() { // e.g. Dry Baby, The Dead Cat
		if g.def(id).DamageMod != nil && !d.done(DamageStep{Object: id}) {
			out = append(out, DamageStep{Object: id})
		}
	}
	if len(out) < 2 {
		return out
	}
	kept := out[:0]
	for _, s := range out {
		if s.Shield || g.damageStepChanges(d, s) {
			kept = append(kept, s)
		}
	}
	return kept
}

// shieldOf is the first shield that protects t (R-MECH-46).
func (g *Game) shieldOf(t Target) (Shield, bool) {
	for _, s := range g.Shields {
		st := s.Target
		if st.IsPlayer == t.IsPlayer && (!t.IsPlayer || st.Player == t.Player) && (t.IsPlayer || st.Object == t.Object) {
			return s, true
		}
	}
	return Shield{}, false
}

// damageStepChanges reports whether the DamageMod of s changes d now.
// It runs on a copy of the game: a mod may remove counters (The Dead
// Cat).
func (g *Game) damageStepChanges(d PendingDamage, s DamageStep) bool {
	c, err := g.Clone()
	if err != nil {
		return true
	}
	c.increaseDamage(&d)
	n := d.Item.Amount
	return c.def(s.Object).DamageMod(c, s.Object, d.Item.Target, n, d.Item.Attack) != n
}

// increaseDamage adds "damage you would take is increased" once: the
// statics and this turn's boosts (Daddy Haunt, Ghostly Trickery; Q-46:
// they add up).
func (g *Game) increaseDamage(d *PendingDamage) {
	if d.Increased {
		return
	}
	d.Increased = true
	if d.Item.Target.IsPlayer {
		d.Item.Amount += max(g.bonus(StatDamageTaken, d.Item.Target.Player, 0), 0)
	}
}

// applyDamageStep applies one replacement to d. It reports false when
// no damage is left.
func (g *Game) applyDamageStep(d *PendingDamage, s DamageStep) bool {
	d.Done = append(slices.Clip(d.Done), s)
	if s.Shield {
		d.Item.Amount = g.shield(d.Item.Target, d.Item.Amount)
		return d.Item.Amount > 0
	}
	g.increaseDamage(d)
	mod := g.def(s.Object).DamageMod
	if mod == nil || g.Object(s.Object).Zone.Kind != ZoneInPlay {
		return d.Item.Amount > 0 // it left play while the player chose
	}
	if d.Item.Amount = mod(g, s.Object, d.Item.Target, d.Item.Amount, d.Item.Attack); d.Item.Amount <= 0 {
		t := d.Item.Target
		g.emit(Event{Kind: EvPrevented, Player: t.player(), Object: t.Object, Source: s.Object})
		return false
	}
	return true
}

// askDamageOrder asks the player who takes d which replacement applies
// first (R-ABIL-33). Each option is the card, with what that order
// gives (as 19.17).
func (g *Game) askDamageOrder(d PendingDamage, steps []DamageStep) {
	opts := make([]Msg, len(steps))
	previews := make([]ReplacementPreview, len(steps))
	for i, s := range steps {
		opts[i] = CardOption(g.CardOf(s.Object))
		previews[i] = g.previewDamage(d, s, steps)
	}
	g.ask(Choice{
		Purpose: ChooseDamageOrder, Player: d.Item.Target.player(), Rule: "R-ABIL-33", Damage: &d, Steps: steps,
		Previews: previews, Question: promptReplacementDamage.Msg(N("n", d.Item.Amount)),
	}, opts)
}

// previewDamage applies s first on a copy of the game, then any single
// replacement left, and reports the damage taken.
func (g *Game) previewDamage(d PendingDamage, s DamageStep, all []DamageStep) ReplacementPreview {
	c, err := g.Clone()
	if err != nil {
		return ReplacementPreview{}
	}
	taken := 0
	if c.applyDamageStep(&d, s) {
		steps, gone := c.settleDamage(&d)
		if len(steps) > 1 {
			return ReplacementPreview{Again: true}
		}
		if !gone {
			taken = d.Item.Amount
		}
	}
	p := ReplacementPreview{Damage: &taken}
	for _, x := range all {
		if !d.done(x) {
			p.Unused = append(p.Unused, ReplacementRef{Object: x.Object})
		}
	}
	return p
}

// answerDamageOrder applies the chosen replacement first, then goes on
// with the damage; priority then opens as after any resolution
// (R-STACK-04).
func (g *Game) answerDamageOrder(c Choice, i int) {
	d := *c.Damage
	if g.applyDamageStep(&d, c.Steps[i]) {
		g.replaceDamage(d)
	}
	if g.Waiting.Kind == PromptNone {
		g.givePriority(g.Turn.Active)
	}
}
