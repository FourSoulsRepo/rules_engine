package rulesengine

import (
	"fmt"
	"slices"
)

// NoPlayer marks objects controlled by the game, not by a player.
const NoPlayer PlayerID = -1

// ObjectID names one object. A card that changes zone becomes a new
// object with a new ID (R-ZONE-01); old IDs are never reused.
type ObjectID int

// DeckKind is one of the decks (R-ZONE-04).
type DeckKind int

// The decks. Rooms come with later sets.
const (
	TreasureDeck DeckKind = iota
	LootDeck
	MonsterDeck
	RoomDeck
	deckCount
)

// ZoneKind is where an object is (R-ZONE).
type ZoneKind int

// The zones.
const (
	ZoneGone    ZoneKind = iota // the object moved on and became a new object
	ZoneDeck                    // hidden (R-ZONE-04)
	ZoneDiscard                 // public (R-ZONE-07)
	ZoneHand                    // hidden from other players (R-ZONE-08)
	ZoneInPlay                  // public (R-ZONE-02)
	ZoneCovered                 // under another card in a slot (R-ZONE-10)
	ZoneStack                   // on the stack (R-STACK-01)
	ZoneOutside                 // outside the game (R-ZONE-13)
)

// SlotKind is a row of slots on the table.
type SlotKind int

// The slot rows.
const (
	ShopSlot SlotKind = iota
	MonsterSlot
	RoomSlot
	// FinalBossSlot and MinionSlot are a challenge's own rows (ADR 028,
	// Decision 7; R-CHAL-02, R-CHAL-07).
	FinalBossSlot
	MinionSlot
)

// Zone tells exactly where an object is.
type Zone struct {
	Kind ZoneKind `json:"kind"`
	Deck DeckKind `json:"deck,omitempty"` // for decks and discards
	Slot SlotKind `json:"slot,omitempty"` // for objects in or under a slot
	// Index is the slot number for slot objects.
	Index int `json:"index,omitempty"`
}

// Role is what an object in play is (R-CARD).
type Role int

// The roles of objects in play.
const (
	RoleNone      Role = iota // not in play
	RoleCharacter             // R-CARD-25
	RoleItem                  // R-CARD-01
	RoleMonster               // R-CARD-09
	RoleEvent                 // R-CARD-09
	RoleSoul                  // R-CARD-18
	RoleCurse                 // R-ABIL-20
	RoleRoom                  // R-CARD-33
)

// Object is one card in one zone.
type Object struct {
	ID         ObjectID `json:"id"`
	Card       CardRef  `json:"card"`
	Zone       Zone     `json:"zone"`
	Role       Role     `json:"role,omitempty"`
	Controller PlayerID `json:"controller"`
	// Next is the object this card became when it moved (R-ZONE-01). An
	// event's abilities still on the stack find their card by it: "this
	// becomes a soul" from the discard (S-DCR #154, Q-78).
	Next ObjectID `json:"next,omitempty"`
	// ObjectExtra holds the rare fields, nil while all of them are zero
	// (ADR 050, Decision 1). Read them with the methods of the same name
	// (nil reads as zero); write them through Extra. Its fields are
	// flattened into the object's JSON.
	*ObjectExtra
	Charged bool `json:"charged"`
	// Eternal is set when an effect makes the object eternal, e.g. Eden's
	// starting item (R-ABIL-18).
	Eternal bool `json:"eternal,omitempty"`
	// LostEternal: an effect took Eternal away ("This loses eternal":
	// Birthright).
	LostEternal bool `json:"lost_eternal,omitempty"`
	// StartingItem marks a character's starting item (R-CARD-26), also
	// one picked at the start (Eden).
	StartingItem bool `json:"starting_item,omitempty"`
	// Flipped: the back face is up (R-MECH-33); the object acts as its
	// card's Back. Counters, damage and charge stay (R-MECH-53).
	Flipped bool `json:"flipped,omitempty"`
	// NoAbilities: the card "loses all abilities" (a soul made by
	// BecomeSoul, The Chest). Other treasure souls keep theirs (R-CARD-38).
	NoAbilities bool `json:"no_abilities,omitempty"`
	// DoubleRewards doubles a dying monster's rewards (Dinga).
	DoubleRewards bool `json:"double_rewards,omitempty"`
	// NoSpoils: this dead card gives no rewards and no soul
	// (CardDef.NoSpoils, R-KRAMPUS-14).
	NoSpoils bool `json:"no_spoils,omitempty"`
}

