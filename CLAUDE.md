# Four Souls rules engine — agent notes

1. Project
   1. The rules of the card game "Four Souls" as a Go library.
   2. Module: `github.com/FourSoulsRepo/rules_engine`.
   3. Standard library only; no third-party modules.
   4. Used by the game repo `FourSoulsRepo/four_souls` as a Go module.
   5. Its `go.mod` pins a commit of `main` (ADR 055).
2. Layout
   1. Root package: state, turns, stack, combat, situations.
   2. `cards/`: the card sets, one package each (`b2`, `r`, `g2`, …).
   3. `cards/cardkit`: shared effect blocks for card code.
   4. `enginetest`: places cards past the rules; for tests and tools only.
   5. `docs/rules`: the game rules we implement (R-xxx ids).
   6. `docs/wiki`: developer pages.
   7. `scripts/`: `fuzz.sh`, `timed.sh`.
   8. `version.go`: the engine `Version`.
   9. `msg/`: messages (`Key`, `Msg`, `Args`); root aliases them (EV-59).
3. Commands
   1. `mise install`: Go, golangci-lint, shellcheck, node.
   2. `mise run check`: build, vet, test, lint, wasm, wasm-test; stops at the first failure.
   3. `mise run build`, `vet`, `test`, `lint`, `wasm`: one check each.
   4. `mise tasks` lists every task; variables are env vars.
   5. `mise run fuzz`: `fuzz-engine`, `fuzz-sets`, `fuzz-challenge`.
      1. `FUZZTIME` (default 10m), `MINIMIZE` (default 5s).
      2. Then `fuzz-hostile`, `fuzz-load`, `fuzz-situation`.
      3. `mise run fuzz-clean`: deletes the fuzz cache (`go clean -fuzzcache`).
   6. `mise run fuzz-focused`: `FOCUS` cards in every play area.
   7. `mise run fuzz-new`: only the `SETS` card sets.
   8. `mise run sims`: `SIMS` whole random games (default 3000; slow).
   9. Go commands run with `GOWORK=off` (set in `mise.toml`).
   10. Never `{{` or `{#` in a task script: mise reads it as a template.
   11. Test, check and lint tasks log their time in `.cache/timings/runs.tsv`.
   12. Situation files: card tests as JSON (ADR 034).
       1. One set: `go test ./cards/r -run TestSituations`.
       2. One card: `-run 'TestSituations/^ibs$/'`.
       3. One file: `-run 'TestSituations/^ibs$/^<case>$'`.
       4. Cross-set: `./cards`; rule topics: `.`; same test name.
       5. Draft from a Go test: `SITUATION_DUMP=.cache/situations go test …`.
   13. Golden checksums: `TestGolden` in `cards` (ADR 048, Decision 6).
       1. Changed checksums at the same `Version` fail.
       2. Bump `Version`, then `GOLDEN=update go test -run TestGolden ./cards/`.
       3. `mise run wasm-test`: it and the RNG test on js/wasm.
   14. `mise run bench`: the server's engine work on one CPU (34.10).
       1. `BENCH` (a `-bench` pattern, default all), `COUNT` (default 1).
       2. Baseline and how to compare: `docs/wiki/Benchmarks.md`.
       3. `TestHeapPerGame` bounds the heap per game (EV-55).
4. Rules
   1. History is linear.
      1. Work in a branch; then `git rebase main`.
      2. Then `git merge --ff-only` into `main`.
      3. Never a merge commit; CI fails a pull request with one.
   2. Before every commit: `mise run check` passes.
      1. Gate on its exit code; never pipe it through `grep` or `tail`.
   3. `Version` in `version.go` bumps with every rules behavior change.
      1. CI tags `vX.Y.Z` when a new `Version` reaches `main`.
      2. `TestGolden` enforces it: see Commands 13.
   4. The engine stays pure: it runs in the browser (A-09).
      1. No `os`, `net`, `time`, `math/rand` outside tests.
      2. No import of the game app or Wails; depguard checks it.
   5. ADRs live in the game repo, `docs/architecture/`.
      1. ADR 005: the engine design.
      2. ADR 047: this repo.
      3. ADR 055: how the game pins and links it.
   6. A test's expected value comes from the rules, not the code.
      1. Take it from the card text, an R-xxx rule, or a ruling.
      2. Name the source in a comment next to the check.
      3. Never run the code to learn what to assert.
      4. If the code disagrees with the source, the code is the bug.
   7. Fix game-wide, never one card.
      1. A bug in one card: find every card with a similar effect.
      2. Search all sets, not only the reported card's set.
      3. Fix them all in the same change.
      4. Put a shared rule in one place; cards use it.
   8. Card stubs and `docs/card-status.md` come from `cmd/cardgen`.
      1. It lives in the game repo; it reads card_db there.
      2. It writes into this clone once the game links it.
      3. In the game repo: `mise run engine-link`.
   9. Commits name no AI tool (owner, 2026-12-23).
      1. No `Co-Authored-By` line for Claude or any agent.
      2. No "Generated with" line in commits or pull requests.
   10. New single-card state goes into counters or marks (EV-66).
       1. Not a new `Game` field.
       2. Each `Game` field costs JSON, `Clone` and `CloneRules` lines.
       3. Details: `docs/wiki/Rules-engine.md` (Copies and new state fields).
       4. And a line in `hash.go`; `TestHashCoversEveryField` checks it.
   11. A new `Object` field goes into `ObjectExtra` unless most objects set it (ADR 050).
       1. Read it by a method; write it through `Extra()`.
       2. Lines in `empty`, `cloneExtra`, `hash.go` and `CloneRules`.
       3. Details: `docs/wiki/Rules-engine.md` (Object layout).
5. Developer pages
   1. `docs/wiki/Rules-engine.md`: how the engine works.
   2. `docs/wiki/Effect-blocks.md`: cardkit effect blocks.
   3. `docs/wiki/Situation-payload.md`: situation files.
   4. `docs/wiki/Fuzzing.md`: fuzz targets and sims.
   5. `docs/wiki/Benchmarks.md`: benchmarks and their baseline.
