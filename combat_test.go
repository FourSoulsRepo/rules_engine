package rulesengine

import (
	"slices"
	"testing"
)

// putMonster replaces the top of monster slot i with a new monster.
func putMonster(g *Game, i int, card CardRef) ObjectID {
	id := g.newObject(card, Zone{Kind: ZoneInPlay, Slot: MonsterSlot, Index: i}, NoPlayer)
	g.Object(id).Role = RoleMonster
	g.Monsters[i].Cards = []ObjectID{id}
	return id
}

// passWhile passes priority while the prompt is priority and cond holds.
func passWhile(t *testing.T, g *Game, cond func() bool) {
	t.Helper()
	for range 200 {
		throwPending(t, g)
		if g.Prompt().Kind != PromptPriority || !cond() {
			return
		}
		pass(t, g)
	}
	t.Fatal("passing never ended")
}

func choose(t *testing.T, g *Game, label string) {
	t.Helper()
	throwPending(t, g)
	p := g.Prompt()
	if p.Kind != PromptChoose {
		t.Fatalf("prompt %+v, want a choice containing %q", p, label)
	}
	for i, o := range p.Options {
		if g.Plain(o) == label {
			if _, err := g.Apply(Intent{Player: p.Player, Kind: IntentChoose, Choice: i}); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatalf("option %q not in %v", label, p.Options)
}

// attack declares an attack and lets everyone pass until the target choice.
func attack(t *testing.T, g *Game) {
	t.Helper()
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentAttack}); err != nil {
		t.Fatal(err)
	}
	passWhile(t, g, func() bool { return true })
	if p := g.Prompt(); p.Kind != PromptChoose || p.Purpose != ChooseAttackTarget {
		t.Fatalf("after declaring, prompt %+v; want the target choice (R-ATK-02)", p)
	}
}

func TestKillAMonster(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	putMonster(g, 0, "gaper")
	g.forcedRolls = []int{6, 3} // both hit: DC 3 (R-ATK-12)
	cents := g.Players[a].Cents
	attack(t, g)
	choose(t, g, "gaper")
	passWhile(t, g, func() bool { return g.Attack.On || len(g.Stack) > 0 })

	if g.Attack.On {
		t.Fatal("the attack should be over")
	}
	if got := g.Players[a].Cents - cents; got != 3 {
		t.Errorf("rewards: gained %d¢, want 3 (R-DEATH-06)", got)
	}
	if top, _ := g.Monsters[0].TopOf(); g.Object(top).Card == "gaper" && g.Object(top).Damage() > 0 {
		t.Error("the dead monster is still in its slot")
	}
	if len(g.Monsters[0].Cards) == 0 {
		t.Error("the slot was not refilled (R-SHOP-06)")
	}
	if g.Turn.Attacks != 0 {
		t.Errorf("attacks left %d, want 0 (R-TURN-07)", g.Turn.Attacks)
	}
	if !g.inOpenActionPhase() || g.Prompt().Player != a {
		t.Errorf("after the attack: prompt %+v", g.Prompt())
	}
	if _, err := g.Apply(Intent{Player: a, Kind: IntentAttack}); err == nil {
		t.Error("attacked twice in one turn (R-TURN-07)")
	}
}

func TestAttackRollWaitsForTheThrow(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	putMonster(g, 0, "gaper")
	attack(t, g)
	choose(t, g, "gaper")
	if w := g.Prompt(); w.Kind != PromptThrow || w.Player != a || w.Text.String() != "event.attack_roll" {
		t.Fatalf("prompt %+v; the attacker throws the attack roll (15.59)", w)
	}
	if top := g.Stack[len(g.Stack)-1]; top.Kind != StackRoll || top.Roll != 0 {
		t.Fatalf("top %+v; the attack roll has no value before the throw", top)
	}
}

func TestMissDamagesTheAttacker(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	putMonster(g, 0, "gaper")
	g.forcedRolls = []int{2} // miss: DC 3 (R-ATK-13)
	attack(t, g)
	choose(t, g, "gaper")
	// Pass until the first combat damage has resolved.
	passWhile(t, g, func() bool { return g.Players[a].Damage == 0 })
	if g.Players[a].Damage != 1 {
		t.Fatalf("player damage %d, want 1 from a miss", g.Players[a].Damage)
	}
}

// Pending attack damage says so, like the damage it becomes, so the
// client shows the attack's own hit instead (15.3).
func TestPendingCombatDamageSaysCombat(t *testing.T) {
	g := toAction(t, 2)
	putMonster(g, 0, "gaper")
	g.forcedRolls = []int{6}
	attack(t, g)
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentChoose, Choice: 0}); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		for _, e := range pass(t, g) {
			if e.Kind == EvDamagePending {
				if e.Text != "combat" {
					t.Fatalf("pending attack damage text %q, want combat", e.Text)
				}
				return
			}
		}
	}
	t.Fatal("no pending damage")
}