// ObjectExtra is the part of an Object that few objects use (ADR 050,
// Decision 1): in sims under 1.2% of objects set any of these fields,
// while about 95% are deck or discard cards or gone. An object points
// to one only after a write through Object.Extra; Clone gives each
// copy its own (cloneExtra). A new Object field goes here unless most
// objects set it (docs/wiki/Rules-engine.md, Object layout).
type ObjectExtra struct {
	Damage int `json:"damage,omitempty"`
	// HitsThisTurn counts the times it took damage this turn.
	HitsThisTurn int       `json:"hits_this_turn,omitempty"`
	Counters     []Counter `json:"counters,omitempty"`
	// CopyOf is the card this object is a copy of; CopyThisTurn ends the
	// copy at the end of the turn.
	CopyOf       CardRef `json:"copy_of,omitempty"`
	CopyThisTurn bool    `json:"copy_this_turn,omitempty"`
	// CopyTillYourTurn ends the copy at the start of its controller's next
	// turn (Undefined).
	CopyTillYourTurn bool `json:"copy_till_your_turn,omitempty"`
	// CopiesUnder are the older copies CopyOf covers, oldest first, each
	// with how long it lasts (Till: CopyForGood, CopyEndOfTurn or
	// CopyTillYourTurn). When CopyOf ends, the newest left shows (19.284:
	// Modeling Clay as Diplopia). Use BecomeCopy; see copies.
	CopiesUnder []Gain `json:"copies_under,omitempty"`
	// Gained is a card whose abilities this object has too (R-ABIL-38:
	// Glitch); GainedTill ends it: GainEndOfTurn or GainTillYourTurn.
	// MoreGained are the gains after the first, in the order made
	// (Ghostly Trickery twice, Q-46); see gains.
	Gained     CardRef `json:"gained,omitempty"`
	GainedTill int     `json:"gained_till,omitempty"`
	MoreGained []Gain  `json:"more_gained,omitempty"`
	// ATKSet, if not 0, is the object's ATK plus 1 ("Its ATK becomes 1":
	// Hemoptysis).
	ATKSet int `json:"atk_set,omitempty"`
	// Under lists cards put under this object; they are outside the game
	// (R-ZONE-13: Friendly Ball).
	Under []ObjectID `json:"under,omitempty"`
	// KilledBy is who dealt the damage that brought it to 0 HP, plus 1
	// (0: nobody yet); KilledOn is the attack roll, if it was combat.
	KilledBy int `json:"killed_by,omitempty"`
	KilledOn int `json:"killed_on,omitempty"`
	// Chosen is a number the card's ability chose and keeps, not a
	// counter (Crystal Ball's guess); 0 if none.
	Chosen int `json:"chosen,omitempty"`
	// ChosenAt is Game.Throws when Chosen was chosen (ThrowMark).
	ChosenAt int `json:"chosen_at,omitempty"`
	// ShareRewards also gain a dead card's rewards (Sibling Rivalry).
	ShareRewards []PlayerID `json:"share_rewards,omitempty"`
}

// Killer is the player who brought the object to 0 HP, or NoPlayer.
func (o *Object) Killer() PlayerID { return PlayerID(o.KilledBy() - 1) }

// CountersOf returns how many counters named name the object has.
func (o *Object) CountersOf(name string) int { return countOf(o.Counters(), name) }

// addCounters adds n counters (or removes, if negative), never below 0.
func (o *Object) addCounters(name string, n int) {
	if n <= 0 && o.ObjectExtra == nil {
		return // nothing to take away
	}
	x := o.Extra()
	x.Counters = addCount(x.Counters, name, n)
}

