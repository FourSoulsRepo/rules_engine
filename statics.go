package rulesengine

// Stat is a number static abilities can change.
type Stat int

// The stats.
const (
	StatPlayerATK          Stat = iota // a player's attack
	StatPlayerHP                       // a player's max HP
	StatMonsterDC                      // a monster's evasion
	StatMonsterATK                     // a monster's attack
	StatMonsterHP                      // a monster's max HP
	StatShopPrice                      // the price of a shop item for a player
	StatRoll                           // added to a player's dice rolls as they resolve (R-DICE-06)
	StatAttackRoll                     // added to a player's attack rolls
	StatLootPlays                      // more loot plays on your turn
	StatAttacks                        // more attacks on your turn
	StatPurchases                      // more purchases on your turn
	StatLootStep                       // more cards in your loot step
	StatLockOthers                     // others can't play loot or activate items on your turn
	StatLootDouble                     // a player loots double (Two of Clubs)
	StatDeathWard                      // the player's next death this turn is prevented (Holy Mantle)
	StatAttackedDC                     // the evasion of monsters the player attacks
	StatRechargeLimit                  // the player recharges at most 1 item in their recharge step (Curse of Fatigue)
	StatHandCap                        // the player's max hand size is at most Amount (Curse of Tiny Hands)
	StatNextAttackRoll                 // a boost: added to the next attack roll this turn (R-ATK-19)
	StatLockTurn                       // a boost: other players can't play loot or activate items this turn (Get Out of Jail Card)
	StatNoCharRecharge                 // the player's character doesn't recharge in the recharge step (Mama Haunt)
	StatRevealHand                     // the player's hand is revealed to everyone (Guppy's Eye; Applies picks whose)
	StatChooseAttack                   // the player may choose which monster another player attacks (Mom's Eye Shadow)
	StatUsed                           // a boost marking an object's "once each turn" ability as used
	StatDoubleRewards                  // rewards are doubled (A Lucky Penny!, Blessing of the Sack)
	StatEternal                        // a boost: the object is eternal till end of turn (Algiz)
	StatNoForcedLoss                   // abilities and the death penalty can't make the player discard or lose ¢ (Rib of Greed)
	StatRollToOne                      // a boost: a player's roll of 2 or 3 becomes a 1 as it resolves (Eternal D6, R-DICE-12)
	StatPaidDiscount                   // $ abilities of the player's items cost this much less (Trick Penny)
	StatNoSouls                        // the player can't gain souls (Curse of the Soulless, All Hallows' Eve)
	StatTwoDiceLeftChooses             // players roll 2 dice for each roll; the player to their left picks the result (Cursed Lil Haunt)
	StatPenaltyItemTo                  // a boost: the player's death-penalty item goes to player Amount-1 this turn instead (Lust for Blood)
	StatPlayerAttackDC                 // the active player may attack this player, who has this DC (R-ATK-20); the newest effect wins (R-MECH-06)
	StatOneAbility                     // the player can't activate more than one ability each turn (Shadow of Famine)
	StatOneLoot                        // the player can't play more than one loot card each turn (Shadow of Famine)
	StatAttackTax                      // to attack, the player pays this much ¢ to each other player (Tax for the Mighty)
	StatDamageTaken                    // each instance of damage the player would take is increased by this much (Daddy Haunt, Ghostly Trickery)
)

var statNames = [...]string{"ATK", "HP", "DC", "ATK", "HP", "price", "roll", "attack roll", "loot plays", "attacks", "purchases", "loot step", "lock", "double loot", "death ward", "DC of attacked monsters", "recharge limit", "max hand size", "next attack roll", "lock this turn", "no character recharge", "revealed hand", "choose attacks", "used", "double rewards", "eternal", "no forced loss", "2 or 3 becomes 1", "cheaper $ abilities", "no souls", "two dice, left chooses", "penalty item given", "DC when attacked", "one ability", "one loot", "attack tax", "damage taken"}

func (s Stat) String() string { return statNames[s] }

// numStats is the number of stats.
const numStats = Stat(len(statNames))