func TestPlayerDeathPenalty(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	putMonster(g, 0, "gaper")
	item := giveItem(g, a, "trinket")
	hp := g.PlayerHP(a)
	rolls := make([]int, hp)
	for i := range rolls {
		rolls[i] = 1 // every roll misses
	}
	g.forcedRolls = rolls
	cents, hand := g.Players[a].Cents, len(g.Players[a].Hand)
	attack(t, g)
	choose(t, g, "gaper")
	passWhile(t, g, func() bool { return !g.Players[a].Dead })

	// Death penalty choices (R-DEATH-14): an item, then a loot card.
	for g.Prompt().Kind == PromptPriority {
		pass(t, g)
	}
	choose(t, g, "trinket")
	p := g.Prompt()
	if p.Kind != PromptChoose || p.Purpose != ChoosePenaltyLoot {
		t.Fatalf("prompt %+v; want the loot discard of the death penalty", p)
	}
	if _, err := g.Apply(Intent{Player: a, Kind: IntentChoose, Choice: 0}); err != nil {
		t.Fatal(err)
	}
	if contains(g.Players[a].InPlay, item) {
		t.Error("the penalty item was not destroyed")
	}
	if got := len(g.Players[a].Hand); got != hand-1 {
		t.Errorf("hand %d -> %d; one loot card is discarded", hand, got)
	}
	if got := g.Players[a].Cents; got != max(cents-1, 0) {
		t.Errorf("cents %d -> %d; the penalty loses 1¢", cents, got)
	}
	if g.Object(g.Players[a].Character).Charged {
		t.Error("the character must be deactivated by the penalty")
	}
	if g.Attack.On {
		t.Error("the death cancels the attack (R-DEATH-12)")
	}
	passWhile(t, g, func() bool { return g.Turn.Active == a && g.Turn.Step != StepHandSize })
	if g.Turn.Step < StepEndTriggers && g.Turn.Active == a {
		t.Errorf("after the active player's death the turn goes to its end phase (R-DEATH-16), step %d", g.Turn.Step)
	}
}

func TestKillABossGainsASoul(t *testing.T) {
	g := toAction(t, 2)
	a := g.Turn.Active
	putMonster(g, 1, "boss")
	g.forcedRolls = []int{6, 6, 6, 6, 6, 6, 6, 6}
	attack(t, g)
	choose(t, g, "boss")
	passWhile(t, g, func() bool { return g.Attack.On || len(g.Stack) > 0 })
	if g.SoulValue(a) != 1 {
		t.Errorf("soul value %d, want 1 after killing a boss (R-CARD-14)", g.SoulValue(a))
	}
}

func TestAttackTheMonsterDeck(t *testing.T) {
	g := toAction(t, 2)
	putMonster(g, 0, "gaper")
	// Put a known monster on top of the deck.
	g.Decks[MonsterDeck] = append(g.Decks[MonsterDeck], g.newObject("dummy", DeckZone(MonsterDeck), NoPlayer))
	g.forcedRolls = []int{6}
	attack(t, g)
	choose(t, g, "ask.deck.monster")
	if p := g.Prompt(); p.Purpose != ChooseMonsterSlot {
		t.Fatalf("prompt %+v; the attacker picks the slot to cover (R-ATK-08)", p)
	}
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentChoose, Choice: 0}); err != nil {
		t.Fatal(err)
	}
	covered := g.Monsters[0].Cards[0]
	if g.Object(covered).Zone.Kind != ZoneCovered {
		t.Fatal("the slot's monster must be covered, not in play (R-ZONE-10)")
	}
	passWhile(t, g, func() bool { return g.Attack.On || len(g.Stack) > 0 })
	top, _ := g.Monsters[0].TopOf()
	if g.Object(top).Card != "gaper" || g.Object(top).Zone.Kind != ZoneInPlay {
		t.Errorf("after killing the revealed monster the covered one is back in play (R-ZONE-11): %+v", *g.Object(top))
	}
	if top == covered {
		t.Error("an uncovered card enters play as a new object (R-ZONE-01)")
	}
}

