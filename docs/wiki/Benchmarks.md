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
| `BenchmarkSnapshot`, `BenchmarkSnapshotInto` | op | The same game by `Snapshot`, and by `SnapshotInto` into one used copy, as a bot's playouts copy (`snapshot_into_test.go`, GR-40). On an idle M4: 12.5 µs, 91 KB, 41 allocs; and 6.7 µs, 9.3 KB, 40 allocs. |
| `BenchmarkImagine` | op | One seat's imagined world after 300 and 3,000 steps (`imagine_test.go`). |

`BenchmarkServerEngine` builds `ViewBase` once per action. The server built it twice until review finding EV-41 (step 34.11), so before that fix its real cost was about one `ViewBase` higher.

## Heap per game

`TestHeapPerGame` (EV-55) runs with the normal tests, in about half a second; `-short` skips it. It plays eight 4-player games with every set, rooms and bonus souls, 2,000 steps each, keeps them all alive and reads the live heap after a full collection. The average per game must stay under 512 KB (2 MB before 34.12, 1 MB before 34.15). At the first run it was 709 KB for a fresh game and 1,025 KB after 2,000 steps, the same on every run; since the games share one card index (34.12) it is 322 KB and 537 KB; since objects keep their rare fields apart (34.15) 115 KB and 249 KB.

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

## After 34.13

Step 34.13 (EV-44, EV-48, EV-49): triggers through an index by event kind, refusal text formatted only when read, the max HP check without a list on the heap and without a repeat right after an unchanged one. Measured on 2026-12-23 at engine `Version` 0.5.16: test binaries of the same benchmark file before (commit be53c5d) and after, run in turns, fourteen times each, `GOMAXPROCS=1`, `-cpu=1`.

Other agents loaded the CPU: the load average was 10 to 18, and one benchmark's time moved up to 6 times between runs. The allocations are the same on every run; for the time, the table gives the median and the fastest of the fourteen runs. Read the time as a rough level; the allocations are the result.

| Benchmark | allocs before | allocs after | B before | B after | ns median before → after | ns fastest before → after |
|-----------|--------------:|-------------:|---------:|--------:|-------------------------:|--------------------------:|
| ServerEngine (step) | 305 | 229 | 39,361 | 36,928 | 141,228 → 137,159 | 59,379 → 58,444 |
| Step (step) | 68.6 | 17.3 | 6,922 | 5,223 | 35,558 → 31,082 | 15,693 → 11,084 |
| Apply (step) | 58.7 | 7.3 | 3,192 | 1,493 | 18,001 → 13,660 | 9,758 → 5,228 |
| Allowed (state) | 49.9 | 42.7 | 2,307 | 2,193 | 12,519 → 12,666 | 6,250 → 4,462 |
| BlockedTurn (state) | 88.1 | 80.9 | 4,437 | 4,323 | 17,774 → 16,902 | 9,461 → 6,512 |

The "before" allocations differ a little from the baseline above: steps 34.2 to 34.11 came in between.

## After 34.14 (save log and clones)

Step 34.14 moves the save origin forward every 256 steps (EV-53), adds `Game.Snapshot` for copies without the save log, and gives a clone's object list room for 32 more objects (EV-52). Measured on 2026-12-23 on the same M4, the old and the new test binaries run back to back, six times each, interleaved (`GOMAXPROCS=1`, `-cpu=1`); medians. The machine was quiet for this run, so the times are lower than the baseline's.

| Benchmark | Before | After |
|-----------|-------:|------:|
| ServerEngine (step) | 51,670 ns, 39,361 B | 52,097 ns, 40,780 B |
| Step (step) | 13,392 ns, 6,922 B | 14,456 ns, 8,341 B |
| Save (state) | 393,443 ns, 189,642 B | 339,238 ns, 164,100 B |
| Clone (300 steps) | 28,868 ns, 292,824 B | 26,107 ns, 283,432 B |
| Imagine (300 steps) | 86,423 ns, 409,472 B | 85,680 ns, 417,664 B |
| Imagine (3,000 steps) | 98,607 ns, 476,624 B | 97,040 ns, 493,008 B |

`Clone` in `BenchmarkGrowth`:

| Step | Before | After |
|------|-------:|------:|
| 0 | 27,538 ns, 263,632 B | 27,322 ns, 271,824 B |
| 1,000 | 41,590 ns, 363,176 B | 33,686 ns, 321,704 B |
| 4,000 | 81,366 ns, 677,072 B | 43,953 ns, 431,680 B |