// statSet is a table of the stats ss, by stat: the 37-stat loop of a
// view reads it without a map lookup (EV-50).
func statSet(ss ...Stat) (out [numStats]bool) {
	for _, s := range ss {
		out[s] = true
	}
	return out
}

// Static is a static ability that changes a stat while its object is in
// play (R-ABIL-12, R-ABIL-28). Applies says whom it affects: for player
// stats the subject is the player, for monsters the monster object.
type Static struct {
	Stat    Stat
	Amount  int
	Applies func(g *Game, self ObjectID, player PlayerID, subject ObjectID) bool
	// Value, if set, is the amount instead of Amount: "You have +1 HP for
	// each counter on this".
	Value func(g *Game, self ObjectID) int
	// When names the condition under which it applies, for a client to
	// show beside the change: "first attack roll" (V-41). Its words are
	// in en.json.
	When Key
}

// Lasting says how long a stat change lasts (V-41).
type Lasting int

// The lastings.
const (
	LastsInPlay   Lasting = iota // a static ability: while its card is in play
	LastsTurn                    // a boost: till end of turn (R-TURN-13)
	LastsNextRoll                // a boost: till the next attack roll uses it (R-ATK-19)
	LastsNextTurn                // till the player's next turn, which they skip (ADR 037 item 3.17)
	LastsNextLoot                // till a player next loots, maybe after this turn (Compost)
)

// Part is one source of a stat change: a static ability in play or a
// boost of this turn (V-41). Source is 0 when the boost names none.
type Part struct {
	Stat   Stat
	Source ObjectID
	Amount int
	Lasts  Lasting
	When   Key
}

// Parts lists the sources that change stat for the subject now, in the
// order bonus adds them; their amounts sum to bonus.
func (g *Game) Parts(stat Stat, p PlayerID, subject ObjectID) []Part {
	var out []Part
	g.eachPart(stat, p, subject, func(pt Part) { out = append(out, pt) })
	return out
}

// amount is the static's amount for its object. A fixed amount reads
// through the markers on it and keeps its sign (ADR 046 item 4). A flag
// stat's amount is no number, so nothing marks it, unless its card
// lists it as a NumStat number of that stat: Curse of Fatigue's "1
// item" is its StatRechargeLimit amount.
func (s Static) amount(g *Game, self ObjectID) int {
	if s.Value != nil {
		return s.Value(g, self)
	}
	if s.Amount != 0 && len(g.Markers) > 0 {
		return g.NumberNow(self, Number{Kind: NumStat, Value: s.Amount, Stat: s.Stat})
	}
	return s.Amount
}

// number is the static's printed amount as a number, without its sign:
// none for a Value func or a flag stat (ADR 046 item 4).
func (s Static) number() (Number, bool) {
	if s.Value != nil || s.Amount == 0 || !printedStat(s.Stat) {
		return Number{}, false
	}
	return Number{Kind: NumStat, Value: abs(s.Amount), Stat: s.Stat}, true
}

// printedStat reports whether a static's amount of stat s is a printed
// number ("+1 ATK", "max hand size is 2"). A flag stat is on or off; its
// amount is no number of the text (StatLockOthers, StatEternal, …).
func printedStat(s Stat) bool { return !flagStats[s] && !notNumberStats[s] }

// notNumberStats are the stats besides flagStats whose amount is no
// number: engine bookkeeping and game-wide switches.
var notNumberStats = statSet(StatUsed, StatEternal, StatDoubleRewards, StatRollToOne, StatTwoDiceLeftChooses)

// abs is n without its sign.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// YouHave changes a stat of the object's controller: YouHave(StatPlayerATK, 1).
func YouHave(s Stat, n int) Static {
	return Static{Stat: s, Amount: n, Applies: func(g *Game, self ObjectID, p PlayerID, _ ObjectID) bool {
		return g.Object(self).Controller == p
	}}
}

// MonstersHave changes a stat of every monster: MonstersHave(StatMonsterDC, 1).
func MonstersHave(s Stat, n int) Static {
	return Static{Stat: s, Amount: n, Applies: func(*Game, ObjectID, PlayerID, ObjectID) bool { return true }}
}

