package rulesengine

import (
	"fmt"
	"reflect"
	"sync"
)

// CardKind is the printed card type, as far as the rules care.
type CardKind int

// The card kinds (R-CARD).
const (
	CharacterCard CardKind = iota
	TreasureCard
	LootCard
	MonsterCard // has a stat block: a monster in play (R-CARD-09)
	EventCard   // monster-deck card without stats (R-CARD-09)
	BonusSoulCard
	RoomCard
	// ChallengeCard is a challenge's rule card: no deck, never dealt
	// (ADR 028).
	ChallengeCard
)

// Deck returns the deck a card kind belongs to; ok is false for kinds
// without a deck (R-ZONE-04).
func (k CardKind) Deck() (DeckKind, bool) {
	switch k {
	case TreasureCard:
		return TreasureDeck, true
	case LootCard:
		return LootDeck, true
	case MonsterCard, EventCard:
		return MonsterDeck, true
	case RoomCard:
		return RoomDeck, true
	case CharacterCard, BonusSoulCard, ChallengeCard:
		return 0, false
	default:
		return 0, false
	}
}

// CardDef is what the engine knows about one card version.
// Effects are added as blocks (step 4.7); display data lives in card_db.
type CardDef struct {
	Ref    CardRef
	Kind   CardKind
	Copies int // copies in the set

	HP, ATK, DC int // stat block; DC is the evasion (R-CARD-28)
	Soul        int // soul value, 0 if none (R-CARD-18)

	StartingItem CardRef // characters only (R-CARD-26)
	Eternal      bool    // keyword (R-ABIL-18)
	// ThreePlus is the 3+ player only symbol: the card is left out of
	// 1- and 2-player games (R-CARD-32).
	ThreePlus bool
	// Outside marks cards that start outside the game, such as starting
	// items: they are never shuffled into a deck (R-ZONE-13).
	Outside bool
	// DamageMod changes damage about to be marked on a target while this
	// object is in play: "Damage you would take is reduced to 1." It
	// returns the new amount; 0 prevents it. combat marks combat damage.
	DamageMod func(g *Game, self ObjectID, t Target, n int, combat bool) int
	// OwnRechargeOnly: "This can't be recharged except by its own
	// abilities" (Car Battery).
	OwnRechargeOnly bool
	// InsteadOfDestroy replaces this object's destruction: it does what
	// the card says instead and returns true, or false to be destroyed
	// ("If this would be destroyed, if it has no counters on it, put a
	// counter on it instead": Bag Lunch).
	InsteadOfDestroy func(g *Game, self ObjectID) bool
	// EntersDeactivated and EntersWithCounters apply when the item enters
	// play under a player.
	EntersDeactivated  bool
	EntersWithCounters int
	// SoulWhenDestroyed: "If this would be destroyed, it becomes a soul
	// instead."
	SoulWhenDestroyed bool
	// Curse: an event with the Curse keyword; it is given to a player
	// (R-ABIL-20).
	Curse bool
	// Guppy: the Guppy tag other cards look for (R-ABIL-22).
	Guppy bool
	// CombatMod changes combat damage from an attack roll against this
	// monster: hit is true for damage to it, false for its damage to the
	// attacker. "This takes no combat damage on attack rolls of 6."
	// On a player's character or item it changes that player's attacks:
	// "You take no combat damage on attack rolls of 1."
	CombatMod func(g *Game, self ObjectID, roll int, hit bool, n int) int
	// BonusSoul: the condition for gaining this bonus soul ("the first
	// player to have 25¢ or more").
	BonusSoul func(g *Game, p PlayerID) bool
	// CopiesTapOnPlay: a loot card that, as it is played, copies a ↷
	// ability of an item in play ("? Card").
	CopiesTapOnPlay bool
	// Unattackable: "This can't be attacked."
	Unattackable bool
	// Guarded: while it returns true, this can't be attacked and can't
	// take damage ("While … this can't be attacked or take damage":
	// Pilfering Krampus, R-KRAMPUS-11). Damage to it is prevented.
	Guarded func(g *Game, self ObjectID) bool
	// MustAttackRandom: while this is in play, the active player must
	// attack one of the objects it lists, picked at random, once each
	// turn if able ("players must attack a random minion once each turn
	// if able": Pilfering Krampus Normal, R-KRAMPUS-13, Q-31). The
	// engine drops what can't be attacked.
	MustAttackRandom func(g *Game, self ObjectID) []ObjectID
	// NoSpoils: while this is in play, a monster dying gives no rewards
	// and no soul when it returns true for it; a soul card goes to
	// discard ("Players gain no rewards or souls when a minion dies":
	// Pilfering Krampus, R-KRAMPUS-14). It is asked as the monster dies,
	// still in its slot.
	NoSpoils func(g *Game, self, dying ObjectID) bool
	// GainsAbilities lists cards whose abilities this object has too:
	// "This has the abilities of other items with gold counters on them"
	// (Golden Trinket).
	GainsAbilities func(g *Game, self ObjectID) []CardRef
	// Back is the definition of the card's other face (R-MECH-33): a
	// card defined in the same set with Outside set, never dealt.
	Back CardRef
	// Indomitable: it can't be covered; put in a monster slot, it expands
	// monster slots by 1 and takes the new one (R-ABIL-23).
	Indomitable bool
	// NoDiscard: this room can't be put into discard while it returns
	// true ("till 4 goals are completed": Social Goals).
	NoDiscard func(g *Game, self ObjectID) bool
	// Attackable: an item or room that can be attacked, with its own stat
	// block (R-MECH-04: Punching Bag, Gus; Familiar).
	Attackable bool
	// RewardsToKiller: "The player who kills this gains its rewards"
	// (Ultra Greed). Its soul still goes to the active player (R-DEATH-08,
	// S-DCR #177, Q-88, 19.299).
	RewardsToKiller bool
	// TakesPenalties: "If another player would pay the death penalty, you
	// choose what item they would destroy and you gain any loot cards and
	// ¢ they would lose" (Shadow).
	TakesPenalties bool
	// CopiesTapAbilities: "This copies a ↷ ability of a non-eternal
	// item" (Placebo): it can use any of their ↷ abilities.
	CopiesTapAbilities bool
	// PeeksTreasure: "You may look at the top card of the treasure deck
	// at any time on your turn": the controller's view shows it.
	PeeksTreasure bool
	// Trinket: a loot card that becomes an item when it resolves
	// (R-ABIL-19); its abilities work only in play.
	Trinket bool
	// GoesFirst: a character whose player goes first (Cain).
	GoesFirst bool
	// StartingChoice: a character whose player looks at this many top
	// treasure cards at the start and picks one as an eternal starting
	// item; the rest go to the bottom (Eden, R-SETUP-09).
	StartingChoice int
	// Dice are the die numbers the card keeps, so a client can show them
	// ("You may change the result of your next roll this turn to this
	// result": Telepathy For Dummies); nil if none (15.67).
	Dice func(g *Game, self ObjectID) []int

	// Replacements are the card's replacement effects (R-ABIL-29).
	Replacements []Replacement
	// Abilities are activated, loot and triggered abilities (step 4.7).
	Abilities []Ability
	// Lingering are triggered abilities an effect starts with Linger;
	// they last till end of turn ("Till end of turn, each time …").
	Lingering []Ability
	// Statics are static abilities that change stats (R-ABIL-12).
	Statics []Static
	// Numbers are the printed numbers the card's own code reads with
	// c.Num or g.Num; the shared blocks list theirs (CardNumbers, ADR 046).
	Numbers []Number

	// Rewards are gained by the active player when it dies (R-CARD-31).
	Rewards []Reward
	// Tap marks cards with a ↷ ability; the death penalty deactivates
	// them (R-DEATH-14). Characters always have one.
	Tap bool
}

