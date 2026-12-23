package rulesengine

// Version is the rules engine version.
// Bump it with every change to rules behavior; see docs/roadmap/08-first-release.md.
// TestGolden in cards enforces it (ADR 048, Decision 6): changed game
// checksums at the same Version fail. After the bump,
// GOLDEN=update go test -run TestGolden ./cards/ rewrites its file.
const Version = "0.5.16"

// StateMeaning numbers what the saved state's fields mean (N-20). Raise
// it when a field keeps its JSON name and type but means something new:
// Resume cannot see that, and games kept over a server restart from
// before the change then end instead of going on wrong.
// 2: prompts, stack labels and reasons are messages, not English (16.4).
// 3: a saved state holds no nested ask; a save made while one waits
// keeps the last clean state and the steps to replay after it (19.177).
// A state from before may hold one that loads as the wrong question.
// 4: Bum-Bo!'s levels are level counters, not general ones (19.270).
const StateMeaning = 4

// throwVersion is the first engine version where every roll waits for
// its roller's throw, the first-player roll too (15.43, ADR 014). Older
// records cannot replay.
const throwVersion = "0.3.0"

// msgVersion is the first engine version whose state holds messages
// (key and values) instead of English text (16.4, ADR 021). Older
// records' checksums differ: they cannot replay.
const msgVersion = "0.4.0"

// chainVersion is the first engine version whose step checksums are a
// hash chain over the history, with the whole state checked every
// anchorEvery steps (RP-12). Older records' checksums cover the whole
// state at every step: they cannot replay.
const chainVersion = "0.5.0"

// orderVersion is the first engine version where a dead monster's slot
// refills after its roll rewards (19.104) and a roll's throw waits for
// the triggers already waiting (19.105). Older records' checksums differ:
// they cannot replay.
const orderVersion = "0.4.2"

// horsemanVersion is the first engine version where prevention does not
// heal: Headless Horseman's death prevention leaves it at 0 HP (19.110).
// Older records' checksums differ: they cannot replay.
const horsemanVersion = "0.5.1"

// startVersion is the first engine version where the first-player roll
// starts only after the start-of-game choices (19.142), and several
// such choices are open at the same time (20.22). Older records' checksums
// differ: they cannot replay.
const startVersion = "0.5.2"

// eventVersion is the first engine version where every state change has
// its event (22.3): a done event card's discard, a deck refill, a
// recharge before its choice, a card's deactivation, and every shuffle.
// 22.10 adds a card's ¢ change (Greed!, Auction Gavel) and the old
// holder of a stolen item or passed curse; 0.5.4 is not released yet.
// Older records' checksums differ: they cannot replay.
const eventVersion = "0.5.4"

// deckVersion is the first engine version where a deck's cards changing
// places out of sight send deck_order, a look tells where the card lies
// (looked_at's deck), and setup and refills send only shuffled (ADR 033,
// Decision 19; 19.212). Older records' checksums differ: they cannot
// replay.
const deckVersion = "0.5.5"
