package g2

import (
	"slices"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// Magic Marker is a Requiem card; this set's tests do not load it. They
// change a number as it does, with MarkNumber, and check that the card
// reads the changed number (R-ABIL-39, ADR 046).

// mark changes number n of the object with this card by delta, as Magic
// Marker does; it fails if the change is not one Magic Marker may make.
func mark(t *testing.T, g *engine.Game, id engine.ObjectID, n engine.Number, delta int) {
	t.Helper()
	g.MarkNumber(id, n, delta)
	if len(g.Markers) == 0 {
		t.Fatalf("%+v of object %d: no marker", n, id)
	}
}

// monster is the object of the monster with this card in a slot.
func monster(t *testing.T, g *engine.Game, card engine.CardRef) engine.ObjectID {
	t.Helper()
	for _, id := range g.MonstersInPlay() {
		if g.Object(id).Card == card {
			return id
		}
	}
	t.Fatalf("no %s in a monster slot", card)
	return 0
}

// attackRolls counts the attack rolls that resolved in events.
func attackRolls(events []engine.Event) int {
	n := 0
	for _, e := range events {
		if e.Kind == engine.EvRollResolved && e.Text == "attack" {
			n++
		}
	}
	return n
}

var (
	roll = func(n int) engine.Number { return engine.Number{Kind: engine.NumRoll, Value: n} }
	text = func(n int) engine.Number { return engine.Number{Kind: engine.NumText, Value: n} }
	dmg  = func(n int) engine.Number { return engine.Number{Kind: engine.NumDamage, Value: n} }
	stat = func(s engine.Stat, n int) engine.Number {
		return engine.Number{Kind: engine.NumStat, Value: n, Stat: s}
	}
)

// TestMarkerNumbersOfCards: the numbers Magic Marker is offered are the
// printed ones. More Options prints "top 2"; "an additional time" prints
// none. Wooden Nickel's "¢ equal to the result" prints none. Skeleton
// Key prints 99. (Card text, ADR 046 item 11.)
func TestMarkerNumbersOfCards(t *testing.T) {
	cases := map[engine.CardRef][]engine.Number{
		"more_options":  {text(2)},
		"wooden_nickel": nil,
		"skeleton_key":  {text(99)},
		"the_lost":      {text(1)},
		"9_volt":        {text(2)},
		"lemon_mishap":  {roll(1), roll(2), dmg(1)},
		"moms_knife":    {roll(6), dmg(1), stat(engine.StatPlayerATK, 1)},
		"pills_g2": {
			roll(1), roll(2), roll(3), roll(4), roll(5), roll(6),
			stat(engine.StatAttackedDC, 1), stat(engine.StatAttackedDC, 2),
		},
	}
	for _, d := range Set.Cards {
		want, ok := cases[d.Ref]
		if !ok {
			continue
		}
		delete(cases, d.Ref)
		if got := engine.CardNumbers(d); !sameNumbers(got, want) {
			t.Errorf("%s: numbers %+v, want %+v", d.Ref, got, want)
		}
	}
	for card := range cases {
		t.Errorf("no card %s in the set", card)
	}
}

// sameNumbers reports whether a and b hold the same numbers, in any order.
func sameNumbers(a, b []engine.Number) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[engine.Number]int{}
	for _, n := range a {
		seen[n]++
	}
	for _, n := range b {
		seen[n]--
	}
	for _, v := range seen {
		if v != 0 {
			return false
		}
	}
	return true
}

// TestMarkedImpRoll: Imp gains "+1 DC" on "an attack roll of 3"; its 3
// marked to 4. Isaac (3 HP with Breakfast) rolls 4: Imp (DC 5) goes to
// DC 6, so his 5 misses too, and he takes 2 damage (card text).
func TestMarkedImpRoll(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac", "breakfast"), seat("cain")},
		Monsters: []engine.CardRef{"imp", "fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}, "loot": {"a_penny", "a_dime", "two_cents", "three_cents"}},
	})
	mark(t, tb.G, monster(t, tb.G, "imp"), roll(3), 1)
	tb.Attack("imp", 4, 5, 6, 6, 6, 4)
	if d := tb.G.Players[0].Damage; d != 2 {
		t.Errorf("Isaac has %d damage, want 2: the 4 raised Imp's DC, so the 5 missed", d)
	}
}