// CardSet is a set of card definitions, e.g. the Base Game.
type CardSet struct {
	Code  string // card_db set code, e.g. "b2"
	Name  string
	Cards []CardDef
	// Reprints add this set's copies of cards an older set defines.
	Reprints []Reprint
	// Groups are the cards' deck ratio groups (R-SETUP-17).
	Groups map[CardRef]RatioGroup
	// Challenges are the challenges whose cards this set holds
	// (ChallengeDef.Set), so a situation's setup.game finds one by its
	// ID (24.34).
	Challenges []*ChallengeDef
}

// Reprint is a set's copies of a card that an older set defines: the Gold
// Box's coins join the Base Game's in one deck (ADR 010).
type Reprint struct {
	Ref    CardRef
	Copies int
	// From is the set that defines the card, if not the Base Game. A game
	// without that set borrows the definition from it; the card then has
	// only the reprints' copies (ADR 010).
	From *CardSet
}

// cardIndex finds definitions by ref. It is built from the sets and is
// not part of the saved state, so it may use a map.
//
// One index serves every game with the same sets (EV-46, cachedIndex):
// it is read-only once built. Nothing may write into it, nor through a
// *CardDef that find or def return: the next game would see the change.
type cardIndex struct {
	defs  []CardDef
	byRef map[CardRef]int
	extra []int // reprinted copies, by index into defs
	// borrowed marks definitions taken from a set not in the game: they
	// have no copies of their own (ADR 010).
	borrowed []bool
	groups   []RatioGroup // deck ratio group, by index into defs
	// on lists, by index into defs, the events the card's triggered and
	// "as" abilities wait for; anyOn is all of them (EV-44, triggerKinds).
	on    [][]EventKind
	anyOn map[EventKind]bool
}

// indexCache holds the built indexes (EV-46). An index depends on its
// sets alone, so NewGame, Load and BuildTable share one per set list.
// Games run on many goroutines on a server; mu guards the list.
var indexCache struct {
	mu      sync.Mutex
	entries []indexEntry
}

// indexEntry is one built index and the sets it came from. Keeping the
// sets keeps their arrays alive, so no other set can take their address.
type indexEntry struct {
	sets []CardSet
	idx  *cardIndex
}

// maxCachedIndexes bounds the cache: a server uses a few set lists, but
// tests and fuzzers build many sets of their own. The oldest goes first.
const maxCachedIndexes = 32

