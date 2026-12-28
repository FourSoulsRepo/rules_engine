package rulesengine

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// ViewerKind is who looks at the game (A-07, SP-01, SP-02).
type ViewerKind int

// The viewer kinds.
const (
	ViewPlayer    ViewerKind = iota // a seated player: sees their own hand
	ViewSpectator                   // public information only
	ViewJudge                       // sees every hand, never deck order or the RNG
)

// Viewer is one person looking at the game.
type Viewer struct {
	Kind   ViewerKind
	Player PlayerID // for ViewPlayer
}

// CardView is a visible card.
type CardView struct {
	ID      ObjectID `json:"id"`
	Card    CardRef  `json:"card"`
	Role    Role     `json:"role,omitempty"`
	Charged bool     `json:"charged"`
	Damage  int      `json:"damage,omitempty"`
	// Counters are the counters on the card, e.g. charge counters.
	Counters []Counter `json:"counters,omitempty"`
	// Stats are a monster's live and printed stats (C-03); nil for
	// other cards.
	Stats *MonsterStats `json:"stats,omitempty"`
	// Abilities are the words of each ability an activate intent may
	// pick, by its Choice; only on a played card with two or more
	// activated abilities, so a client can offer the lines (C-05).
	Abilities []string `json:"abilities,omitempty"`
	// Souls is the soul value the card adds to its owner, on a soul in
	// play or a player's character, so a client can tie crystals to it
	// (V-43).
	Souls int `json:"souls,omitempty"`
	// ZeroSouls: a soul in play worth 0, e.g. a copier that became a
	// soul (19.256). Souls is then left out, and a view without either
	// is an old one that counts 1, so this tells them apart (19.269).
	ZeroSouls bool `json:"zero_souls,omitempty"`
	// Dice are the die numbers the card keeps (CardDef.Dice), e.g. a
	// stored roll or a chosen number (15.67).
	Dice []int `json:"dice,omitempty"`
	// Flipped: the back face is up, and Card is the back's ref (ADR 023).
	Flipped bool `json:"flipped,omitempty"`
	// Copy is the card whose abilities this card uses by copying them:
	// see copyOf. Empty when it uses its own (19.106).
	Copy CardRef `json:"copy,omitempty"`
	// MoreCopies are the cards it gained abilities from after Copy, in
	// the order gained: Trick on Hard rolls twice (Q-46, 19.157).
	MoreCopies []CardRef `json:"more_copies,omitempty"`
	// Under are the cards put under this card, face up for everyone, as
	// on a real table: Friendly Ball's monster (R-ZONE-13, 19.244).
	Under []CardRef `json:"under,omitempty"`
}

// MonsterStats are a monster's stats now and as printed, so a client can
// mark the ones that changed (C-03).
type MonsterStats struct {
	HP         int `json:"hp"`
	DC         int `json:"dc"`
	ATK        int `json:"atk"`
	PrintedHP  int `json:"printed_hp"`
	PrintedDC  int `json:"printed_dc"`
	PrintedATK int `json:"printed_atk"`
	// Sources are what changes the monster's HP, DC and ATK now (V-41).
	Sources []StatSourceView `json:"sources,omitempty"`
	// Rewards are the rewards the monster gives now, only while this
	// turn changed them (Rewards, R-TRICK-13, R-TRICK-15); the card
	// shows the printed ones.
	Rewards []RewardView `json:"rewards,omitempty"`
}

// RewardView is one reward line: Kind is "cents", "loot" or
// "treasure"; Roll gives as many as a roll's result (R-CARD-31).
type RewardView struct {
	Kind   string `json:"kind"`
	Amount int    `json:"amount,omitempty"`
	Roll   bool   `json:"roll,omitempty"`
}

// StatSourceView is one source of a stat change, so a client can show
// why a stat changed (V-41). Stat is a statKeys value ("hp", "atk",
// "damage_taken", "no_souls", ...), a shield key or a hidden effect key
// (hiddenViews); Lasts is a lastsKeys value. Card is the source's card,
// "" when it is hidden. A flag stat has Amount 1 (ADR 037).
type StatSourceView struct {
	Stat   string   `json:"stat,omitempty"`
	Source ObjectID `json:"source,omitempty"`
	Card   CardRef  `json:"card,omitempty"`
	Amount int      `json:"amount,omitempty"`
	Lasts  string   `json:"lasts,omitempty"`
	When   Msg      `json:"when,omitzero"`
	// Everyone: a game-wide effect, sent on the player who made it; it
	// is for every player (ADR 037 item 3.18).
	Everyone bool `json:"everyone,omitempty"`
	// Numbers are the printed numbers of the effect's line as they read
	// now, in its order (ADR 046 item 16): roll_to_one's "a 2 or 3
	// becomes 1" is [2 3 1] until Magic Marker changes one.
	Numbers []int `json:"numbers,omitempty"`
}

// PlayerView is what a viewer sees of one player.
type PlayerView struct {
	ID        PlayerID   `json:"id"`
	Character CardView   `json:"character"`
	HP        int        `json:"hp"`
	ATK       int        `json:"atk"`
	Cents     int        `json:"cents"`
	Souls     int        `json:"souls"`
	Dead      bool       `json:"dead,omitempty"`
	InPlay    []CardView `json:"in_play"`
	HandSize  int        `json:"hand_size"`
	Hand      []CardView `json:"hand,omitempty"` // only when the viewer may see it
	// LootPlays, Attacks and Purchases are what the player may still do
	// now, bonuses included; attacks and purchases only on their turn.
	LootPlays int `json:"loot_plays"`
	Attacks   int `json:"attacks"`
	Purchases int `json:"purchases"`
	// TreasureTop is the top treasure card, when this player may look at
	// it now (There's Options) and the viewer may see it.
	TreasureTop *CardView `json:"treasure_top,omitempty"`

	// PrintedHP and PrintedATK are the character's, so a client can mark
	// a changed stat; Sources say why it changed (V-41).
	PrintedHP  int              `json:"printed_hp"`
	PrintedATK int              `json:"printed_atk"`
	Sources    []StatSourceView `json:"sources,omitempty"`
	// Counters are on the player, not the character, e.g. fear counters
	// (R-MECH-13, Q-45).
	Counters []Counter `json:"counters,omitempty"`
}

// SlotView is a table slot: the top card and the covered ones below.
type SlotView struct {
	Top     *CardView  `json:"top,omitempty"`
	Covered []CardView `json:"covered,omitempty"`
}