// TestUncoverNamesTheCoveredObject: killing a covering monster puts the
// covered card back with a card_revealed whose Prev is the covered
// object, so the client does not fly it in from the deck (19.72).
func TestUncoverNamesTheCoveredObject(t *testing.T) {
	g := toAction(t, 2)
	putMonster(g, 0, "gaper")
	g.Decks[MonsterDeck] = append(g.Decks[MonsterDeck], g.newObject("dummy", DeckZone(MonsterDeck), NoPlayer))
	g.forcedRolls = []int{6}
	attack(t, g)
	choose(t, g, "ask.deck.monster")
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentChoose, Choice: 0}); err != nil {
		t.Fatal(err)
	}
	covered := g.Monsters[0].Cards[0]
	var ev []Event
	for range 200 {
		ev = append(ev, throwPending(t, g)...)
		if g.Prompt().Kind != PromptPriority || (!g.Attack.On && len(g.Stack) == 0) {
			break
		}
		ev = append(ev, pass(t, g)...)
	}
	top, _ := g.Monsters[0].TopOf()
	i := slices.IndexFunc(ev, func(e Event) bool { return e.Kind == EvCardRevealed && e.Object == top })
	if i < 0 {
		t.Fatalf("no card_revealed for the uncovered card: %+v", ev)
	}
	if ev[i].Prev != covered {
		t.Errorf("uncover's card_revealed has Prev %d; want the covered object %d", ev[i].Prev, covered)
	}
	for _, e := range ev {
		if e.Kind == EvCardRevealed && e.Object != top && e.Prev != 0 {
			t.Errorf("a card_revealed that is no uncover has Prev: %+v", e)
		}
	}
}

// killEvents attacks the monster named card with rolls that always hit
// and returns every event until the attack and the stack are done.
func killEvents(t *testing.T, g *Game, card CardRef) []Event {
	t.Helper()
	g.forcedRolls = []int{6, 6, 6, 6, 6, 6, 6, 6}
	attack(t, g)
	choose(t, g, string(card))
	var ev []Event
	for range 200 {
		ev = append(ev, throwPending(t, g)...)
		if g.Prompt().Kind != PromptPriority || (!g.Attack.On && len(g.Stack) == 0) {
			return ev
		}
		ev = append(ev, pass(t, g)...)
	}
	t.Fatal("passing never ended")
	return nil
}

// heldOf is the held object of the death of the slot object id.
func heldOf(t *testing.T, ev []Event, id ObjectID) ObjectID {
	t.Helper()
	i := slices.IndexFunc(ev, func(e Event) bool { return e.Kind == EvDied && e.Prev == id })
	if i < 0 {
		t.Fatalf("no died event for %d: %+v", id, ev)
	}
	return ev[i].Object
}

// TestDeadMonsterDiscardNamesItsHeldObject: a monster with no soul goes
// to discard with a discarded event whose Prev is its held object, so
// the client flies it from where it died (19.73).
func TestDeadMonsterDiscardNamesItsHeldObject(t *testing.T) {
	g := toAction(t, 2)
	id := putMonster(g, 0, "gaper")
	ev := killEvents(t, g, "gaper")
	held := heldOf(t, ev, id)
	i := slices.IndexFunc(ev, func(e Event) bool { return e.Kind == EvDiscarded && e.Prev == held })
	if i < 0 {
		t.Fatalf("no discarded event with Prev %d: %+v", held, ev)
	}
	e := ev[i]
	if e.Player != NoPlayer || e.Card != "gaper" || g.Object(e.Object).Zone != DiscardZone(MonsterDeck) {
		t.Errorf("discarded %+v; want no player, the card, its discard object", e)
	}
}

// TestKilledSoulNamesItsHeldObject: a killed soul monster's gained_soul
// has Prev, its held object (19.73).
func TestKilledSoulNamesItsHeldObject(t *testing.T) {
	g := toAction(t, 2)
	id := putMonster(g, 1, "boss")
	ev := killEvents(t, g, "boss")
	held := heldOf(t, ev, id)
	i := slices.IndexFunc(ev, func(e Event) bool { return e.Kind == EvGainedSoul })
	if i < 0 {
		t.Fatalf("no gained_soul: %+v", ev)
	}
	if ev[i].Prev != held || ev[i].Player != g.Turn.Active {
		t.Errorf("gained_soul %+v; want Prev %d and the active player", ev[i], held)
	}
}

func TestNoAttackWithAStack(t *testing.T) {
	g := toAction(t, 2)
	g.push(StackItem{Kind: StackRoll, Roll: 3, Controller: g.Turn.Active})
	if _, err := g.Apply(Intent{Player: g.Turn.Active, Kind: IntentAttack}); err == nil {
		t.Error("declared an attack with something on the stack (R-ATK-01)")
	}
}

