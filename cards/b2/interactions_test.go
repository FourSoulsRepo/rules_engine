package b2

// Interaction tests: card combinations and rulings from step 3 (TS-04).
// Each test names its source: the re-checked old rulings (R-07) and the
// S-RU FAQ rulings in docs/rules/open-questions.md, and Yuggy's rulings.
// The simple ones are situation files (ADR 034): testdata/situations/.

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// R-07 #4, narrowed by Q-07: a dead player takes untargeted damage, but
// nothing is marked (R-MECH-16). The rest of this case is the file
// interactions/xiii-death-xvi-the-tower-damage-after-death.json.
func TestRulingDamageToDeadPlayer(t *testing.T) {
	tb := lootTable(t, "xiii_death", "xvi_the_tower")
	tb.G.Players[0].ExtraLootPlays = 1
	tb.Play(0, "xiii_death", foe)
	before := tb.G.Players[1].Damage
	tb.G.ForceRolls(1) // each player takes 1 damage
	tb.Play(0, "xvi_the_tower")
	if d := tb.G.Players[1].Damage; d != before {
		t.Errorf("damage %d, want %d", d, before)
	}
}

// S-RU FAQ #1, Q-09: Two of Clubs used again still only doubles; the
// wording matters ("loot double that number"), so uses don't stack.
func TestRulingTwoOfClubsTwice(t *testing.T) {
	for uses := 1; uses <= 3; uses++ {
		tb := itemTable(t, items("two_of_clubs", "bum_friend"), "a_dime")
		for i := range uses {
			if i > 0 {
				tb.G.Recharge(tb.Find(0, "two_of_clubs"))
			}
			tb.Activate(0, "two_of_clubs", 0, me)
		}
		tb.Activate(0, "bum_friend", 0, "a_dime") // loot 1, doubled once; one goes back
		if h := len(tb.G.Players[0].Hand); h != 2 {
			t.Errorf("%d uses: hand = %d, want 2", uses, h)
		}
	}
}

// driveUntil passes priority and answers choose prompts with labels, in
// order, one move at a time, until done holds. It fails the test if
// done never holds.
func driveUntil(tb *enginetest.Table, done func() bool, labels ...string) {
	tb.T.Helper()
	for range 50 {
		if done() {
			return
		}
		switch w := tb.G.Prompt(); w.Kind {
		case engine.PromptChoose:
			if len(labels) == 0 {
				tb.T.Fatalf("a question with no label left: %v", tb.Options())
			}
			tb.Choose(labels[0])
			labels = labels[1:]
		case engine.PromptPriority:
			tb.Pass(int(w.Player))
		case engine.PromptThrow:
			tb.ThrowPending()
		default:
			tb.T.Fatalf("the game waits for %v", w.Kind)
		}
	}
	tb.T.Fatal("the state never came")
}

// onStack reports whether a stack item matches.
func onStack(g *engine.Game, ok func(engine.StackItem) bool) bool {
	return slices.ContainsFunc(g.Stack, ok)
}

// S-DCR #39 (Yuggy): an event's abilities go on the stack and priority
// passes before they resolve, so Golden Razor Blade may be used before
// Greed! takes effect (R-CARD-15, R-PRIO-02). A response mid-stack to
// an event's trigger has no situation field, so this stays Go.
func TestRulingEventTriggerTakesResponses(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac"},
			{Character: "cain", Items: []engine.CardRef{"golden_razor_blade"}, Cents: 9},
		},
		Monsters: []engine.CardRef{"fly"},
	}, Set)
	tb.G.PutOnDeck(engine.MonsterDeck, "greed_event")
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	greed := func(it engine.StackItem) bool { return it.Card == "greed_event" }
	driveUntil(tb, func() bool { return onStack(tb.G, greed) }, "ask.deck.monster", "ask.slot_card 1 fly")
	// R-PRIO-02: the active player first; Isaac passes, so Cain may act.
	if w := tb.G.Prompt(); w.Kind != engine.PromptPriority || w.Player != 0 {
		t.Fatalf("prompt %+v, want Isaac's priority over Greed!", w)
	}
	tb.Pass(0)
	if w := tb.G.Prompt(); w.Kind != engine.PromptPriority || w.Player != 1 {
		t.Fatalf("prompt %+v, want Cain's priority over Greed!", w)
	}
	// Cain pays 5¢ to hit Isaac; then Greed! takes his other 4¢, as he
	// is still the richest (card greed_event, card golden_razor_blade).
	ev := tb.Activate(1, "golden_razor_blade", 0, me, foe)
	if r, g := enginetest.ResolvedAt(ev, "golden_razor_blade"), enginetest.ResolvedAt(ev, "greed_event"); r < 0 || g < 0 || r > g {
		t.Errorf("Golden Razor Blade resolved at %d, Greed! at %d; want the blade first", r, g)
	}
	if d, c := tb.G.Players[0].Damage, tb.G.Players[1].Cents; d != 1 || c != 0 {
		t.Errorf("Isaac's damage %d, Cain's cents %d; want 1 and 0", d, c)
	}
}