// countOf is how many counters named name a list holds; objects and
// players keep their counters alike (R-MECH-12, R-MECH-13).
func countOf(cs []Counter, name string) int {
	for _, c := range cs {
		if c.Name == name {
			return c.Count
		}
	}
	return 0
}

// addCount adds n counters named name to a list (or removes, if
// negative), never below 0; a name at 0 leaves the list.
func addCount(cs []Counter, name string, n int) []Counter {
	for i, c := range cs {
		if c.Name == name {
			cs[i].Count = max(c.Count+n, 0)
			if cs[i].Count == 0 {
				cs = append(cs[:i], cs[i+1:]...)
			}
			return cs
		}
	}
	if n > 0 {
		cs = append(cs, Counter{Name: name, Count: n})
	}
	return cs
}

// Shield prevents damage to Target: the whole next instance, or up to
// Amount of it when Amount > 0 (R-MECH-46). It lasts till end of turn.
type Shield struct {
	Target Target `json:"target"`
	Amount int    `json:"amount,omitempty"`
	// Cap > 0 reduces the next instance to at most Cap instead.
	Cap int `json:"cap,omitempty"`
	// Pool: Amount is "the next N damage", used up over several hits; it
	// stays till it is used or the turn ends (S-DCR #6, Q-58). Without
	// it Amount is "the next instance of up to N", one hit.
	Pool bool `json:"pool,omitempty"`
	// Source is the object that made the shield (Host Hat reacts).
	Source ObjectID `json:"source,omitempty"`
}

// Boost is a "till end of turn" stat change (R-TURN-13). It applies to
// Object, or to Player when Object is 0.
type Boost struct {
	Stat   Stat     `json:"stat"`
	Player PlayerID `json:"player"`
	Object ObjectID `json:"object,omitempty"`
	Amount int      `json:"amount"`
	// Source is the object whose ability gave the boost, so a client can
	// show why a stat changed (V-41); 0 in states from before 15.54.
	Source ObjectID `json:"source,omitempty"`
	// Since is Game.Throws when the boost was given, for a chosen number
	// that counts only later throws (ThrowMark, 19.291).
	Since int `json:"since,omitempty"`
}

// Counter is a counter on an object; Name is "" for a generic counter
// (R-MECH-12).
type Counter struct {
	Name  string `json:"name,omitempty"`
	Count int    `json:"count"`
}

// Player is one seat at the table.
type Player struct {
	ID        PlayerID   `json:"id"`
	Character ObjectID   `json:"character"`
	Cents     int        `json:"cents"`
	Hand      []ObjectID `json:"hand"`
	// InPlay holds items, souls and curses the player controls.
	InPlay []ObjectID `json:"in_play"`
	Damage int        `json:"damage,omitempty"` // tied to the player (R-MECH-19)
	Dead   bool       `json:"dead,omitempty"`   // died this turn (R-DEATH-17)
	// CopyNextLoot: the next non-trinket loot p plays this turn is
	// copied (Blank Card).
	CopyNextLoot bool `json:"copy_next_loot,omitempty"`
	// CopySource is the object that made CopyNextLoot, for the view
	// (ADR 037 item 3.17); 0 when unknown.
	CopySource ObjectID `json:"copy_source,omitempty"`
	// HelpSource is the object that made p a helper of the active
	// player's next attack (Sibling Rivalry, Turn.NextHelpers), for the
	// view (ADR 037 item 3.17, 18.38); 0 when unknown.
	HelpSource ObjectID `json:"help_source,omitempty"`
	// SkipTurns: the player skips this many of their next turns (Famine).
	SkipTurns int `json:"skip_turns,omitempty"`
	// SkipSources are the objects that made the last skips, oldest
	// first, for the view (ADR 037 item 3.17). States from before 18.36
	// may have fewer than SkipTurns: the first skips then have none.
	SkipSources []ObjectID `json:"skip_sources,omitempty"`
	// Activations and LootPlayed count this turn's activated abilities
	// and loot cards played (Shadow of Famine).
	Activations int `json:"activations,omitempty"`
	LootPlayed  int `json:"loot_played,omitempty"`
	// TimesDamaged counts this turn's damage ("the first time you take
	// damage each turn").
	TimesDamaged int `json:"times_damaged,omitempty"`
	// ExtraLootPlays come from abilities and last until the turn ends.
	ExtraLootPlays int `json:"extra_loot_plays,omitempty"`
	// Rolls and LastRoll are this turn's resolved rolls ("your first dice
	// roll each turn", "twice in a row": R-DICE-08).
	Rolls    int `json:"rolls,omitempty"`
	LastRoll int `json:"last_roll,omitempty"`
	// LastAttack is this turn's last attack roll ("twice in a row on an
	// attack roll": R-DICE-09).
	LastAttack int `json:"last_attack,omitempty"`
	// GiftDeclines counts p's offers of ¢ declined this turn, to every
	// receiver (R-BARTER-12); the turn's cleanup resets it.
	GiftDeclines int `json:"gift_declines,omitempty"`
	// KilledBy is who dealt the damage or effect that killed the player
	// this turn, plus 1 (0: nobody).
	KilledBy int `json:"killed_by,omitempty"`
	// Counters are on the player, not the character: they stay when the
	// player dies or the character changes (R-MECH-13, Q-45: fear).
	Counters []Counter `json:"counters,omitempty"`
}

