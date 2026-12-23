package rulesengine

// Version is the rules engine version.
// Bump it with every change to rules behavior; see docs/roadmap/08-first-release.md.
// TestGolden in cards enforces it (ADR 048, Decision 6): changed game
// checksums at the same Version fail. After the bump,
// GOLDEN=update go test -run TestGolden ./cards/ rewrites its file.
const Version = "0.5.20"

// StateMeaning numbers what the saved state's fields mean (N-20). Raise
// it when a field keeps its JSON name and type but means something new:
// Resume cannot see that, and games kept over a server restart from
// before the change then end instead of going on wrong.
// 2: prompts, stack labels and reasons are messages, not English (16.4).
// 3: a saved state holds no nested ask; a save made while one waits
// keeps the last clean state and the steps to replay after it (19.177).
// A state from before may hold one that loads as the wrong question.
// 4: Bum-Bo!'s levels are level counters, not general ones (19.270).
// 5: chain and a nested-ask save's sum are binary hashes (34.15, ADR 050).
// 6: an object's rare fields hash behind a presence byte (34.15, ADR 050).
const StateMeaning = 6