// S-DCR #45 (Yuggy): the death penalty does not use the stack, so
// cancelling everything after the death does not stop it (R-DEATH-14).
// Greed's Gullet's trigger waits above the penalty (R-DEATH-13); O. The
// Fool cancels the trigger, but Isaac still pays. A response mid-stack
// after a death has no situation field, so this stays Go.
func TestRulingPenaltyIsNotCancelled(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Items: []engine.CardRef{"greeds_gullet"}, Hand: []engine.CardRef{"xiii_death"}, Cents: 3},
			{Character: "cain", Hand: []engine.CardRef{"o_the_fool"}, ExtraLootPlays: 1},
		},
		Monsters: []engine.CardRef{"fly", "leech"},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "xiii_death")}}); err != nil {
		t.Fatal(err)
	}
	gullet := func(it engine.StackItem) bool { return it.Card == "greeds_gullet" }
	driveUntil(tb, func() bool { return onStack(tb.G, gullet) }, me)
	if !onStack(tb.G, func(it engine.StackItem) bool { return it.Kind == engine.StackPenalty }) {
		t.Fatal("no death penalty waits under Greed's Gullet")
	}
	for tb.G.Prompt().Player != 1 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	tb.Play(1, "o_the_fool", "greeds_gullet")
	// The Gullet's 8¢ is cancelled; the penalty still costs 1¢ and the
	// Gullet, Isaac's only non-eternal item (R-DEATH-14).
	if c := tb.G.Players[0].Cents; c != 2 {
		t.Errorf("Isaac's cents %d, want 2", c)
	}
	if hasItem(tb.G, 0, "greeds_gullet") {
		t.Error("Isaac still has Greed's Gullet; the penalty destroys it")
	}
}

// S-DCR #73 (Yuggy), Q-13 (a): damage at 0 HP still triggers, so a
// loop is legal. Isaac (1 HP left) uses Forever Alone with Cursed Psy
// Horf out: its 1 damage takes him to 0 HP and recharges Forever Alone
// while his death waits, so he may use it again. A response mid-stack
// after a death has no situation field, so this stays Go.
func TestRulingDamageLoopAtZeroHP(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Items: []engine.CardRef{"forever_alone"}, Damage: 1},
			{Character: "cain", Cents: 5},
		},
		Monsters: []engine.CardRef{"cursed_psy_horf"},
	}, Set)
	fa := tb.Find(0, "forever_alone")
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentActivate, Objects: []engine.ObjectID{fa}}); err != nil {
		t.Fatal(err)
	}
	death := func(it engine.StackItem) bool { return it.Kind == engine.StackDeath }
	recharged := func() bool { return onStack(tb.G, death) && tb.G.Object(fa).Charged }
	driveUntil(tb, recharged, "Steal 1¢ from another player.", foe)
	if hp := tb.G.PlayerHP(0); hp != 0 {
		t.Fatalf("Isaac's HP %d, want 0", hp)
	}
	for tb.G.Prompt().Player != 0 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	// Forever Alone again, with his death still on the stack (Q-13 (a)).
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentActivate, Objects: []engine.ObjectID{fa}}); err != nil {
		t.Fatalf("a second use at 0 HP is refused: %v", err)
	}
}

// S-DCR #84 (Yuggy): healing doesn't stop a death on the stack; only a
// cancel or a prevention does (R-MECH-40). Isaac (1 HP left) plays
// Bomb! on himself; with his death on the stack he plays VI. The Lovers
// for +2 HP, and still dies. A response mid-stack after a death has no
// situation field, so this stays Go.
func TestRulingHealingDoesNotStopADeath(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Hand: []engine.CardRef{"bomb", "vi_the_lovers"}, Damage: 1, ExtraLootPlays: 1},
			{Character: "cain"},
		},
		Monsters: []engine.CardRef{"fly", "leech"},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "bomb")}}); err != nil {
		t.Fatal(err)
	}
	death := func(it engine.StackItem) bool { return it.Kind == engine.StackDeath }
	driveUntil(tb, func() bool { return onStack(tb.G, death) }, me)
	for tb.G.Prompt().Player != 0 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	ev := tb.Play(0, "vi_the_lovers", me)
	if !enginetest.Has(ev, engine.EvDied, 0) {
		t.Error("Isaac did not die; +2 HP after the death can't save him (R-MECH-40)")
	}
}

