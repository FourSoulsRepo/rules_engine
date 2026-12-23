# Benchmarks

The benchmarks measure the engine work a game server does, so a performance change can be compared with what came before it. The target is a small server: one CPU and 1 GB of memory. The code is `cards/bench_test.go`; the heap check is `cards/heap_test.go`.

## Running them

```sh
mise run bench                          # every benchmark, once
BENCH=ServerEngine COUNT=6 mise run bench  # one benchmark, six runs
```

The task runs `go test -run '^$' -bench "$BENCH" -benchmem -cpu=1 -count="$COUNT" ./cards/` with `GOMAXPROCS=1`, like a one-CPU container. It logs its wall time in `.cache/timings/runs.tsv`. The normal `go test` and `mise run check` run no benchmark.

To compare two versions, run each with `COUNT=6` or more, back to back on a quiet machine, and compare the outputs with `benchstat` (`golang.org/x/perf/cmd/benchstat`, not a tool of this repo). A laptop's timings change with its load; compare runs made one after the other, never with an old table.

## The games

Six seeded random games with every real set: 2, 3 and 4 players, rooms on in every other game, bonus souls on. Each is played up to 2,000 steps by `pick`, with the engine's own RNG choosing (as `TestGolden` does), so every machine plays the same games. They are recorded once per run; the benchmarks then replay the recorded intents.

The sample states are every 25th state of those games: 442 states, from the setup to step 2,000.

## What each one measures

Each op is one pass over all the games or all the states. Besides Go's own per-op numbers, each reports its cost per unit: `ns/step`, `allocs/step` and `B/step` (or `/state`, `/game`, `/call`).

| Benchmark | Unit | What |
|-----------|------|------|
| `BenchmarkServerEngine` | step | The engine part of one server action: `Step`, one `ViewBase`, the judge view for the record, then per seat `Allowed`, `BlockedTurn`, `ViewFor`, `Aims` and `FilterEvents`. No JSON. |
| `BenchmarkStep` | step | `Step` alone: `Apply` plus the step hash. |
| `BenchmarkApply` | step | `Apply` alone, as a bot's playout uses it. |
| `BenchmarkNewGame` | game | Setting up each of the six games. |
| `BenchmarkViewBase` | state | The shared part of every view. |
| `BenchmarkViewAllSeats` | state | One `ViewBase` and every seat's `ViewFor`. |
| `BenchmarkAllowed` | state | Every seat's `Allowed`. |
| `BenchmarkBlockedTurn` | state | Every seat's `BlockedTurn`. |
| `BenchmarkChecksum` | state | `Checksum`. |
| `BenchmarkSave` | state | `Save` of a fresh clone: `Save` resets the save tracking, so a second save of the same game would be cheaper. |
| `BenchmarkLoad` | state | `Load` of each state's save. |
| `BenchmarkReplayFrom` | step | A rollback: the longest game (2,000 steps) replayed from the state after its setup. |
| `BenchmarkGrowth` | call | `Clone`, `Save`, `ViewBase` and `Checksum` of one 4-player game at step 0, 1,000 and 4,000. `Save` also reports the save's size, `save-B`. |
| `BenchmarkClone` | op | `Clone` of one 4-player game after 300 steps (`clone_test.go`). |
| `BenchmarkImagine` | op | One seat's imagined world after 300 and 3,000 steps (`imagine_test.go`). |

`BenchmarkServerEngine` builds `ViewBase` once per action. The server built it twice until review finding EV-41 (step 34.11), so before that fix its real cost was about one `ViewBase` higher.

## Heap per game

`TestHeapPerGame` (EV-55) runs with the normal tests, in about half a second; `-short` skips it. It plays eight 4-player games with every set, rooms and bonus souls, 2,000 steps each, keeps them all alive and reads the live heap after a full collection. The average per game must stay under 2 MB. At the first run it was 709 KB for a fresh game and 1,025 KB after 2,000 steps, the same on every run.

## Baseline

Measured on 2026-12-23 at engine `Version` 0.5.16 (commit 4cc21ff), before any fix of step 34's performance findings.

* Machine: Apple M4, 10 cores, 16 GB, macOS (darwin/arm64).
* Go 1.27.3; `GOMAXPROCS=1`, `-cpu=1`, one run (`COUNT=1`).
* Other agents loaded the CPU during the run: the load average was about 5.5. Read the numbers as a rough level; a small VPS core is likely 2 to 4 times slower.

| Benchmark | ns per unit | allocs per unit | B per unit |
|-----------|------------:|----------------:|-----------:|
| ServerEngine (step) | 105,163 | 302 | 49,549 |
| Step (step) | 13,467 | 64 | 6,676 |
| Apply (step) | 7,621 | 54 | 2,946 |
| NewGame (game) | 249,269 | 382 | 1,622,340 |
| ViewBase (state) | 72,807 | 82 | 24,467 |
| ViewAllSeats (state) | 83,517 | 89 | 31,189 |
| Allowed (state) | 4,927 | 50 | 2,307 |
| BlockedTurn (state) | 7,551 | 88 | 4,437 |
| Checksum (state) | 431,557 | 5 | 193 |
| Save (state) | 464,992 | 261 | 188,546 |
| Load (state) | 912,606 | 657 | 1,723,248 |
| ReplayFrom (step, 2,000 steps) | 18,609 | 73 | 8,332 |
| Clone (300 steps) | 30,908 | 60 | 292,824 |
| Imagine (300 steps) | 94,930 | 100 | 409,472 |
| Imagine (3,000 steps) | 115,322 | 101 | 476,624 |

Growth of one game (`BenchmarkGrowth`), ns per call and bytes allocated per call:

| Call | Step 0 | Step 1,000 | Step 4,000 |
|------|-------:|-----------:|-----------:|
| Clone | 59,272 ns, 263,632 B | 88,640 ns, 363,176 B | 91,093 ns, 677,072 B |
| Save | 577,739 ns, 147,784 B | 635,144 ns, 164,145 B | 538,721 ns, 229,977 B |
| Save size | 66,452 B | 75,885 B | 108,053 B |
| ViewBase | 164,859 ns, 25,120 B | 102,029 ns, 27,928 B | 157,695 ns, 36,552 B |
| Checksum | 647,851 ns, 88 B | 492,109 ns, 64 B | 583,385 ns, 112 B |

`Clone`'s bytes double from step 1,000 to 4,000: it copies the save tracking, which grows all game (EV-53).