// Slot is one table slot; the last card is on top and in play, the rest
// are covered (R-ZONE-10).
type Slot struct {
	Cards []ObjectID `json:"cards"`
}

// Game is the whole game state. It holds no Go maps, so it encodes to
// JSON the same way every time (A-08).
type Game struct {
	RNG     RNG      `json:"rng"`
	Players []Player `json:"players"`
	Objects []Object `json:"objects"` // index = ObjectID

	// Decks and discards: the last element is the top card.
	Decks    [deckCount][]ObjectID `json:"decks"`
	Discards [deckCount][]ObjectID `json:"discards"`

	Shop     []Slot `json:"shop"`
	Monsters []Slot `json:"monsters"`
	Rooms    []Slot `json:"rooms,omitempty"`
	// Bosses are the final boss slots and Minions the minion slots of a
	// challenge (ADR 028, Decision 7); empty in a regular game.
	Bosses  []Slot `json:"bosses,omitempty"`
	Minions []Slot `json:"minions,omitempty"`

	Outside []ObjectID `json:"outside"`
	// BonusSouls are the active bonus souls, outside the game (R-SETUP-06).
	BonusSouls []ObjectID `json:"bonus_souls,omitempty"`

	// Queue holds pending actions that cards may rewrite (A-05).
	Queue []Action `json:"queue,omitempty"`
	// Attack is the attack in progress (R-ATK).
	Attack AttackState `json:"attack"`
	// Purchase is a declared purchase (R-SHOP).
	Purchase PurchaseState `json:"purchase"`

	// Chain is the hash of the steps applied so far, and Applied counts them;
	// each step's checksum builds on Chain (RP-12).
	Chain   uint64 `json:"chain,omitempty"`
	Applied int    `json:"applied,omitempty"`

	// Choice is the open question of a choose prompt.
	Choice *Choice `json:"choice,omitempty"`
	// StartChoices are the open start-of-game choices, one per player
	// still choosing, in seat order (R-SETUP-09, 20.22). They are open at
	// the same time; Choice and Waiting show one of them.
	StartChoices []Choice `json:"start_choices,omitempty"`
	// Throw is the roll waiting for its die to be thrown (PromptThrow).
	Throw *Throw `json:"throw,omitempty"`
	// FirstRoll is the first-player roll before turn 1 (15.43).
	FirstRoll *FirstRoll `json:"first_roll,omitempty"`
	// Activating is an ability being put on the stack (targets pending).
	Activating *Activation `json:"activating,omitempty"`
	// FreeLoot is the loot card being played without a loot play
	// (Distant Admiration); 0 for none.
	FreeLoot ObjectID `json:"free_loot,omitempty"`
	// PendingTriggers wait to go on the stack (R-ABIL-14).
	PendingTriggers []PendingTrigger `json:"pending_triggers,omitempty"`
	// Boosts and Shields last till end of turn (R-TURN-13). A shield
	// prevents the next damage its target would take (R-MECH-46).
	// Compost: the next loot comes from the top of the loot discard.
	Compost bool `json:"compost,omitempty"`
	// CompostSource is the object that made Compost (ADR 037 item 3.18).
	CompostSource ObjectID `json:"compost_source,omitempty"`
	// ExtraTurn: the active player takes another turn after this one.
	ExtraTurn bool `json:"extra_turn,omitempty"`
	// ExtraTurnSource is the object that made ExtraTurn (ADR 037 item 3.17).
	ExtraTurnSource ObjectID `json:"extra_turn_source,omitempty"`
	// ExtraTurnsMore are further extra turns after that one: extra turns
	// stack (S-DCR #149, Q-59).
	ExtraTurnsMore int `json:"extra_turns_more,omitempty"`

	Boosts  []Boost  `json:"boosts,omitempty"`
	Shields []Shield `json:"shields,omitempty"`
	// Lingering abilities last till end of turn (Linger).
	Lingering []Lingering `json:"lingering,omitempty"`
	// Markers change numbers in effect text till end of turn (Magic Marker).
	Markers []Marker `json:"markers,omitempty"`
	// RewardChanges change monsters' rewards till end of turn, in the
	// order made (rewards.go, Q-48).
	RewardChanges []RewardChange `json:"reward_changes,omitempty"`
	// ManyDice: the next roll is made with Dice dice and Chooser picks the
	// result (Mutant Spider, R-DICE-11).
	ManyDice []ManyDice `json:"many_dice,omitempty"`

	// Stack: the last item is on top (R-STACK-02).
	Stack    []StackItem `json:"stack"`
	StackSeq int         `json:"stack_seq"`
	// Throws counts the dice thrown, rerolls too (R-DICE-01, R-DICE-13).
	// A "before a dice is rolled" choice counts only later throws (19.291).
	Throws int `json:"throws,omitempty"`
	// RollThrows are the rolls on the stack that were thrown, each with
	// Throws at its last throw, till it resolves (ThrownAfter).
	RollThrows []RollThrow `json:"roll_throws,omitempty"`

	Turn     Turn       `json:"turn"`
	Priority Priority   `json:"priority"`
	Waiting  Prompt     `json:"waiting"`
	MaxHand  int        `json:"max_hand"`  // default 10 (R-TURN-11)
	WinSouls int        `json:"win_souls"` // default 4 (R-WIN-01)
	Over     bool       `json:"over,omitempty"`
	Winners  []PlayerID `json:"winners,omitempty"`
	// Challenge is the co-op challenge being played; nil in a regular
	// game (ADR 028).
	Challenge *ChallengeState `json:"challenge,omitempty"`
	// Teams is the team, 0 or 1, of each seat in a 2 vs 2 game (ADR
	// 040, R-WIN-05); nil in a free-for-all game.
	Teams []int `json:"teams,omitempty"`
	// Giving: players may give ¢ to each other (Setup.GiveCents, ADR
	// 041); off in a challenge and in games from before it.
	Giving bool `json:"giving,omitempty"`

	// Sets lists the card sets in play; definitions are looked up by name
	// when a saved game is loaded.
	Sets []string `json:"sets"`
	// Banned lists the cards the host left out of the game (GS-13).
	Banned []CardRef `json:"banned,omitempty"`

	// AskSeq numbers Ask effects; asks holds the waiting ones (not saved:
	// see Asking.Key).
	AskSeq int `json:"ask_seq,omitempty"`
	asks   map[int]askEffect
	// saved keeps the last clean state for a save at a nested ask
	// (19.177; not saved).
	saved tracking
	// maxHP is the max HP at the last checkMaxHP (R-MECH-21; not saved:
	// between Apply calls it is the current max HP, EV-16).
	maxHP map[hpKey]int

	cards  *cardIndex
	events []Event
	// forcedRolls lets tests and tutorials decide dice results (Setup.Rolls);
	// never set in regular games. Not in the state's JSON, so not in
	// Checksum or a Clone; Save keeps what is left beside it (EV-13).
	forcedRolls []int
	// forcedPicks name the next random picks by option label (24.30):
	// only a situation's setup.random sets them, never a game. pickErr
	// is the first forced pick that was no option; the runner reports it.
	// Save keeps the picks left, as the rolls; not the count or error.
	forcedPicks []string
	pickCount   int
	pickErr     error
	// changes logs each move and shuffle since TakeSnapshot, for
	// CheckEvents; nil (off) in games.
	changes *changeLog
	// broken: a recovered panic left the state half changed and it could
	// not be rebuilt; Apply refuses with ErrBroken (ADR 048; not saved).
	broken bool
}