// S-DCR #89 (Yuggy, Sevenut): after a miss, players may still kill the
// monster before its combat damage resolves; the attack ends and the
// damage is removed (R-ATK-13, R-ATK-15). Isaac misses the Leech with a
// 1, then plays Bomb! on it in response to its damage. A response to
// combat damage has no situation field, so this stays Go.
func TestRulingKillTheMonsterAfterAMiss(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Hand: []engine.CardRef{"bomb"}},
			{Character: "cain"},
		},
		Monsters: []engine.CardRef{"leech", "fly"},
		Rolls:    []int{1},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	hit := func(it engine.StackItem) bool {
		return it.Kind == engine.StackDamage && it.Target.IsPlayer && it.Target.Player == 0
	}
	driveUntil(tb, func() bool { return onStack(tb.G, hit) }, "leech")
	for tb.G.Prompt().Player != 0 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	ev := tb.Play(0, "bomb", "leech")
	if !enginetest.Has(ev, engine.EvDied, engine.NoPlayer) {
		t.Error("the Leech did not die")
	}
	if d := tb.G.Players[0].Damage; d != 0 {
		t.Errorf("Isaac's damage %d, want 0: the miss's damage leaves with the attack", d)
	}
}

// S-DCR #99 (Yuggy): the attack ends at a death, or when either side
// has 0 HP as the next attack roll would be made, so not while the
// stack still holds something (R-ATK-14). Isaac (1 HP left) misses the
// Fly and takes its 1 damage; with his death on the stack he plays
// Bomb! on the Fly. The Fly dies first and Isaac, the active player,
// gains its 1¢ (R-CARD-13); then his own death resolves.
func TestRulingAttackGoesOnAtZeroHPWithAStack(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Hand: []engine.CardRef{"bomb"}, Damage: 1},
			{Character: "cain"},
		},
		Monsters: []engine.CardRef{"fly", "leech"},
		Decks:    map[string][]engine.CardRef{"monster": {"clotty"}},
		Rolls:    []int{1},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	death := func(it engine.StackItem) bool {
		return it.Kind == engine.StackDeath && it.Target.IsPlayer && it.Target.Player == 0
	}
	driveUntil(tb, func() bool { return onStack(tb.G, death) }, "fly")
	for tb.G.Prompt().Player != 0 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	ev := tb.Play(0, "bomb", "fly")
	fly := slices.IndexFunc(ev, func(e engine.Event) bool { return e.Kind == engine.EvDied && e.Card == "fly" })
	isaac := slices.IndexFunc(ev, func(e engine.Event) bool { return e.Kind == engine.EvDied && e.Player == 0 })
	switch {
	case fly < 0:
		t.Fatal("the Fly did not die")
	case isaac < 0:
		t.Fatal("Isaac did not die")
	case fly > isaac:
		t.Error("Isaac died before the Fly: the Bomb! was on top of his death")
	}
	if !enginetest.Has(ev[fly:], engine.EvGainedCents, 0) {
		t.Error("Isaac gained no ¢ for the Fly")
	}
}

// S-DCR #139 (Yuggy): the monster death steps don't use the stack, so
// nobody can deny the rewards and soul of a monster already dead
// (R-DEATH-10). Isaac kills Chub (1 HP left); The Midas Touch triggers
// on its death, and the rewards step waits under that trigger. Cain
// plays O. The Fool: the trigger is cancelled and Isaac's turn ends,
// but he still gains Chub's 7¢ and its soul (card chub).
func TestRulingTheFoolCannotStopTheRewards(t *testing.T) {
	tb := enginetest.NewSetup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{
			{Character: "isaac", Items: []engine.CardRef{"the_midas_touch"}},
			{Character: "cain", Hand: []engine.CardRef{"o_the_fool"}, ExtraLootPlays: 1},
		},
		Monsters:      []engine.CardRef{"chub", "fly"},
		MonsterDamage: map[engine.CardRef]int{"chub": 3},
		Decks:         map[string][]engine.CardRef{"monster": {"clotty"}},
		Rolls:         []int{6},
	}, Set)
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentAttack}); err != nil {
		t.Fatal(err)
	}
	midas := func(it engine.StackItem) bool { return it.Card == "the_midas_touch" }
	driveUntil(tb, func() bool { return onStack(tb.G, midas) }, "chub")
	if !onStack(tb.G, func(it engine.StackItem) bool { return it.Kind == engine.StackDeathStep }) {
		t.Fatal("no rewards step waits under The Midas Touch")
	}
	for tb.G.Prompt().Player != 1 {
		tb.Pass(int(tb.G.Prompt().Player))
	}
	ev := tb.Play(1, "o_the_fool")
	if !enginetest.Has(ev, engine.EvTurnEndedEarly, 0) {
		t.Error("O. The Fool did not end Isaac's turn")
	}
	// The Midas Touch's 3¢ is cancelled; Chub's 7¢ reward is not.
	if c := tb.G.Players[0].Cents; c != 7 {
		t.Errorf("Isaac's cents %d, want 7", c)
	}
	if !slices.ContainsFunc(tb.G.Players[0].InPlay, func(id engine.ObjectID) bool {
		o := tb.G.Object(id)
		return o.Card == "chub" && o.Role == engine.RoleSoul
	}) {
		t.Error("Isaac did not gain Chub's soul")
	}
}
