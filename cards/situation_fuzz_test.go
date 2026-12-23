package cards

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
	"github.com/FourSoulsRepo/rules_engine/cards/challenge"
)

// FuzzSituationSets is the root package's FuzzSituation with every real
// set and the challenges, as the website runs payloads (EV-25). The
// seeds are every eighth situation file of the card sets' trees and
// every cross-set file, so a plain go test stays short.
//
//	go test -run '^$' -fuzz=FuzzSituationSets -fuzztime=5m -fuzzminimizetime=5s ./cards/
func FuzzSituationSets(f *testing.F) {
	addSituationSeeds(f, "testdata/situations", 1)
	dirs, err := filepath.Glob("*/testdata/situations")
	if err != nil {
		f.Fatal(err)
	}
	for _, dir := range dirs {
		addSituationSeeds(f, dir, 8)
	}
	sets := append(Sets(), challenge.Set)
	f.Fuzz(func(t *testing.T, data []byte) {
		_, err := engine.RunSituation(data, sets...)
		var ie *engine.InternalError
		if errors.As(err, &ie) || errors.Is(err, engine.ErrBroken) || err != nil && strings.Contains(err.Error(), "rulesengine: internal error") {
			t.Fatalf("situation: %v", err)
		}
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
		data, err := os.ReadFile(filepath.Join(dir, p)) //nolint:gosec // a situation file of this repo
		if err == nil {
			f.Add(data)
		}
		return err
	})
	if err != nil {
		f.Fatal(err)
	}
}