// newObject adds a card as a new object and returns its ID.
func (g *Game) newObject(card CardRef, zone Zone, controller PlayerID) ObjectID {
	id := ObjectID(len(g.Objects))
	g.Objects = append(g.Objects, Object{ID: id, Card: card, Zone: zone, Controller: controller})
	return id
}

// Object returns the object with that ID.
func (g *Game) Object(id ObjectID) *Object {
	if id < 0 || int(id) >= len(g.Objects) {
		panic(fmt.Sprintf("rulesengine: no object %d", id))
	}
	return &g.Objects[id]
}

// move puts the card of id into a new zone as a new object (R-ZONE-01).
// The old object is gone; callers update the zone lists.
func (g *Game) move(id ObjectID, to Zone, controller PlayerID) ObjectID {
	old := g.Object(id)
	card, from := old.Card, old.Zone
	old.Zone = Zone{Kind: ZoneGone}
	nid := g.newObject(card, to, controller)
	g.Object(id).Next = nid // newObject may have grown the list
	if g.changes != nil {   // TakeSnapshot turns the log on (22.2)
		g.changes.moves = append(g.changes.moves, moveLeg{from: id, to: nid, fromZone: from, toZone: to, at: len(g.events)})
	}
	return nid
}

// Follow is where the card of id is now: id, or the object it became
// after its moves (Object.Next).
func (g *Game) Follow(id ObjectID) ObjectID {
	for n := 0; n < 64 && g.Object(id).Next != 0; n++ {
		id = g.Object(id).Next
	}
	return id
}