// GameView is everything one viewer may see.
type GameView struct {
	Players   []PlayerView   `json:"players"`
	Shop      []SlotView     `json:"shop"`
	Monsters  []SlotView     `json:"monsters"`
	DeckSizes [deckCount]int `json:"deck_sizes"`
	// Rooms are the room slots; empty without the room deck (R-SETUP-16).
	Rooms []SlotView `json:"rooms,omitempty"`
	// Bosses are a challenge's final boss slots and Minions its minion
	// slots (ADR 028, Decision 9.3); empty in a regular game.
	Bosses  []SlotView `json:"bosses,omitempty"`
	Minions []SlotView `json:"minions,omitempty"`
	// Discards are the top card of each discard pile, nil when it is
	// empty; DiscardSizes are the piles' sizes. The rest of a pile is
	// not sent: no view shows it.
	Discards     [deckCount]*CardView `json:"discards"`
	DiscardSizes [deckCount]int       `json:"discard_sizes"`
	BonusSouls   []CardView           `json:"bonus_souls,omitempty"`
	Stack        []StackItem          `json:"stack"`
	Turn         Turn                 `json:"turn"`
	Waiting      Prompt               `json:"waiting"`
	Over         bool                 `json:"over,omitempty"`
	Winners      []PlayerID           `json:"winners,omitempty"`
	// Teams is the team, 0 or 1, of each seat in a 2 vs 2 game (ADR
	// 040, item 4.7); every player sees it. None in a free-for-all game.
	Teams []int `json:"teams,omitempty"`
	// WinSouls is the soul value that wins the game (R-WIN-01), so a
	// client can show how far each player still has to go (V-30).
	WinSouls int `json:"win_souls"`
	// Revealed is the monster-deck card a deck attack drew, while the
	// attacker picks its slot (R-ATK-08); it is public (19.9).
	Revealed *CardView `json:"revealed,omitempty"`
	// Subject is the card the open question is about, e.g. the deck top
	// a player looks at; only for the chooser (19.11).
	Subject *CardView `json:"subject,omitempty"`
	// Ordering are the cards of an open order prompt, in their order
	// now; only for the chooser (19.16).
	Ordering []CardView `json:"ordering,omitempty"`
	// Options says what each option of a choose prompt points at, one
	// per Waiting.Options; only for whoever sees those options.
	Options []OptionView `json:"options,omitempty"`
	// Activating is the card whose mode or targets the chooser picks
	// now, so a client can aim from it (15.34, T-13); only for them.
	Activating *ObjectID `json:"activating,omitempty"`
	// Modes are every "choose one-" option of the ability whose mode the
	// chooser picks, in card order, so a client greys the ones with no
	// valid target (15.58); only for the chooser.
	Modes []ModeView `json:"modes,omitempty"`
	// Passed lists who passed in a row in the open priority window,
	// first passer first; Responding lists who may still respond, the
	// waiting player first (V-11). Both are empty outside a window.
	Passed     []PlayerID `json:"passed,omitempty"`
	Responding []PlayerID `json:"responding,omitempty"`
	// Attack is the active player's attack while it lasts; Buying is a
	// declared purchase. Both are public, so every seat can say what the
	// active player does (15.30, V-21).
	Attack *AttackView `json:"attack,omitempty"`
	Buying bool        `json:"buying,omitempty"`
	// RandomAttack: the active player owes an attack on a random
	// monster a card names (Pilfering Krampus, Q-31, R-KRAMPUS-13); the
	// turn can't end before it. Public, as the turn's other duties
	// (18.35, ADR 037 item 7).
	RandomAttack bool `json:"random_attack,omitempty"`
	// Owed is the attack the active player must still make this turn, as
	// the engine enforces it (37.26, ADR 006). It is public. None when
	// the turn holds no duty; empty when it holds one that can't be met
	// now: a guarded boss, no attack left ("if able", R-ABIL-12).
	Owed *OwedView `json:"owed,omitempty"`
	// FirstRoll is the first-player roll before turn 1: who still rolls
	// and this round's dice so far. It is public (GS-06, 15.43).
	FirstRoll *FirstRoll `json:"first_roll,omitempty"`
	// Challenge is the co-op challenge being played; nil in a regular
	// game. It is public (ADR 028, Decision 9).
	Challenge *ChallengeView `json:"challenge,omitempty"`
}

// ChallengeView is what every viewer sees of a challenge: its ID and
// difficulty, the timer, the rule card, the presents, and how it ended.
type ChallengeView struct {
	ID         string        `json:"id"`
	Difficulty string        `json:"difficulty"`
	Timer      int           `json:"timer"`
	Card       CardView      `json:"card"`
	Presents   []PresentView `json:"presents,omitempty"`
	Lost       bool          `json:"lost,omitempty"`
	Reason     Msg           `json:"reason,omitzero"`
}

// PresentView is a present: a face-down one shows its kind and
// counters, never its card (ADR 028, Decision 9). Destroyed went to the
// treasure discard; Flipped is face up (R-KRAMPUS-10). Card shows once
// it is face up either way; Player is who gained it, or NoPlayer. A
// gained present stays given after its item leaves play (19.302).
type PresentView struct {
	Kind      string   `json:"kind"`
	Counters  int      `json:"counters"`
	Destroyed bool     `json:"destroyed,omitempty"`
	Flipped   bool     `json:"flipped,omitempty"`
	Card      CardRef  `json:"card,omitempty"`
	Player    PlayerID `json:"player"`
}

// AttackView is an attack in progress: its target once chosen, and
// whether it was declared on the monster deck.
type AttackView struct {
	Target ObjectID `json:"target,omitempty"`
	Deck   bool     `json:"deck,omitempty"`
	// Odds are what the attacker's next roll needs, once aimed (15.94).
	Odds *OddsView `json:"odds,omitempty"`
	// Helpers roll after each attack roll; Share also gain its rewards
	// (R-ATK-21, Sibling Rivalry, 19.188).
	Helpers []PlayerID `json:"helpers,omitempty"`
	Share   []PlayerID `json:"share,omitempty"`
}

// OwedView is what the active player must attack this turn (R-ATK-03).
type OwedView struct {
	// Targets are the cards one attack must go to, any of them first:
	// monsters, characters, items or rooms.
	Targets []ObjectID `json:"targets,omitempty"`
	// Deck: the next attack must be on the monster deck.
	Deck bool `json:"deck,omitempty"`
	// Left is how many more attacks they must make, deck ones too.
	Left int `json:"left,omitempty"`
	// Random: one attack goes to a random monster (Q-31).
	Random bool `json:"random,omitempty"`
}

// OddsView is the attacker's next attack roll against the target
// (15.94): its DC, the die faces that hit once every roll change counts
// (R-DICE-06), and the ATK a hit deals, conditions such as "first
// attack roll" included. Sources are the roll changes ("roll",
// "attack_roll", next roll ones too) and the ATK ones ("atk"). A card's
// own combat changes (CombatMod) and helpers' rolls are not counted.
type OddsView struct {
	DC      int              `json:"dc"`
	Hits    []int            `json:"hits"`
	ATK     int              `json:"atk"`
	Sources []StatSourceView `json:"sources,omitempty"`
}