// TestMarkedFistulaDC: Fistula (DC 2) "gains +1 DC" each time it takes
// damage; its 1 marked to 2. Bomb! deals it 1 damage: DC 4 (card text).
func TestMarkedFistulaDC(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{{Character: "isaac", Hand: []engine.CardRef{"bomb"}}, seat("cain")},
		Monsters: []engine.CardRef{"fistula", "fly"},
	})
	f := monster(t, tb.G, "fistula")
	mark(t, tb.G, f, stat(engine.StatMonsterDC, 1), 1)
	tb.Do(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "bomb")}}, "fistula")
	if dc := tb.G.Evasion(f); dc != 4 {
		t.Errorf("Fistula has DC %d, want 4 (2, +2)", dc)
	}
}

// TestMarkedGurglingsHP: Gurglings (HP 4, DC 5) has "-1 DC" "while this
// is at 2 HP or less"; its 2 marked to 3. At 3 HP it has DC 4 (card text).
func TestMarkedGurglingsHP(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:       []engine.SituationPlayer{seat("isaac"), seat("cain")},
		Monsters:      []engine.CardRef{"gurglings", "fly"},
		MonsterDamage: map[engine.CardRef]int{"gurglings": 1},
	})
	gu := monster(t, tb.G, "gurglings")
	if dc := tb.G.Evasion(gu); dc != 5 {
		t.Fatalf("Gurglings at 3 HP has DC %d before the marker, want 5", dc)
	}
	mark(t, tb.G, gu, text(2), 1)
	if dc := tb.G.Evasion(gu); dc != 4 {
		t.Errorf("Gurglings at 3 HP has DC %d, want 4: \"3 HP or less\"", dc)
	}
}

// TestMarkedInfamyRoll: Infamy, "no combat damage on attack rolls of
// 1", its 1 marked to 2. Isaac rolls 2, then 6, on the Leech (DC 4, 2
// ATK): no damage (card text).
func TestMarkedInfamyRoll(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac", "infamy"), seat("cain")},
		Monsters: []engine.CardRef{"leech", "fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
	})
	mark(t, tb.G, tb.Find(0, "infamy"), roll(1), 1)
	tb.Attack("leech", 2, 6)
	if d := tb.G.Players[0].Damage; d != 0 {
		t.Errorf("Isaac has %d damage, want 0: the 2 is Infamy's roll now", d)
	}
}

// TestMarkedPinkEyeDamage: Pink Eye deals "1 damage" back on an attack
// roll of 1; its 1 damage marked to 2. Isaac rolls 1 on Gaper (2 HP):
// he takes 1, and Gaper dies, with no other attack roll (card text).
func TestMarkedPinkEyeDamage(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac", "pink_eye"), seat("cain")},
		Monsters: []engine.CardRef{"gaper", "fly"},
		Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
	})
	gp := monster(t, tb.G, "gaper")
	mark(t, tb.G, tb.Find(0, "pink_eye"), dmg(1), 1)
	ev := tb.Attack("gaper", 1)
	if alive := slices.Contains(tb.G.MonstersInPlay(), gp); alive || attackRolls(ev) != 1 {
		t.Errorf("Gaper alive %v after %d attack rolls, want dead after 1: 2 damage back", alive, attackRolls(ev))
	}
	if d := tb.G.Players[0].Damage; d != 1 {
		t.Errorf("Isaac has %d damage, want 1", d)
	}
}

// TestMarkedMomsKnife: Mom's Knife deals "1 damage to each other
// monster" on "an attack roll of 6". Isaac (2 ATK) rolls on the Fatty
// (4 HP, DC 2), then 2; Monstro takes the damage (card text).
func TestMarkedMomsKnife(t *testing.T) {
	cases := []struct {
		name  string
		n     engine.Number
		delta int
		rolls []int
		want  int
	}{
		{"damage 1 marked to 2", dmg(1), 1, []int{6, 2}, 2},
		{"roll 6 marked to 5", roll(6), -1, []int{5, 2}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tb := setup(t, engine.SituationSetup{
				Players:  []engine.SituationPlayer{seat("isaac", "moms_knife"), seat("cain")},
				Monsters: []engine.CardRef{"monstro", "fatty"},
				Decks:    map[string][]engine.CardRef{"monster": {"dip"}},
			})
			ms := monster(t, tb.G, "monstro")
			mark(t, tb.G, tb.Find(0, "moms_knife"), tc.n, tc.delta)
			tb.Attack("fatty", tc.rolls...)
			if d := tb.G.Object(ms).Damage(); d != tc.want {
				t.Errorf("Monstro has %d damage, want %d", d, tc.want)
			}
		})
	}
}