// Checksum is a stable hash of the whole state (RP-12): the binary form
// of every field the saved state holds, in FNV-64a (hash.go, ADR 050).
// It fails only on a message value of a kind a save cannot read back.
func (g *Game) Checksum() (uint64, error) {
	h := newHasher()
	h.game(g)
	return h.sum, h.err
}

// inPlay lists the objects in play whose abilities work, in a fixed
// order: each player's character and play area in seat order, then the
// top of every monster and room slot, then of the final boss and minion
// slots, then a challenge's rule card (ADR 028). Souls are left out: a
// soul only counts for its value (R-CARD-18).
func (g *Game) inPlay() []ObjectID {
	var out []ObjectID
	g.eachInPlay(func(id ObjectID) { out = append(out, id) })
	return out
}

// eachInPlay calls f for each object of inPlay, in its order, without
// building the list: stats read it at every step (23.10).
func (g *Game) eachInPlay(f func(ObjectID)) {
	for _, pl := range g.Players {
		f(pl.Character)
		for _, id := range pl.InPlay {
			if g.Object(id).Role != RoleSoul || g.soulKeepsAbilities(id) {
				f(id)
			}
		}
	}
	// Shop items' abilities do not work in the shop (R-CARD-05).
	for _, rows := range [...][]Slot{g.Monsters, g.Rooms, g.Bosses, g.Minions} {
		for _, s := range rows {
			if top, ok := s.TopOf(); ok && g.Object(top).Zone.Kind == ZoneInPlay {
				f(top)
			}
		}
	}
	if g.Challenge != nil {
		f(g.Challenge.Card)
	}
}