// OptionView is what one option of a choose prompt points at, so a
// client can let the player pick it on the table. An option with none
// of these set is plain text.
type OptionView struct {
	Object   ObjectID `json:"object,omitempty"` // a card on the table or in the chooser's hand
	Player   PlayerID `json:"player"`           // a player, when IsPlayer
	IsPlayer bool     `json:"is_player,omitempty"`
	Deck     bool     `json:"deck,omitempty"`     // the monster or treasure deck
	StackID  int      `json:"stack_id,omitempty"` // a stack item
	// Outcome is what the option leads to, when the engine can tell
	// (replacement order, 19.17).
	Outcome *OutcomeView `json:"outcome,omitempty"`
	// Price is what buying the option costs, in a purchase prompt; the
	// cents counter previews it while the option is hovered (20.11).
	Price *int `json:"price,omitempty"`
}

// OutcomeView is what an order of replacements gives (19.17).
// Actions are what then happens; Unused are the cards whose effect no
// longer applies; Again means the player orders the rest next.
type OutcomeView struct {
	Actions []OutcomeAction `json:"actions,omitempty"`
	Unused  []CardRef       `json:"unused,omitempty"`
	Again   bool            `json:"again,omitempty"`
	// Damage is the damage then taken (19.286).
	Damage *int `json:"damage,omitempty"`
	// AgainBy orders the rest, when that is not the chooser: another
	// player's gain (Equality, 37.26).
	AgainBy *PlayerID `json:"again_by,omitempty"`
	// Offers are the optional replacements on the way ("you may instead
	// …": Krampus's forgo, 37.26). The fields above take each of them;
	// Declined is what happens when each is declined.
	Offers   []OfferView  `json:"offers,omitempty"`
	Declined *OutcomeView `json:"declined,omitempty"`
}

// OfferView is an optional replacement an outcome meets: who is asked,
// and the answer that takes it, in words.
type OfferView struct {
	Player PlayerID `json:"player"`
	Take   Msg      `json:"take"`
}

// OutcomeAction is one action of an outcome: its kind, player, amount,
// and the card it acts on, if any (Bum-Bo! levels up).
type OutcomeAction struct {
	Kind   ActionKind `json:"kind"`
	Player PlayerID   `json:"player"`
	Amount int        `json:"amount"`
	Card   CardRef    `json:"card,omitempty"`
}

// sees reports whether the viewer may see player p's hand.
func (v Viewer) sees(p PlayerID) bool {
	return v.Kind == ViewJudge || (v.Kind == ViewPlayer && v.Player == p)
}

// showsHand reports whether v's view shows player q's hand: q's own
// and the judge's (sees), a hand revealed to everyone (Guppy's Eye), and
// every hand to a seat of a co-op challenge: partners see each other's
// hands (R-COOP-07, Q-42). ViewFor and Imagine both ask it (A-07).
func (g *Game) showsHand(v Viewer, q PlayerID) bool {
	return g.handShown(v, q, g.revealsHand(q))
}

// revealsHand reports whether player q's hand is revealed to everyone
// (Guppy's Eye).
func (g *Game) revealsHand(q PlayerID) bool { return g.bonus(StatRevealHand, q, 0) > 0 }

// handShown is showsHand with revealsHand(q) read already: ViewBase
// reads it once per player, not once per viewer (34.11).
func (g *Game) handShown(v Viewer, q PlayerID, revealed bool) bool {
	return v.sees(q) || revealed || (g.Challenge != nil && v.Kind == ViewPlayer)
}

// questionFor is the open question seat p answers or watches: p's own
// start-of-game choice while several are open (20.22), with own true,
// else the game's. ViewFor and Imagine both ask it.
func (g *Game) questionFor(p PlayerID) (w Prompt, ch *Choice, own bool) {
	if i := g.startIndex(p); i >= 0 {
		c := g.StartChoices[i]
		return g.startPrompt(i), &c, true
	}
	return g.Waiting, g.Choice, false
}

// View builds what a viewer sees. It is the only way state reaches
// clients (A-07): hidden hands, deck contents and order, and the RNG
// never leave the engine.
func (g *Game) View(v Viewer) GameView {
	return g.ViewFor(g.ViewBase(), v)
}

// ViewBase is the part of the view that every viewer sees alike. A room
// builds it once per step and adds each viewer's part with ViewFor, so
// the shared part is not built once per seat (18.17).
type ViewBase struct {
	view     GameView
	revealed []bool // revealsHand, by player
}

