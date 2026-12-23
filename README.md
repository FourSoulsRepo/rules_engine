# Four Souls rules engine

The rules of the card game *The Binding of Isaac: Four Souls* as a Go
library: game state, turns, the stack, combat, and every supported card.

It has no dependencies beyond the Go standard library and builds for
`js/wasm` too. It powers the [Four Souls desktop app](https://github.com/FourSoulsRepo/four_souls).

## Checks

Install [mise](https://mise.jdx.dev), then:

```sh
mise install       # Go, golangci-lint, shellcheck
mise run check     # build, vet, test, lint, wasm
mise tasks         # every task, fuzzing and long simulations too
```

## License

Code: MIT (`LICENSE`). Rules and card texts belong to their owners (`NOTICE`).
