package rulesengine_test

import (
	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/enginetest"
)

// The fuzz targets in fuzz_test.go check for leaks with enginetest
// (EV-19); this hands them the check.
func init() {
	engine.NewLeakWatch = func(g *engine.Game) engine.LeakWatch { return enginetest.NewLeakWatch(g) }
}