// ViewBase builds the part of the view that does not depend on the viewer.
func (g *Game) ViewBase() ViewBase {
	vs := g.viewStats()
	var revealed []bool
	out := GameView{Turn: g.Turn, Over: g.Over, Winners: g.Winners, Teams: slices.Clone(g.Teams), WinSouls: g.WinSouls, Stack: append([]StackItem(nil), g.Stack...)}
	for i := range out.Stack {
		out.Stack[i] = g.shown(out.Stack[i])
	}
	for _, pl := range g.Players {
		pv := PlayerView{
			ID: pl.ID, Character: g.playedView(vs, pl.Character), HP: g.PlayerHP(pl.ID), ATK: vs.atkGame().PlayerATK(pl.ID),
			Cents: pl.Cents, Souls: g.SoulValue(pl.ID), Dead: pl.Dead, HandSize: len(pl.Hand),
			LootPlays: g.lootPlaysFor(pl.ID),
		}
		if pl.ID == g.Turn.Active {
			pv.Attacks, pv.Purchases = g.attacksLeft(), g.purchasesLeft()
		}
		d := g.def(pl.Character)
		pv.PrintedHP, pv.PrintedATK, pv.Sources = d.HP, d.ATK, g.playerSources(vs, pl.ID)
		pv.Character.Souls = g.characterSouls(pl.Character)
		pv.Counters = slices.Clone(pl.Counters)
		for _, id := range pl.InPlay {
			cv := g.playedView(vs, id)
			cv.Souls = g.soulsOf(id)
			cv.ZeroSouls = cv.Souls == 0 && g.Object(id).Role == RoleSoul
			pv.InPlay = append(pv.InPlay, cv)
		}
		out.Players = append(out.Players, pv)
		revealed = append(revealed, g.revealsHand(pl.ID))
	}
	out.Shop = g.slotViews(vs, g.Shop)
	out.Monsters = g.slotViews(vs, g.Monsters)
	if len(g.Rooms) > 0 {
		out.Rooms = g.slotViews(vs, g.Rooms)
	}
	if len(g.Bosses) > 0 {
		out.Bosses = g.slotViews(vs, g.Bosses)
	}
	if len(g.Minions) > 0 {
		out.Minions = g.slotViews(vs, g.Minions)
	}
	for d := range deckCount {
		out.DeckSizes[d] = len(g.Decks[d])
		out.DiscardSizes[d] = len(g.Discards[d])
		if n := len(g.Discards[d]); n > 0 {
			top := g.cardView(vs, g.Discards[d][n-1]) // the last card is on top
			out.Discards[d] = &top
		}
	}
	for _, id := range g.BonusSouls {
		out.BonusSouls = append(out.BonusSouls, g.cardView(vs, id))
	}
	if g.Attack.Revealed != 0 {
		cv := g.cardView(vs, g.Attack.Revealed)
		out.Revealed = &cv
	}
	out.Waiting = g.Waiting
	out.Waiting.Roller = g.promptRoller()
	out.Passed, out.Responding = g.responders()
	if g.Attack.On {
		out.Attack = &AttackView{
			Target: g.Attack.Target, Deck: g.Attack.Deck, Odds: g.attackOdds(vs),
			Helpers: slices.Clone(g.Attack.Helpers), Share: slices.Clone(g.Attack.Share),
		}
	}
	out.Buying = g.Purchase.On
	if a := g.Turn.Active; !g.Over && a >= 0 && int(a) < len(g.Players) {
		out.RandomAttack = g.randomAttackDue(a)
		out.Owed = g.owedView(out.RandomAttack)
	}
	if fr := g.FirstRoll; fr != nil {
		out.FirstRoll = &FirstRoll{Round: fr.Round, Players: slices.Clone(fr.Players), Rolls: slices.Clone(fr.Rolls)}
	}
	if c := g.Challenge; c != nil {
		cv := &ChallengeView{ID: c.ID, Difficulty: c.Difficulty, Timer: c.Timer, Card: g.cardView(vs, c.Card), Lost: c.Lost, Reason: c.Reason}
		for _, pr := range c.Presents {
			pv := PresentView{Kind: pr.Kind, Destroyed: pr.Destroyed, Flipped: pr.Flipped, Player: NoPlayer}
			o := g.Object(pr.Object)
			if pr.Destroyed || pr.Flipped {
				pv.Card = o.Card // face up (R-KRAMPUS-08, R-KRAMPUS-10)
			} else {
				pv.Counters = o.CountersOf("")
			}
			// Given once its card left the outside zone, wherever the item
			// went since: who gained it, or who had it last (19.302).
			if pr.Flipped && o.Zone.Kind != ZoneOutside {
				pv.Player = o.Controller
			}
			cv.Presents = append(cv.Presents, pv)
		}
		out.Challenge = cv
	}
	return ViewBase{view: out, revealed: revealed}
}

// promptRoller is whose dice roll the open choice's dice options are
// for, or nil (19.301): the roll an ability's question targets (The
// Magician, Godhead), or the several dice of ChooseDie (R-DICE-11). A
// question with no roll yet (Crystal Ball, Red Candle) has none; the
// chooser's own dice show.
func (g *Game) promptRoller() *PlayerID {
	c := g.Choice
	if c == nil || g.Waiting.Kind != PromptChoose {
		return nil
	}
	stackID := 0
	switch {
	case c.Purpose == ChooseDie && len(c.Indexes) > 0:
		stackID = c.Indexes[0]
	case c.Purpose == ChooseAnswer && c.Ask != nil:
		for _, t := range c.Ask.Targets {
			if t.Kind == TargetDiceRoll {
				stackID = t.StackID
				break
			}
		}
	}
	if stackID == 0 {
		return nil
	}
	it, ok := g.StackItemByID(stackID)
	if !ok || it.Kind != StackRoll || it.Controller == NoPlayer {
		return nil
	}
	p := it.Controller
	return &p
}

// ViewFor adds what v sees to the shared part b, which ViewBase built in
// the same step. The hands, the treasure peek and the prompt's choices
// depend on the viewer.
func (g *Game) ViewFor(b ViewBase, v Viewer) GameView {
	out := b.view
	// Of several start-of-game choices open at once, a player sees their
	// own (20.22).
	w, choice := g.Waiting, g.Choice
	if v.Kind == ViewPlayer {
		var own bool
		if w, choice, own = g.questionFor(v.Player); own {
			out.Waiting = w
		}
	}
	out.Players = slices.Clone(b.view.Players)
	for i, pl := range g.Players {
		var revealed bool
		if len(b.revealed) == len(g.Players) {
			revealed = b.revealed[i]
		} else {
			revealed = g.revealsHand(pl.ID) // a base not from ViewBase
		}
		if g.handShown(v, pl.ID, revealed) {
			for _, id := range pl.Hand {
				out.Players[i].Hand = append(out.Players[i].Hand, g.cardView(nil, id))
			}
		}
		if v.sees(pl.ID) {
			if top := g.DeckTop(TreasureDeck, 1); len(top) > 0 && g.peeksTreasure(pl.ID) {
				cv := g.cardView(nil, top[0])
				out.Players[i].TreasureTop = &cv
			}
		}
	}
	if w.Kind == PromptChoose && !v.sees(w.Player) {
		// Options may name hidden cards (e.g. which loot card to discard).
		out.Waiting.Options = nil
	}
	if w.Kind == PromptChoose && v.sees(w.Player) {
		out.Options = g.optionViewsOf(choice, len(w.Options))
		out.Activating = g.activatingSource()
		out.Modes = g.modeViews()
		if choice != nil && choice.Subject != 0 {
			cv := g.cardView(nil, choice.Subject)
			out.Subject = &cv
		}
	}
	if g.Waiting.Kind == PromptOrder && v.sees(g.Waiting.Player) && g.Choice != nil {
		for _, id := range g.Choice.Objects {
			out.Ordering = append(out.Ordering, g.cardView(nil, id))
		}
	}
	return out
}

// responders splits the players of the open priority window into those
// who passed in a row and those still to answer, in turn order.
// Priority goes round once; the window closes when all passed
// (R-PRIO-05).
func (g *Game) responders() (passed, responding []PlayerID) {
	if g.Waiting.Kind != PromptPriority || !g.Priority.Open {
		return nil, nil
	}
	n := len(g.Players)
	p := g.Priority.Holder
	for range g.Priority.Passes {
		p = PlayerID((int(p) + n - 1) % n)
		passed = append([]PlayerID{p}, passed...)
	}
	p = g.Priority.Holder
	for range n - g.Priority.Passes {
		responding = append(responding, p)
		p = g.next(p)
	}
	return passed, responding
}

// activatingSource is the card whose mode or targets the open choice
// asks for, if a play or use asks it.
func (g *Game) activatingSource() *ObjectID {
	a := g.Activating
	if a == nil || g.Choice == nil || a.Player != g.Choice.Player {
		return nil
	}
	if p := g.Choice.Purpose; p != ChooseMode && p != ChooseTarget && p != ChooseCounters {
		return nil
	}
	src := a.Source
	return &src
}