* A clone at step 4,000 no longer copies the save log: 36% fewer bytes, 46% less time.
* What still grows is the object list: every move makes a new object (EV-51, step 34.15).
* The spare room costs about 8 KB a copy (+3% at step 0); a move in the copy then copies nothing.
* A new origin is one `json.Marshal` in 256 steps: `Step` takes about 1 µs and 1.4 KB more a step, a server action under 1% more time.
* `Save`, `ViewBase` and `Checksum` in `BenchmarkGrowth` are unchanged.

## After 34.12 (card index and lookups)

Step 34.12 builds the card index once per set list and shares it between every game (EV-46), and the internal lookups `find` and `def` return a pointer into it instead of a 400-byte copy (EV-45). Measured on 2026-12-23 on the same M4 with Go 1.27.4: the test binaries before (commit c6d0348) and after, run back to back, six times each, interleaved (`GOMAXPROCS=1`, `-cpu=1`); medians. The load average was about 3.5. The allocations are the same on every run.

| Benchmark | ns before → after | B before → after | allocs before → after |
|-----------|------------------:|-----------------:|----------------------:|
| ServerEngine (step) | 50,742 → 30,730 (−39%) | 38,347 → 38,347 | 229 → 229 |
| Apply (step) | 6,336 → 3,601 (−43%) | 1,732 → 1,732 | 7.4 → 7.4 |
| NewGame (game) | 229,060 → 76,724 (−67%) | 1,643,873 → 746,889 (−55%) | 535 → 96 |
| Load (state) | 611,499 → 473,899 (−23%) | 1,751,216 → 854,279 (−51%) | 1,058 → 619 |

`TestHeapPerGame`, the same on every run:

| Live heap per game | Before | After |
|--------------------|-------:|------:|
| Fresh game | 731 KB | 322 KB (−56%) |
| After 2,000 steps | 947 KB | 537 KB (−43%) |

* A fresh game no longer holds its own copy of about 400 KB of card definitions; the cache holds one per set list.
* `Apply` and a server action spend much less time in lookups: a `def` was a 400-byte copy each call.
* `TestHeapPerGame`'s bound drops from 2 MB to 1 MB: twice the new heap after 2,000 steps.

## After 34.15 (checksums)

Step 34.15 (EV-43, EV-54) replaces the JSON hashing of `Checksum` and the step chain with a binary form written by hand into FNV-64a (`hash.go`, ADR 050, Decision 2). Measured on 2026-12-23 at engine `Version` 0.5.18 on the same M4: test binaries of the same benchmark file before (commit c6d0348) and after, run in turns, six times each (`GOMAXPROCS=1`, `-cpu=1`).

Other agents loaded the CPU, and one benchmark's time moved up to 1.6 times between runs. The allocations are the same on every run; for the time, the table gives the median and the fastest of the six runs.

| Benchmark | allocs before | allocs after | B before | B after | ns median before → after | ns fastest before → after |
|-----------|--------------:|-------------:|---------:|--------:|-------------------------:|--------------------------:|
| ServerEngine (step) | 229 | 219 | 38,347 | 33,438 | 62,704 → 62,654 | 49,991 → 45,929 |
| Step (step) | 17.4 | 7.5 | 6,642 | 1,733 | 15,535 → 9,867 | 12,675 → 7,066 |
| Apply (step) | 7.4 | 7.4 | 1,732 | 1,732 | 8,466 → 8,795 | 6,499 → 6,262 |
| Checksum (state) | 5.3 | 0 | 193 | 0 | 519,804 → 64,759 | 364,278 → 55,714 |

* `Step` costs about 1.1 times `Apply`, fastest to fastest (it was 1.9 times): its bytes and allocations are now `Apply`'s.
* An anchor step's full `Checksum` allocates nothing; the JSON one built about 100 KB in a pooled buffer, which each GC dropped (EV-54).
* `Checksum` is about 6.5 times faster: the binary form is smaller than the JSON (integers are varints, most of them one byte) and needs no reflection.
* A first try with every integer as eight fixed bytes was only 10% faster than JSON: FNV-64a costs one multiply a byte, so the hash pays by the byte.

## After 34.15 (objects)

Step 34.15 (EV-51) splits `Object` in two: the fields most objects set stay inline, the rest move into one `*ObjectExtra`, nil until a write needs it (ADR 050, Decision 1; [Rules engine](Rules-engine), Object layout). An `Object` is 96 bytes instead of 344. Measured on 2026-12-23 at engine `Version` 0.5.19 on the same M4 with Go 1.27.4: test binaries before (commit 4950e13, the binary checksums) and after, run back to back, six times each, interleaved (`GOMAXPROCS=1`, `-cpu=1`); medians. The load average was about 3 to 4. The allocations are the same on every run.