// cachedIndex is the shared index for these sets, built at the first
// call. Two lists match only if every set is the same data: the same
// name and code, and the same card, reprint and group storage. A set's
// cards must not change after a game used it; a test that changes a
// card clones the set's slice first (as TestEdensAtOnce does).
func cachedIndex(sets ...CardSet) (*cardIndex, error) {
	c := &indexCache
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.entries {
		if sameSets(e.sets, sets) {
			return e.idx, nil
		}
	}
	idx, err := newCardIndex(sets...)
	if err != nil {
		return nil, err
	}
	if len(c.entries) == maxCachedIndexes {
		c.entries = append(c.entries[:0], c.entries[1:]...)
	}
	c.entries = append(c.entries, indexEntry{sets: append([]CardSet(nil), sets...), idx: idx})
	return idx, nil
}

// sameSets reports whether two set lists are the same data, in order.
func sameSets(a, b []CardSet) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !sameSet(&a[i], &b[i]) {
			return false
		}
	}
	return true
}

func sameSet(a, b *CardSet) bool {
	if a.Code != b.Code || a.Name != b.Name || !sameSlice(a.Cards, b.Cards) ||
		!sameSlice(a.Reprints, b.Reprints) || !sameMap(a.Groups, b.Groups) {
		return false
	}
	// A reprint's From set gives the borrowed definition (ADR 010).
	for i, r := range a.Reprints {
		f, g := r.From, b.Reprints[i].From
		if f != g {
			return false
		}
		if f != nil && (!sameSlice(f.Cards, g.Cards) || !sameMap(f.Groups, g.Groups)) {
			return false
		}
	}
	return true
}

// sameSlice: the same length and the same first element, so the same
// storage. Equal copies elsewhere do not match; they only miss the cache.
func sameSlice[T any](a, b []T) bool {
	return len(a) == len(b) && (len(a) == 0 || &a[0] == &b[0])
}

func sameMap[K comparable, V any](a, b map[K]V) bool {
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

func newCardIndex(sets ...CardSet) (*cardIndex, error) {
	idx := &cardIndex{byRef: map[CardRef]int{}}
	for _, s := range sets {
		for _, d := range s.Cards {
			if _, dup := idx.byRef[d.Ref]; dup {
				return nil, fmt.Errorf("card %s defined twice", d.Ref)
			}
			idx.byRef[d.Ref] = len(idx.defs)
			idx.defs = append(idx.defs, d)
			idx.groups = append(idx.groups, s.Groups[d.Ref])
		}
	}
	idx.borrowed = make([]bool, len(idx.defs))
	for _, s := range sets {
		for _, r := range s.Reprints {
			if _, ok := idx.byRef[r.Ref]; ok || r.From == nil {
				continue
			}
			for _, d := range r.From.Cards {
				if d.Ref == r.Ref {
					idx.byRef[d.Ref] = len(idx.defs)
					idx.defs = append(idx.defs, d)
					idx.borrowed = append(idx.borrowed, true)
					idx.groups = append(idx.groups, r.From.Groups[d.Ref])
					break
				}
			}
		}
	}
	idx.extra = make([]int, len(idx.defs))
	for _, s := range sets {
		for _, r := range s.Reprints {
			i, ok := idx.byRef[r.Ref]
			if !ok {
				return nil, fmt.Errorf("set %s reprints %s, which no set in the game defines", s.Code, r.Ref)
			}
			idx.extra[i] += r.Copies
		}
	}
	idx.on, idx.anyOn = triggerKinds(idx.defs)
	return idx, nil
}

// copies is how many copies of defs[i] the game uses: its own set's and
// every reprint's (ADR 010).
func (idx *cardIndex) copies(i int) int {
	if idx.borrowed[i] {
		return idx.extra[i] // the defining set is not in the game (ADR 010)
	}
	return max(idx.defs[i].Copies, 1) + idx.extra[i]
}

// find is the definition of a card; read it, never write it (the index
// is shared, EV-45). An unknown card gives noDef, so a reader that skips
// ok sees the zero definition, as with the copy find returned before.
func (idx *cardIndex) find(ref CardRef) (*CardDef, bool) {
	i, ok := idx.byRef[ref]
	if !ok {
		return &noDef, false
	}
	return &idx.defs[i], true
}

// noDef is the definition of no card; never written.
var noDef CardDef

// RewardKind is what a reward box gives (R-CARD-31).
type RewardKind int

// The reward kinds.
const (
	RewardCents RewardKind = iota
	RewardLoot
	RewardTreasure
)

// Reward is one line of a reward box, e.g. 3 cents. Roll rewards
// ("Roll- gain X¢") give as many as a roll's result.
type Reward struct {
	Kind   RewardKind
	Amount int
	Roll   bool
}

func (r Reward) action() ActionKind {
	switch r.Kind {
	case RewardLoot:
		return ActLoot
	case RewardTreasure:
		return ActGainTreasure
	case RewardCents:
		return ActGainCents
	default:
		return ActGainCents
	}
}