// ModeView is one "choose one-" option: its words, and the prompt
// option that picks it, or -1 when it has no valid target now (15.58).
type ModeView struct {
	Text   string `json:"text"`
	Option int    `json:"option"`
}

// modeViews lists the modes of the open mode choice, in card order.
func (g *Game) modeViews() []ModeView {
	c, a := g.Choice, g.Activating
	if c == nil || a == nil || c.Purpose != ChooseMode {
		return nil
	}
	modes := g.ability(a.Ability).Modes
	out := make([]ModeView, len(modes))
	for i, m := range modes {
		out[i] = ModeView{Text: m.Text, Option: slices.Index(c.Indexes, i)}
	}
	return out
}

// optionViewsOf maps the n options of choice c to what they point at.
func (g *Game) optionViewsOf(c *Choice, n int) []OptionView {
	if c == nil {
		return nil
	}
	out := make([]OptionView, n)
	for i := range out {
		out[i].Player = NoPlayer
	}
	set := func(i int, f func(o *OptionView)) {
		if i < len(out) {
			f(&out[i])
		}
	}
	switch c.Purpose {
	case ChooseAttackTarget, ChoosePurchase, ChoosePenaltyItem, ChoosePenaltyLoot, ChooseStartingItem, ChooseLowest, ChooseRecharge, ChooseRedirect:
		for i, id := range c.Objects {
			set(i, func(o *OptionView) {
				o.Object = id
				if p, ok := g.characterOf(id); ok && c.Purpose == ChooseAttackTarget {
					o.Player, o.IsPlayer = p, true // attacking a player (R-ATK-20)
				}
				if c.Purpose == ChoosePurchase {
					o.Price = new(g.priceOf(id, false))
				}
			})
		}
		if c.Deck {
			set(len(c.Objects), func(o *OptionView) {
				o.Deck = true
				if c.Purpose == ChoosePurchase {
					o.Price = new(g.priceOf(0, true))
				}
			})
		}
	case ChooseTarget:
		for i, t := range c.Targets {
			set(i, func(o *OptionView) { *o = targetView(t) })
		}
	case ChooseMonsterSlot:
		for i, s := range c.Slots {
			if top, ok := g.Monsters[s].TopOf(); ok {
				set(i, func(o *OptionView) { o.Object = top })
			}
		}
	case ChooseRoom:
		for i, id := range c.Objects {
			set(i, func(o *OptionView) { o.Object = id })
		}
	case ChooseCursed, ChoosePassCurse:
		for i, p := range c.Slots {
			set(i, func(o *OptionView) { o.Player, o.IsPlayer = PlayerID(p), true })
		}
	case ChooseReplacement:
		for i, r := range c.Replacements {
			set(i, func(o *OptionView) { o.Object, o.Outcome = r.Object, g.outcomeView(c, i) })
		}
	case ChooseDamageOrder:
		for i, s := range c.Steps {
			set(i, func(o *OptionView) { o.Object, o.Outcome = s.Object, g.outcomeView(c, i) })
		}
	case ChooseTriggerOrder, ChooseMode, ChooseAnswer, ChooseCopyAbility, ChooseDie, ChooseOrder, ChooseMayReplace, ChooseGift, ChooseCounters:
		// Text options.
	}
	return out
}

// outcomeView is the preview of option i of a replacement choice. What
// a player may decline on the way, and who orders next, are worked out
// here: the state keeps only Previews.
func (g *Game) outcomeView(c *Choice, i int) *OutcomeView {
	if i >= len(c.Previews) {
		return nil
	}
	out := g.previewView(c.Previews[i])
	if c.Purpose != ChooseReplacement || len(g.Queue) == 0 {
		return out
	}
	kept := g.previewOrder(c.Replacements[i], c.Replacements, true)
	last := out
	if len(kept.offers) > 0 {
		out.Offers, out.Declined = kept.offers, g.previewView(kept.ReplacementPreview)
		last = out.Declined
	}
	if kept.Again && kept.next != c.Player {
		last.AgainBy = &kept.next
	}
	return out
}

// previewView is a preview as the chooser sees it.
func (g *Game) previewView(p ReplacementPreview) *OutcomeView {
	out := &OutcomeView{Again: p.Again, Damage: p.Damage}
	for _, a := range p.Actions {
		oa := OutcomeAction{Kind: a.Kind, Player: a.Player, Amount: a.Amount}
		if a.Object != 0 {
			oa.Card = g.CardOf(a.Object)
		}
		out.Actions = append(out.Actions, oa)
	}
	for _, r := range p.Unused {
		out.Unused = append(out.Unused, g.CardOf(r.Object))
	}
	return out
}

// targetView is what a chosen target points at on the table.
func targetView(t Chosen) OptionView {
	o := OptionView{Player: NoPlayer}
	switch t.Kind {
	case TargetPlayer, TargetOtherPlayer:
		o.Player, o.IsPlayer = t.Player, true
	case TargetDiceRoll, TargetStackAbility, TargetStackTrigger:
		o.StackID = t.StackID
	case TargetMonster, TargetMonsterOrPlayer, TargetItem, TargetCurse, TargetYourItem,
		TargetYourHandCard, TargetItemOrSoul:
		o.Object = t.Object
	}
	return o
}

// cardView is the public view of object id. vs is the stats of the
// ViewBase that asks, or nil: then a monster's are listed for it.
func (g *Game) cardView(vs *viewStats, id ObjectID) CardView {
	o := g.Object(id)
	cv := CardView{
		ID: id, Card: g.faceUp(id), Role: o.Role, Charged: o.Charged, Damage: o.Damage(),
		Counters: append([]Counter(nil), o.Counters()...),
	}
	cv.Flipped = cv.Card != o.Card
	cv.Copy = g.copyOf(id)
	if cv.Copy != "" && cv.Copy == o.Gained() {
		for _, gn := range o.MoreGained() {
			cv.MoreCopies = append(cv.MoreCopies, gn.Card)
		}
	}
	for _, u := range o.Under() {
		cv.Under = append(cv.Under, g.Object(u).Card)
	}
	if d := g.def(id); d.Dice != nil {
		cv.Dice = d.Dice(g, id)
	}
	if o.Role == RoleMonster {
		d := g.def(id)
		cv.Stats = &MonsterStats{
			HP: g.HP(id), DC: g.Evasion(id), ATK: g.MonsterATK(id),
			// The printed dice clamp as Evasion does, so only a bonus
			// marks it as changed.
			PrintedHP: d.HP, PrintedDC: min(max(d.DC, 1), 6), PrintedATK: d.ATK,
			Sources: g.monsterSources(vs, id),
		}
		if g.RewardsChanged(id) {
			cv.Stats.Rewards = g.rewardViews(id)
		}
	}
	return cv
}

