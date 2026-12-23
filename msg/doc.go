// Package msg holds the lines the engine, its cards and the server send
// to a player: a Key and the values of its placeholders (ADR 021, item
// 9). It needs no game: the rules engine aliases its types
// (rulesengine.Msg is msg.Msg), so card code keeps writing engine.Msg.
// What needs the game, such as Game.Plain, stays in the rules engine.
package msg
