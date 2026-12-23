package rulesengine

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// FuzzSituation runs changed situation payloads with the test sets
// (EV-25): the website and the sandbox run any JSON a user writes
// (ADR 034). RunSituation may refuse a payload, but never panics, and
// no step ends in an *InternalError (ADR 048). The seeds are the rule
// tree's files.
//
//	go test -run '^$' -fuzz=FuzzSituation -fuzztime=5m -fuzzminimizetime=5s .
func FuzzSituation(f *testing.F) {
	addSituationSeeds(f, "testdata/situations", 1)
	f.Add([]byte(`{}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		checkSituationRun(t, data, fuzzSets...)
	})
}

// addSituationSeeds adds every nth situation file under dir as a seed.
func addSituationSeeds(f *testing.F, dir string, nth int) {
	f.Helper()
	i := 0
	err := fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".json") {
			return err
		}
		if i++; (i-1)%nth != 0 {
			return nil
		}
		data, err := os.ReadFile(dir + "/" + p) //nolint:gosec // a situation file of this repo
		if err == nil {
			f.Add(data)
		}
		return err
	})
	if err != nil {
		f.Fatal(err)
	}
}

// checkSituationRun runs one payload; a refusal is fine, an engine bug
// is not. RunSituation's step errors keep only the text, so an internal
// error is also found by its words.
func checkSituationRun(t *testing.T, data []byte, sets ...CardSet) {
	t.Helper()
	_, err := RunSituation(data, sets...)
	var ie *InternalError
	if errors.As(err, &ie) || errors.Is(err, ErrBroken) || err != nil && strings.Contains(err.Error(), "rulesengine: internal error") {
		t.Fatalf("situation: %v", err)
	}
}