// playedView is the view of a character or an item in play: a card
// view with the words of its abilities, when it has two or more to
// pick from (C-05).
func (g *Game) playedView(vs *viewStats, id ObjectID) CardView {
	cv := g.cardView(vs, id)
	refs := g.AbilitiesOf(id)
	texts := make([]string, len(refs))
	activated := 0
	for i, ref := range refs {
		d, ok := g.cards.find(ref.Card)
		if !ok || ref.Index < 0 || ref.Index >= len(d.Abilities) {
			continue
		}
		if a := d.Abilities[ref.Index]; a.Kind == Activated {
			texts[i] = a.Text
			activated++
		}
	}
	if activated > 1 {
		cv.Abilities = texts
	}
	return cv
}

func (g *Game) slotViews(vs *viewStats, slots []Slot) []SlotView {
	out := make([]SlotView, len(slots))
	for i, s := range slots {
		for j, id := range s.Cards {
			cv := g.cardView(vs, id)
			if j == len(s.Cards)-1 {
				out[i].Top = &cv
			} else {
				out[i].Covered = append(out[i].Covered, cv) // covered cards are public (R-ZONE-12)
			}
		}
	}
	return out
}

// FilterEvents returns the events a viewer may see; a private event (such
// as a looted card) shows its card only to its player and judges.
func FilterEvents(events []Event, v Viewer) []Event {
	out := make([]Event, 0, len(events))
	for _, e := range events {
		if e.Private && !v.sees(e.Player) && !slices.ContainsFunc(e.SeenBy, v.sees) {
			e.Card, e.Object, e.Deck = "", 0, nil
		}
		out = append(out, e)
	}
	return out
}

// peeksTreasure: it is p's turn and p controls a card that lets them
// look at the top treasure card.
func (g *Game) peeksTreasure(p PlayerID) bool {
	if g.Turn.Active != p {
		return false
	}
	for _, id := range g.Players[p].InPlay {
		if g.Object(id).Role == RoleItem && g.def(id).PeeksTreasure {
			return true
		}
	}
	return false
}

// shown is a stack item with its display fields filled: the used
// ability's words and the cards of its source and target (S-07, 15.22).
func (g *Game) shown(it StackItem) StackItem {
	it.Text = g.usedText(it)
	it.SourceCard = g.publicCard(it.Source)
	if !it.Target.IsPlayer {
		it.TargetCard = g.publicCard(it.Target.Object)
	}
	if it.Kind == StackRoll && it.Controller != NoPlayer && it.Roll > 0 {
		// A thrown roll: what will change it as it resolves (15.94).
		parts := g.rollParts(it.Controller, it.Attack)
		it.Sources = g.sourceViews(parts)
		if final := g.rollResult(it.Roll, sumParts(parts)); final != it.Roll {
			it.Final = final
		}
	}
	return it
}

// publicCard is the card of an object anyone may see, or "".
func (g *Game) publicCard(id ObjectID) CardRef {
	if id <= 0 || int(id) >= len(g.Objects) {
		return ""
	}
	o := g.Object(id)
	if o.Zone.Kind == ZoneDeck || o.Zone.Kind == ZoneHand {
		return ""
	}
	return g.faceUp(id)
}

// faceUp is the printed face of an object a player sees: its card's
// back when flipped (ADR 023), else its own card. Unlike CardOf it
// ignores copies, which show their own card.
func (g *Game) faceUp(id ObjectID) CardRef {
	o := g.Object(id)
	if o.Flipped {
		if d, ok := g.cards.find(o.Card); ok && d.Back != "" {
			return d.Back
		}
	}
	return o.Card
}

// copyOf is the card whose abilities an object uses by copying them: an
// ability on the stack from it that is not its own (Placebo), else the
// card it copies (CopyOf), else the card it gained abilities from
// (Gained, Glitch). Empty when it uses its own abilities (19.106).
func (g *Game) copyOf(id ObjectID) CardRef {
	own := g.Object(id).Card
	for _, s := range g.Stack {
		if s.Kind == StackAbility && s.Source == id && s.Ability.Card != own {
			return s.Ability.Card
		}
	}
	o := g.Object(id)
	if o.CopyOf() != "" {
		return o.CopyOf()
	}
	return o.Gained()
}

// usedText is the words of the ability a stack item uses: the chosen
// mode's when it has one, else the whole ability's (S-07). Rolls say
// only what the item does (15.22): the item that rolls says the words up
// to the roll, its result trigger only the line for its result. The card
// shows every result: its image, or its text without images.
func (g *Game) usedText(it StackItem) string {
	d, ok := g.cards.find(it.Ability.Card)
	if !ok || it.Ability.Index < 0 || it.Ability.Index >= len(d.Abilities) {
		return ""
	}
	a := d.Abilities[it.Ability.Index]
	text := a.Text
	if it.Mode >= 0 && it.Mode < len(a.Modes) && a.Modes[it.Mode].Text != "" {
		text = a.Modes[it.Mode].Text
	}
	if it.RollResult > 0 {
		return rollResultText(text, it.RollResult)
	}
	return rollStartText(text)
}

// rollWord is where a roll starts in an ability's words: "roll-" or
// "rolls-"; rollHead is one result line's head: "1:", "1-2:", "1 or 6:".
var (
	rollWord = regexp.MustCompile(`(?i)\brolls?-`)
	rollHead = regexp.MustCompile(`(\d)(?:-(\d)| or (\d))?:\s`)
)

// rollStartText is what an ability does before its roll's result: the
// words up to the roll. "Roll- 1: Gain 1¢. 2: …" says "Roll." (15.22).
func rollStartText(text string) string {
	m := rollWord.FindStringIndex(text)
	if m == nil {
		return text
	}
	return text[:m[1]-1] + "."
}

// rollResultText is the line of an ability's words for one roll result:
// "1: Each player gains 1¢." A roll without a table keeps the words
// after the roll; a result with no line says it did nothing. The client
// finds these lines in the card's text in its language, and knows the
// "Nothing happens." words by heart (frontend/src/words.ts, 29.11).
func rollResultText(text string, result int) string {
	m := rollWord.FindStringIndex(text)
	if m == nil {
		return text
	}
	rest := strings.TrimSpace(text[m[1]:])
	heads := rollHead.FindAllStringSubmatchIndex(rest, -1)
	// A head starts the words or follows the end of a line.
	heads = slices.DeleteFunc(heads, func(h []int) bool {
		return h[0] > 0 && !strings.HasSuffix(strings.TrimSpace(rest[:h[0]]), ".")
	})
	if len(heads) == 0 {
		return rest
	}
	for i, h := range heads {
		lo := digit(rest[h[2]:h[3]])
		hi, or := lo, -1
		if h[4] >= 0 {
			hi = digit(rest[h[4]:h[5]])
		}
		if h[6] >= 0 {
			or = digit(rest[h[6]:h[7]])
		}
		if (result >= lo && result <= hi) || result == or {
			end := len(rest)
			if i+1 < len(heads) {
				end = heads[i+1][0]
			}
			return strings.TrimSpace(rest[h[0]:end])
		}
	}
	return fmt.Sprintf("%d: Nothing happens.", result)
}