Which fields real games set: 120 seeded games (90 with every set, 2 to 4 players, rooms, bonus souls and deck ratios in turn; 15 Krampus and 15 Trick or Treat), every 40th state, 4.88 million objects, 2% of them in play:

| Field | Objects with it set | In play |
|-------|--------------------:|--------:|
| `Card`, `ID` | 100% | 100% |
| `Controller` | 95.6% | 77.4% |
| `Zone` | 75.8% | 100% |
| `Next` | 24.2% | 0% |
| `Role` | 5.1% | 100% |
| `Charged` | 4.7% | 65.1% |
| `KilledBy` | 1.15% | 0.48% |
| `Damage` | 0.64% | 1.57% |
| `HitsThisTurn` | 0.63% | 1.59% |
| `KilledOn` | 0.54% | 0.47% |
| `StartingItem` | 0.41% | 18.4% |
| `Counters` | 0.36% | 5.31% |
| each other field | under 0.06% | under 1.6% |

A gone object (`ZoneGone`) has the zero `Zone`: 24% of objects, the ones that set `Next`. Any field now in `ObjectExtra` is set on under 1.2% of objects; about 2% carry a part, as a part stays when its fields go back to zero. The bools stay inline: eight of them fill the padding of one.

| Benchmark | ns before → after | B before → after | allocs before → after |
|-----------|------------------:|-----------------:|----------------------:|
| Clone (300 steps) | 25,747 → 11,790 (−54%) | 283,432 → 96,360 (−66%) | 38 → 44 |
| Imagine (300 steps) | 82,101 → 72,515 (−12%) | 417,664 → 230,592 (−45%) | 100 → 106 |
| Imagine (3,000 steps) | 92,718 → 77,922 (−16%) | 493,008 → 243,312 (−51%) | 101 → 120 |
| ServerEngine (step) | 25,608 → 26,813 (+5%) | 33,438 → 33,394 | 219 → 219 |
| Step (step) | 4,448 → 4,372 (−2%) | 1,733 → 1,689 | 7.5 → 7.5 |
| Apply (step) | 3,628 → 3,686 (+2%) | 1,732 → 1,688 | 7.4 → 7.4 |
| Checksum (state) | 54,880 → 44,102 (−20%) | 0 → 0 | 0 → 0 |
| Save (state) | 331,948 → 313,678 (−6%) | 162,262 → 158,030 | 13.5 → 13.7 |
| Load (state) | 468,818 → 419,404 (−11%) | 853,312 → 349,572 (−59%) | 619 → 626 |

`BenchmarkGrowth`, ns and bytes per call:

| Call | Step 0 | Step 1,000 | Step 4,000 |
|------|-------:|-----------:|-----------:|
| Clone before | 25,580 ns, 271,824 B | 31,608 ns, 321,704 B | 41,956 ns, 431,680 B |
| Clone after | 11,975 ns, 83,408 B | 16,850 ns, 110,952 B | 21,343 ns, 142,368 B |
| ViewBase before → after | 9,172 → 9,828 ns | 11,328 → 12,203 ns | 22,608 → 23,887 ns |
| Checksum before → after | 48,693 → 38,262 ns | 54,898 → 43,356 ns | 77,722 → 61,298 ns |

`Save` in `BenchmarkGrowth` is unchanged (within 5%).

The game repo's hard bot (`internal/bot`, `BenchmarkHardMove` and `BenchmarkPlayout`), built against each engine, eight runs each, interleaved:

| Benchmark | ns before → after | B before → after | allocs before → after |
|-----------|------------------:|-----------------:|----------------------:|
| HardMove | 38.4 ms → 36.3 ms (−5%) | 85.4 MB → 48.5 MB (−43%) | 316,090 → 307,820 |
| Playout | 292,596 → 284,762 (−3%) | 478,279 → 273,431 (−43%) | 2,517 → 2,538 |

`TestHeapPerGame`: a fresh game 324 → 115 KB, after 2,000 steps 539 → 249 KB (−54%); its bound drops from 1 MB to 512 KB.

* `Clone` copies two thirds fewer bytes and takes half the time, at every step of a game; its few new allocations are the rare parts, one each.
* A hard bot's move allocates 43% less, so the server's GC has that much less to collect.
* `Checksum` is 20% faster: an object without a rare part hashes 18 values instead of 34.
* `Load` allocates 59% less: it decodes into 96-byte objects, not 344-byte ones.
* `ViewBase`, and with it `ServerEngine`, is about 6% slower: a read of damage or counters now follows a pointer. It is the one cost; bots and rollback pay far more for copies.