// TestLowerMaxHPRemovesDamage: max HP that goes down removes that much
// damage, never below 0; HP left only drops past the damage (R-MECH-21).
func TestLowerMaxHPRemovesDamage(t *testing.T) {
	g := newTestGame(t, 2)
	// The boss has 4 HP, 6 with its boost; the player 2, 4 with theirs.
	m := putMonster(g, 0, "boss")
	g.Boosts = append(g.Boosts, Boost{Stat: StatMonsterHP, Object: m, Amount: 2})
	g.Object(m).Extra().Damage = 3
	g.Boosts = append(g.Boosts, Boost{Stat: StatPlayerHP, Player: 1, Amount: 2})
	g.Players[1].Damage = 1
	g.checkMaxHP()
	g.Boosts = nil
	g.checkMaxHP()
	if hp, dmg := g.HP(m), g.Object(m).Damage(); hp != 3 || dmg != 1 {
		t.Errorf("monster: HP %d, damage %d; want 3 of 4, damage 1", hp, dmg)
	}
	if hp, dmg := g.PlayerHP(1), g.Players[1].Damage; hp != 2 || dmg != 0 {
		t.Errorf("player: HP %d, damage %d; want 2 of 2, damage 0", hp, dmg)
	}
	if len(g.Stack) != 0 {
		t.Errorf("no death: stack %v", g.Stack)
	}
}

// TestMaxHPToZeroKills: a player whose max HP drops to 0 gets their death
// on the stack (R-MECH-21, R-DEATH-01).
func TestMaxHPToZeroKills(t *testing.T) {
	g := newTestGame(t, 2)
	g.checkMaxHP()
	g.Boosts = append(g.Boosts, Boost{Stat: StatPlayerHP, Player: 1, Amount: -2})
	g.checkMaxHP()
	if n := len(g.Stack); n != 1 || g.Stack[0].Kind != StackDeath || g.Stack[0].Target.Player != 1 {
		t.Fatalf("stack %v, want player 1's death", g.Stack)
	}
	g.checkMaxHP()
	if len(g.Stack) != 1 {
		t.Error("one death only")
	}
}

// TestHPBonusLikeBonus: checkMaxHP's one-pass HP bonus (23.10) sums the
// same boosts as bonus, for players and monsters; a monster that left
// play is forgotten, as a fresh check would.
func TestHPBonusLikeBonus(t *testing.T) {
	g := newTestGame(t, 2)
	m := putMonster(g, 0, "boss")
	g.Boosts = append(g.Boosts,
		Boost{Stat: StatMonsterHP, Object: m, Amount: 2},
		Boost{Stat: StatPlayerHP, Player: 1, Amount: 3},
		Boost{Stat: StatPlayerHP, Player: 0, Amount: -1},
	)
	hs := g.hpStatics(g.inPlay(), nil)
	for p := range PlayerID(2) {
		if got, want := g.hpBonus(hs, StatPlayerHP, p, 0), g.bonus(StatPlayerHP, p, 0); got != want {
			t.Errorf("player %d: %d, want %d", p, got, want)
		}
	}
	if got, want := g.hpBonus(hs, StatMonsterHP, NoPlayer, m), g.monsterBonus(StatMonsterHP, m); got != want {
		t.Errorf("monster: %d, want %d", got, want)
	}
	g.checkMaxHP()
	if g.maxHP[hpKey{id: m}] != 6 || g.maxHP[hpKey{p: 1}] != g.playerMaxHP(1) {
		t.Fatalf("max HP %v", g.maxHP)
	}
	g.Monsters[0].Cards = nil
	g.Object(m).Zone = Zone{Kind: ZoneDiscard}
	g.checkMaxHP()
	if _, ok := g.maxHP[hpKey{id: m}]; ok {
		t.Errorf("max HP %v after the monster left", g.maxHP)
	}
}

// TestMaxHPCheckReportsChange: checkMaxHP reports a change only when it
// made one, so a check right after an unchanged one may be skipped
// (EV-49). A lower max HP removes damage (R-MECH-21): a change.
func TestMaxHPCheckReportsChange(t *testing.T) {
	g := newTestGame(t, 2)
	g.maxHP = nil // as after a load
	if !g.checkMaxHP() {
		t.Error("the first check remembers every max HP: a change")
	}
	if g.checkMaxHP() {
		t.Error("a second check with nothing changed reports a change")
	}
	g.Boosts = append(g.Boosts, Boost{Stat: StatPlayerHP, Player: 1, Amount: 2})
	if !g.checkMaxHP() {
		t.Error("a higher max HP is not reported")
	}
	g.Players[1].Damage = 1
	g.Boosts = nil
	if !g.checkMaxHP() || g.Players[1].Damage != 0 {
		t.Errorf("a lower max HP: damage %d, want 0 and a change (R-MECH-21)", g.Players[1].Damage)
	}
	if g.checkMaxHP() {
		t.Error("a check after the drop reports a change")
	}
}
