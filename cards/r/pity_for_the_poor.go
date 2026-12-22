package r

import engine "github.com/FourSoulsRepo/rules_engine"

// Pity For The Poor (Room Card)
//
//	Players who control the fewest souls or tied for fewest may purchase a shop item for 0¢ on their turn.
var pityForThePoor = engine.CardDef{
	Ref:    "pity_for_the_poor",
	Kind:   engine.RoomCard,
	Copies: 1,
	// Every purchase is free while they have the fewest souls (Q-21).
	// The -1000 is no printed number: a Value func lists none.
	Statics: []engine.Static{freeFor(playersWith(engine.StatShopPrice, -1000, fewestOf(soulCount)))},
}

// freeFor gives s its amount by a Value func: "for 0¢" prints no number
// Magic Marker could change, so CardNumbers lists none (ADR 046 item 4).
func freeFor(s engine.Static) engine.Static {
	n := s.Amount
	s.Value = func(*engine.Game, engine.ObjectID) int { return n }
	return s
}