// MonstersHavePerCounters changes a stat of every monster by 1 for every
// per counters named name on the active player, rounded down: "For
// every 2 fear counters on the active player, monsters have +1 DC"
// (Mischievous The Haunt, R-TRICK-09, Q-52). It is read whenever the
// stat is, so an attack roll uses the count as it resolves; Evasion
// keeps the result between 1 and 6 (R-ATK-18).
func MonstersHavePerCounters(s Stat, name string, per int) Static {
	return Static{
		Stat:    s,
		Applies: func(*Game, ObjectID, PlayerID, ObjectID) bool { return true },
		Value: func(g *Game, _ ObjectID) int {
			if g.Turn.Active < 0 || int(g.Turn.Active) >= len(g.Players) {
				return 0
			}
			return g.PlayerCounters(g.Turn.Active, name) / per
		},
	}
}

// bonus sums the statics in play that change stat for the subject.
func (g *Game) bonus(stat Stat, p PlayerID, subject ObjectID) int {
	total := 0
	g.eachPart(stat, p, subject, func(pt Part) { total += pt.Amount })
	return total
}

// eachPart calls f for every boost and static in play that changes stat
// for the subject: bonus and Parts share it, so they never drift.
func (g *Game) eachPart(stat Stat, p PlayerID, subject ObjectID, f func(Part)) {
	g.eachBoostPart(stat, p, subject, f)
	g.eachInPlay(func(id ObjectID) {
		g.eachFace(id, func(face CardRef) {
			d, ok := g.cards.find(face)
			if !ok {
				return
			}
			for i := range d.Statics {
				if d.Statics[i].Stat == stat { // checked here too: no call per other static
					g.staticPart(id, &d.Statics[i], stat, p, subject, f)
				}
			}
		})
	})
}

// eachBoostPart calls f for every boost that changes stat for the
// subject: eachPart's first half.
func (g *Game) eachBoostPart(stat Stat, p PlayerID, subject ObjectID, f func(Part)) {
	for _, b := range g.Boosts {
		if b.Stat == stat && ((b.Object != 0 && b.Object == subject) || (b.Object == 0 && subject == 0 && b.Player == p)) {
			f(Part{Stat: stat, Source: b.Source, Amount: b.Amount, Lasts: b.lasts()})
		}
	}
}

// staticPart calls f with the part of static s of object id, if it
// changes stat for the subject.
func (g *Game) staticPart(id ObjectID, s *Static, stat Stat, p PlayerID, subject ObjectID, f func(Part)) {
	if s.Stat == stat && s.Applies(g, id, p, subject) {
		f(Part{Stat: stat, Source: id, Amount: s.amount(g, id), When: s.When})
	}
}

// staticsInPlay appends to buf every static of the cards in play, in
// the order eachPart visits them. A view lists them once and reads
// each stat from the list (EV-40), as checkMaxHP does with hpStatics.
func (g *Game) staticsInPlay(buf []hpStatic) []hpStatic {
	g.eachInPlay(func(id ObjectID) {
		g.eachFace(id, func(face CardRef) {
			d, ok := g.cards.find(face)
			if !ok {
				return
			}
			for i := range d.Statics {
				buf = append(buf, hpStatic{src: id, s: &d.Statics[i]})
			}
		})
	})
	return buf
}

// partsOf is Parts from hs, the statics staticsInPlay listed for this
// state: the same parts in the same order, without a scan of play.
func (g *Game) partsOf(hs []hpStatic, stat Stat, p PlayerID, subject ObjectID) []Part {
	var out []Part
	add := func(pt Part) { out = append(out, pt) }
	g.eachBoostPart(stat, p, subject, add)
	for _, h := range hs {
		if h.s.Stat == stat {
			g.staticPart(h.src, h.s, stat, p, subject, add)
		}
	}
	return out
}

// lasts is how long the boost lasts.
func (b Boost) lasts() Lasting {
	if b.Stat == StatNextAttackRoll {
		return LastsNextRoll
	}
	return LastsTurn
}