// digit is a one-digit number; rollHead matches only those.
func digit(s string) int {
	return int(s[0] - '0')
}

// statKeys name the stats a client shows sources for (V-41, ADR 037):
// every player stat but StatUsed, and the monster stats.
var statKeys = [numStats]string{
	StatPlayerHP: "hp", StatPlayerATK: "atk", StatMonsterHP: "hp", StatMonsterDC: "dc", StatMonsterATK: "atk",
	StatRoll: "roll", StatAttackRoll: "attack_roll", StatNextAttackRoll: "attack_roll", StatAttackedDC: "attacked_dc",
	StatDamageTaken: "damage_taken",
	// 18.30: every other player stat.
	StatShopPrice: "shop_price", StatLootPlays: "loot_plays", StatAttacks: "attacks", StatPurchases: "purchases",
	StatLootStep: "loot_step", StatLockOthers: "lock_others", StatLootDouble: "loot_double", StatDeathWard: "death_ward",
	StatRechargeLimit: "recharge_limit", StatHandCap: "hand_cap", StatLockTurn: "lock_turn",
	StatNoCharRecharge: "no_char_recharge", StatRevealHand: "reveal_hand", StatChooseAttack: "choose_attack",
	StatNoForcedLoss: "no_forced_loss", StatPaidDiscount: "paid_discount", StatNoSouls: "no_souls",
	StatPenaltyItemTo: "penalty_item_to", StatPlayerAttackDC: "player_attack_dc", StatOneAbility: "one_ability",
	StatOneLoot: "one_loot", StatAttackTax: "attack_tax",
}

// Shield keys: a shield on a player is an effect too (ADR 037 item 1.8).
const (
	shieldKey    = "shield"     // prevents Amount of the next damage; no amount: all of it
	shieldCapKey = "shield_cap" // the next damage is at most Amount
)

// notPlayerStats are the stats playerSources does not read by the
// stat loop: the monster stats, engine bookkeeping (StatUsed), effects
// on one object (StatEternal, ADR 037 item 1.7), game-wide effects
// (rewards doubled and a roll of 2 or 3 becomes 1 go out by
// hiddenViews; two dice lies on the table), and the stats it reads its
// own way (HP, ATK, the next attack roll, the DC when attacked).
var notPlayerStats = statSet(
	StatMonsterHP, StatMonsterDC, StatMonsterATK, StatUsed, StatEternal,
	StatDoubleRewards, StatRollToOne, StatTwoDiceLeftChooses,
	StatPlayerHP, StatPlayerATK, StatNextAttackRoll, StatPlayerAttackDC,
)

// flagStats are on or off: a source sends amount 1 (ADR 037 item 1.4).
var flagStats = statSet(
	StatLockOthers, StatLootDouble, StatDeathWard, StatRechargeLimit, StatLockTurn,
	StatNoCharRecharge, StatRevealHand, StatChooseAttack, StatNoForcedLoss,
	StatNoSouls, StatPenaltyItemTo, StatOneAbility, StatOneLoot,
)

var lastsKeys = [...]string{
	LastsInPlay: "in_play", LastsTurn: "turn", LastsNextRoll: "next_roll",
	LastsNextTurn: "next_turn", LastsNextLoot: "next_loot",
}

