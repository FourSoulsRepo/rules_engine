package rulesengine

// The test sets, for tests outside the package (situation_files_test.go).
var (
	TestSet    = testSet
	AbilitySet = abilitySet
)

// LeakWatch is enginetest's leak check, as the fuzz targets here call
// it. An in-package test cannot import enginetest, which imports this
// package, so leak_watch_test.go sets NewLeakWatch.
type LeakWatch interface {
	Check(g *Game, events []Event) error
}

// NewLeakWatch is enginetest.NewLeakWatch (leak_watch_test.go).
var NewLeakWatch func(g *Game) LeakWatch
