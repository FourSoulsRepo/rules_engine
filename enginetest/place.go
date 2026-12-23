package enginetest

import (
	"fmt"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// PlaceQuietly moves the card of object id from its deck to seat p with
// Game.PlaceQuietly: a loot card into p's hand, a treasure card or a
// trinket into p's play area as an item (ADR 033, Decision 20.5). It
// returns the new object.
//
// It is quiet: nothing triggers, so a card that does something as it
// enters play does not do it. It is for tools that measure a card on a
// copy of a game (cmd/bot_values); never for the server or a bot, which
// a depguard rule checks. The state is checked by CheckInvariants after
// the move.
func PlaceQuietly(g *engine.Game, id engine.ObjectID, p engine.PlayerID, toPlay bool) (engine.ObjectID, error) {
	nid, _, err := g.PlaceQuietly(id, p, toPlay)
	if err != nil {
		return 0, fmt.Errorf("enginetest: %w", err)
	}
	if err := g.CheckInvariants(); err != nil {
		return 0, fmt.Errorf("enginetest: after placing %s: %w", g.Object(nid).Card, err)
	}
	return nid, nil
}

// PlaceFromDeck is PlaceQuietly, for cmd/bot_values until it moves to
// the new name; Game.PlaceFromDeck is the monster slot move (EV-58).
func PlaceFromDeck(g *engine.Game, id engine.ObjectID, p engine.PlayerID, toPlay bool) (engine.ObjectID, error) {
	return PlaceQuietly(g, id, p, toPlay)
}