// TestMarked9Volt: 9 Volt, "recharge up to 2 items", its 2 marked to 3.
// Isaac ends his turn with three spent items and recharges all three
// (card text).
func TestMarked9Volt(t *testing.T) {
	items := []engine.CardRef{"the_bible", "ouija_board", "lemon_mishap"}
	tb := setup(t, engine.SituationSetup{Players: []engine.SituationPlayer{
		{Character: "isaac", Items: append([]engine.CardRef{"9_volt"}, items...), Deactivated: items},
		seat("cain"),
	}})
	mark(t, tb.G, tb.Find(0, "9_volt"), text(2), 1)
	tb.EndTurn("the_bible", "ouija_board", "lemon_mishap")
	for _, it := range items {
		if !tb.G.Object(tb.Find(0, it)).Charged {
			t.Errorf("%s is spent, want recharged: up to 3 items", it)
		}
	}
}

// TestMarkedTheLost: the Lost, "recharge up to 1 character", its 1
// marked to 2. She ends her turn and recharges herself and Isaac (card
// text).
func TestMarkedTheLost(t *testing.T) {
	tb := setup(t, engine.SituationSetup{Players: []engine.SituationPlayer{
		{Character: "the_lost", Deactivated: []engine.CardRef{"character"}},
		seat("cain"),
		{Character: "isaac", Deactivated: []engine.CardRef{"character"}},
	}})
	mark(t, tb.G, tb.G.Players[0].Character, text(1), 1)
	tb.EndTurn("the_lost", "isaac")
	for _, p := range []int{0, 2} {
		if !tb.G.Object(tb.G.Players[p].Character).Charged {
			t.Errorf("player %d's character is spent, want recharged: up to 2 characters", p+1)
		}
	}
}

// TestMarkedOuijaBoard: Ouija Board reveals "the top 4 cards"; its 4
// marked to 3. Isaac puts none in a slot: the 3 go to the bottom, and
// the 4th card, the Fly, is the top now (card text).
func TestMarkedOuijaBoard(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players:  []engine.SituationPlayer{seat("isaac", "ouija_board"), seat("cain")},
		Monsters: []engine.CardRef{"monstro", "fatty"},
		Decks:    map[string][]engine.CardRef{"monster": {"trite", "leech", "shop_upgrade", "fly"}},
	})
	mark(t, tb.G, tb.Find(0, "ouija_board"), text(4), -1)
	tb.Activate(0, "ouija_board", 0, "ask.none")
	if top := tb.G.DeckTop(engine.MonsterDeck, 1); len(top) != 1 || tb.G.Object(top[0]).Card != "fly" {
		t.Errorf("the monster deck top is %v, want the Fly", top)
	}
}

// TestMarkedPills: Pills! "5-6: Monsters you attack have +2 DC"; its 2
// marked to 3 while the loot is played. Isaac rolls 5: +3 DC till end
// of turn (card text).
func TestMarkedPills(t *testing.T) {
	tb := setup(t, engine.SituationSetup{
		Players: []engine.SituationPlayer{{Character: "isaac", Hand: []engine.CardRef{"pills_g2"}}, seat("cain")},
		Rolls:   []int{5},
	})
	if _, err := tb.G.Apply(engine.Intent{Player: 0, Kind: engine.IntentPlayLoot, Objects: []engine.ObjectID{tb.Find(0, "pills_g2")}}); err != nil {
		t.Fatal(err)
	}
	played := engine.ObjectID(0)
	for _, it := range tb.G.Stack {
		if it.Kind == engine.StackLoot {
			played = it.Source // the loot being played, as Magic Marker finds it
		}
	}
	mark(t, tb.G, played, stat(engine.StatAttackedDC, 2), 1)
	tb.Settle()
	sum := 0
	for _, pt := range tb.G.Parts(engine.StatAttackedDC, 0, 0) {
		sum += pt.Amount
	}
	if sum != 3 {
		t.Errorf("monsters Isaac attacks have %+d DC, want +3", sum)
	}
}