// playerSources lists every effect on a player now (ADR 037 item 1):
// each player stat's parts, the DC others attack them at, the next
// attack roll's boosts, then the shields on them.
func (g *Game) playerSources(vs *viewStats, p PlayerID) []StatSourceView {
	parts := g.partsOf(vs.statics, StatPlayerHP, p, 0)
	parts = append(parts, vs.atkGame().partsOf(vs.statics, StatPlayerATK, p, 0)...)
	for s := range numStats {
		if notPlayerStats[s] {
			continue
		}
		for _, pt := range g.partsOf(vs.statics, s, p, 0) {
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

// shieldViews are the shields on player p, one per shield; they last
// till end of turn (R-MECH-46, ADR 037 item 1.8).
func (g *Game) shieldViews(p PlayerID) []StatSourceView {
	var out []StatSourceView
	for _, s := range g.Shields {
		if !s.Target.IsPlayer || s.Target.Player != p {
			continue
		}
		sv := StatSourceView{Stat: shieldKey, Amount: s.Amount, Lasts: lastsKeys[LastsTurn]}
		if s.Cap > 0 {
			sv.Stat, sv.Amount = shieldCapKey, s.Cap
		}
		if card := g.publicCard(s.Source); card != "" {
			sv.Source, sv.Card = s.Source, card
		}
		out = append(out, sv)
	}
	return out
}

// viewStats is what one ViewBase reads stats from (34.11). The statics
// in play are listed once (EV-40); the game with the next attack roll
// made is copied once, when first needed (EV-42). Both stay right only
// while the game does not change: a view never changes it.
type viewStats struct {
	g       *Game
	statics []hpStatic // staticsInPlay
	next    *Game      // nextRollGame, once made
}

// viewStats lists the statics in play for one view.
func (g *Game) viewStats() *viewStats {
	return &viewStats{g: g, statics: g.staticsInPlay(nil)}
}

// nextRollGame is a shallow copy of the game with the active player's
// next attack roll made. The copy has the same cards in play, so the
// statics listed stay its statics.
func (vs *viewStats) nextRollGame() *Game {
	if vs.next == nil {
		next := *vs.g
		next.Turn.AttackRolls++
		next.Attack.On = true
		vs.next = &next
	}
	return vs.next
}

// atkGame is the game the shown ATK reads (19.67). While the active
// player's combat damage is on the stack it is the game itself: the ATK
// of that roll. Otherwise it is nextRollGame, so "first attack roll"
// ATK shows ahead of that roll and goes once its damage is dealt or it
// missed.
func (vs *viewStats) atkGame() *Game {
	g := vs.g
	for _, it := range g.Stack {
		if it.Kind == StackDamage && it.Attack && it.Controller == g.Turn.Active {
			return g
		}
	}
	return vs.nextRollGame()
}

// monsterSources lists what changes a monster's stats now: its DC also
// counts the attacker's "monsters you attack" changes, as Evasion does.
func (g *Game) monsterSources(vs *viewStats, id ObjectID) []StatSourceView {
	if vs == nil {
		vs = g.viewStats()
	}
	var parts []Part
	for _, s := range [...]Stat{StatMonsterHP, StatMonsterDC, StatMonsterATK} {
		parts = append(parts, g.partsOf(vs.statics, s, NoPlayer, id)...)
	}
	if g.Attack.On && g.Attack.Target == id {
		for _, pt := range g.partsOf(vs.statics, StatAttackedDC, g.Turn.Active, 0) {
			pt.Stat = StatMonsterDC
			parts = append(parts, pt)
		}
	}
	return g.sourceViews(parts)
}

// sourceViews turns parts into views; a hidden source shows no card.
func (g *Game) sourceViews(parts []Part) []StatSourceView {
	var out []StatSourceView
	for _, pt := range parts {
		if pt.Amount == 0 {
			continue
		}
		sv := StatSourceView{Stat: statKeys[pt.Stat], Amount: pt.Amount, Lasts: lastsKeys[pt.Lasts]}
		if pt.When != (Key{}) {
			sv.When = pt.When.Msg()
		}
		if card := g.publicCard(pt.Source); card != "" {
			sv.Source, sv.Card = pt.Source, card
		}
		out = append(out, sv)
	}
	return out
}

// attackOdds are the active player's next attack roll against the
// attack's target, once aimed at a card in play (15.94).
func (g *Game) attackOdds(vs *viewStats) *OddsView {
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
		if g.rollResult(d, bonus) >= dc { // the hit check (R-ATK-12)
			hits = append(hits, d)
		}
	}
	// The ATK if this roll hits: the roll counts as made, so "your first
	// attack roll" changes apply (Champion Belt, 15.54). The attack is
	// on, so nextRollGame differs from the game in the roll alone.
	next := vs.nextRollGame()
	parts = append(parts, next.partsOf(vs.statics, StatPlayerATK, p, 0)...)
	return &OddsView{DC: dc, Hits: hits, ATK: next.PlayerATK(p), Sources: g.sourceViews(parts)}
}

// sumParts adds up the parts' amounts.
func sumParts(parts []Part) int {
	n := 0
	for _, pt := range parts {
		n += pt.Amount
	}
	return n
}

// Hidden effect keys: effects that are no stat parts and whose card does
// not show them (ADR 037 items 3.17, 3.18).
const (
	skipTurnKey      = "skip_turn"      // skips their next Amount turns
	extraTurnKey     = "extra_turn"     // takes another turn after this one
	copyNextLootKey  = "copy_next_loot" // the next loot they play this turn is copied
	lingeringKey     = "lingering"      // a lingering ability (Linger)
	doubleRewardsKey = "double_rewards" // game-wide: rewards are doubled
	rollToOneKey     = "roll_to_one"    // game-wide: a roll of 2 or 3 becomes 1
	compostKey       = "compost"        // game-wide: the next loot comes from the discard
	manyDiceKey      = "many_dice"      // game-wide: the next roll is Amount dice
	// nextAttackHelperKey: they roll after each attack roll of the active
	// player's next attack this turn, or the open one, and share its
	// rewards (Sibling Rivalry, 18.38).
	nextAttackHelperKey = "next_attack_helper"
)

// gameWideBoosts are the boosts for every player that hiddenViews sends;
// a static one lies on the table (Blessing of the Sack, Cursed Lil Haunt).
var gameWideBoosts = map[Stat]string{StatDoubleRewards: doubleRewardsKey, StatRollToOne: rollToOneKey}

// hiddenViews are the hidden effects on player p that are no stat parts
// (ADR 037 items 3.17, 3.18). A game-wide one goes to the player who
// made it, the controller of its card or ability, with Everyone set.
func (g *Game) hiddenViews(p PlayerID) []StatSourceView {
	var out []StatSourceView
	add := func(key string, source ObjectID, amount int, lasts Lasting, every bool) {
		sv := StatSourceView{Stat: key, Amount: amount, Lasts: lastsKeys[lasts], Everyone: every}
		if card := g.publicCard(source); card != "" {
			sv.Source, sv.Card = source, card
		}
		out = append(out, sv)
	}
	pl := g.Players[p]
	// Skips oldest first; one view per run of one source. A state from
	// before 18.36 has fewer sources: its first skips have none.
	srcs := slices.Concat(make([]ObjectID, max(pl.SkipTurns-len(pl.SkipSources), 0)), pl.SkipSources)
	for i := 0; i < pl.SkipTurns; {
		n := 1
		for i+n < pl.SkipTurns && srcs[i+n] == srcs[i] {
			n++
		}
		add(skipTurnKey, srcs[i], n, LastsNextTurn, false)
		i += n
	}
	if g.ExtraTurn && g.Turn.Active == p {
		add(extraTurnKey, g.ExtraTurnSource, 1+g.ExtraTurnsMore, LastsTurn, false) // Q-59
	}
	if pl.CopyNextLoot {
		add(copyNextLootKey, pl.CopySource, 1, LastsTurn, false)
	}
	// Sibling Rivalry's chosen player, till that attack ends: then the
	// attack's Share is cleared. Other helpers come from a monster on the
	// table (Gus, Sisters Vis, Ultra Greed) and share no rewards.
	if slices.Contains(g.Turn.NextHelpers, p) || slices.Contains(g.Attack.Share, p) {
		add(nextAttackHelperKey, pl.HelpSource, 1, LastsTurn, false)
	}
	for _, l := range g.Lingering {
		if on := g.ability(l.Ability).ShownOn; on != nil {
			if q, every := on(g, l); q == p {
				add(lingeringKey, l.Source, 1, LastsTurn, every)
			}
		}
	}
	for _, b := range g.Boosts {
		if key := gameWideBoosts[b.Stat]; key != "" && b.Object == 0 && b.Player == NoPlayer && g.madeBy(b.Source) == p {
			add(key, b.Source, 1, LastsTurn, true)
			if b.Stat == StatRollToOne {
				from, also, to := g.rollToOne(b.Source)
				out[len(out)-1].Numbers = []int{from, also, to}
			}
		}
	}
	if g.Compost && g.madeBy(g.CompostSource) == p {
		add(compostKey, g.CompostSource, 1, LastsNextLoot, true)
	}
	for _, md := range g.ManyDice {
		if md.StackID == 0 && md.Chooser == p { // not yet bound to a roll
			add(manyDiceKey, md.Source, md.Dice, LastsNextRoll, true)
		}
	}
	return out
}

// madeBy is the player who made a game-wide effect: the controller of
// its source, which a card that left play keeps; the active player when
// the source is unknown (ADR 037 item 3.18).
func (g *Game) madeBy(source ObjectID) PlayerID {
	if source <= 0 || int(source) >= len(g.Objects) || g.Object(source).Controller == NoPlayer {
		return g.Turn.Active
	}
	return g.Object(source).Controller
}