// ManyDice is a pending "roll several dice, one is the result".
type ManyDice struct {
	Chooser PlayerID `json:"chooser"`
	Dice    int      `json:"dice"`
	// Values and StackID are set once the roll is made.
	Values  []int `json:"values,omitempty"`
	StackID int   `json:"stack_id,omitempty"`
	// Source is the object that asked for the dice before the roll
	// (Mutant Spider), for the view (ADR 037 item 3.18); 0 if none.
	Source ObjectID `json:"source,omitempty"`
}

// soulKeepsAbilities: a treasure that became a soul keeps its abilities
// unless it says it loses them (R-CARD-38: Experimental Treatment).
func (g *Game) soulKeepsAbilities(id ObjectID) bool {
	o := g.Object(id)
	return o.Role == RoleSoul && !o.NoAbilities && g.kindOf(id) == TreasureCard
}

// How long a gained card's abilities last (Object.GainedTill).
const (
	GainEndOfTurn    = 1
	GainTillYourTurn = 2
)

// Gain is a card whose abilities an object gained, and how long it
// keeps them: GainEndOfTurn or GainTillYourTurn.
type Gain struct {
	Card CardRef `json:"card,omitempty"`
	Till int     `json:"till,omitempty"`
}

// facesOf lists the cards whose abilities an object has: the card it
// acts as, then any it gained (R-ABIL-38: Glitch, Golden Trinket).
func (g *Game) facesOf(id ObjectID) []CardRef {
	var out []CardRef
	g.eachFace(id, func(c CardRef) { out = append(out, c) })
	return out
}

// eachFace calls f for each card of facesOf, in its order, without
// building the list (23.10).
func (g *Game) eachFace(id ObjectID, f func(CardRef)) {
	card := g.CardOf(id)
	f(card)
	if o := g.Object(id); o.Gained() != "" {
		f(o.Gained())
		for _, gn := range o.MoreGained() {
			f(gn.Card)
		}
	}
	if d, ok := g.cards.find(card); ok && d.GainsAbilities != nil {
		for _, c := range d.GainsAbilities(g, id) {
			f(c)
		}
	}
}

// GainAbilities gives an object the abilities of card till the end of
// this turn, or till the start of its controller's next turn. Gains
// add up: each keeps its own end (R-ABIL-38, Q-46, Q-47). Stats,
// rewards and soul are no abilities; they stay the object's own. A
// gain ends when the object leaves play: the new object has none.
func (g *Game) GainAbilities(id ObjectID, card CardRef, till int) {
	o := g.Object(id)
	o.setGains(append(o.gains(), Gain{Card: card, Till: till}))
}

// gains lists the object's gained cards, oldest first.
func (o *Object) gains() []Gain {
	if o.Gained() == "" {
		return nil
	}
	return append([]Gain{{Card: o.Gained(), Till: o.GainedTill()}}, o.MoreGained()...)
}

// setGains stores gains: the first in Gained, so a save with one gain
// looks as before; the rest in MoreGained.
func (o *Object) setGains(gs []Gain) {
	if len(gs) == 0 {
		if x := o.ObjectExtra; x != nil {
			x.Gained, x.GainedTill, x.MoreGained = "", 0, nil
		}
		return
	}
	x := o.Extra()
	x.Gained, x.GainedTill, x.MoreGained = gs[0].Card, gs[0].Till, nil
	if len(gs) > 1 {
		x.MoreGained = slices.Clone(gs[1:])
	}
}

// endGains ends the object's gains that last till: GainEndOfTurn at
// the cleanup, GainTillYourTurn as its controller's turn starts.
func (o *Object) endGains(till int) {
	if o.Gained() == "" {
		return
	}
	o.setGains(slices.DeleteFunc(o.gains(), func(gn Gain) bool { return gn.Till == till }))
}

// RollThrow is a roll on the stack (StackID) and Game.Throws at its last
// throw (19.291).
type RollThrow struct {
	StackID int `json:"stack_id,omitempty"`
	Throw   int `json:"throw,omitempty"`
}
