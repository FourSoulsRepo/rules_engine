package cards

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	engine "github.com/FourSoulsRepo/rules_engine"
)

// printedDigit matches a number in a card's printed text: digits, or one
// circled digit (❶ … ❻, ➀ … ➅). Icon tokens ("{LV10 Effect}") are taken
// out first, as cmd/cardgen's TestMarkerNumbersMatchCardDB does.
var (
	printedDigit = regexp.MustCompile(`[0-9]+|[❶❷❸❹❺❻➀➁➂➃➄➅]`)
	printedIcon  = regexp.MustCompile(`\{[^}]*\}`)
	keywordLine  = regexp.MustCompile(`^-[A-Z][A-Za-z ]*-`)
	circledDigit = map[string]int{
		"❶": 1, "❷": 2, "❸": 3, "❹": 4, "❺": 5, "❻": 6,
		"➀": 1, "➁": 2, "➂": 3, "➃": 4, "➄": 5, "➅": 6,
	}
)

// printedNumberGaps are the digits of a card's text that are no number
// of its effect text, or numbers its text does not print. Each line
// must still be needed.
var printedNumberGaps = map[string]string{
	"magic_marker 1": "Q-103 (parked): Magic Marker's own \"by 1\" and \"below 1\" stay fixed",
	"magic_marker 6": "Q-103 (parked): Magic Marker's own \"above 6\" stays fixed",
	"social_goals 1": "the \"1.\" of the goal list is a list label",
}

// TestCardNumbersArePrinted: for every card of every set (a challenge's
// rule card is out of Magic Marker's reach, R-ABIL-39), the values of
// engine.CardNumbers are the numbers its printed text shows, and the
// other way round (ADR 046 items 6 and 7; R-ABIL-39). The printed text
// is each card's doc comment, the card's own lines from card_db; its
// tab-indented lines are the effect text. A keyword's reminder line
// ("-Guppy- … 2 or more …") and a 0 are no number Magic Marker changes:
// CardNumbers drops 0, and keyword lines are not effect text.
func TestCardNumbersArePrinted(t *testing.T) {
	used := map[string]bool{}
	for _, set := range Sets() {
		texts := printedTexts(t, set.Code)
		for _, d := range set.Cards {
			text, ok := texts[string(d.Ref)]
			if !ok {
				t.Errorf("%s: no doc comment with the card's text in %s/", d.Ref, set.Code)
				continue
			}
			printed := printedValues(text)
			var listed []int
			for _, n := range engine.CardNumbers(d) {
				if !slices.Contains(listed, n.Value) {
					listed = append(listed, n.Value)
				}
			}
			gap := func(v int, what string) {
				key := string(d.Ref) + " " + strconv.Itoa(v)
				if _, ok := printedNumberGaps[key]; ok {
					used[key] = true
					return
				}
				t.Errorf("%s/%s: %d %s", set.Code, d.Ref, v, what)
			}
			for _, v := range printed {
				if !slices.Contains(listed, v) {
					gap(v, "is printed, CardNumbers lacks it")
				}
			}
			for _, v := range listed {
				if !slices.Contains(printed, v) {
					gap(v, "is listed by CardNumbers, the text does not print it")
				}
			}
		}
	}
	for key := range printedNumberGaps {
		if !used[key] {
			t.Errorf("printedNumberGaps %q matches nothing; drop it", key)
		}
	}
}

// printedValues lists the numbers above 0 in a card's effect lines.
func printedValues(text string) []int {
	var out []int
	for _, line := range strings.Split(text, "\n") {
		if !strings.HasPrefix(line, "\t") {
			continue // the name line or a note, not printed effect text
		}
		line = strings.TrimSpace(line)
		if keywordLine.MatchString(line) {
			continue
		}
		for _, m := range printedDigit.FindAllString(printedIcon.ReplaceAllString(line, " "), -1) {
			n, ok := circledDigit[m]
			if !ok {
				var err error
				if n, err = strconv.Atoi(m); err != nil {
					continue // more digits than an int holds: no number of a card
				}
			}
			if n > 0 && !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

// printedTexts reads the doc comment of every card var in a set's
// package dir, by the card's Ref.
func printedTexts(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	out := map[string]string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR || gd.Doc == nil {
				continue
			}
			for _, sp := range gd.Specs {
				vs, ok := sp.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, v := range vs.Values {
					if ref, ok := cardRef(v); ok {
						out[ref] = gd.Doc.Text()
					}
				}
			}
		}
	}
	return out
}

// cardRef is the Ref of a CardDef literal.
func cardRef(e ast.Expr) (string, bool) {
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return "", false
	}
	for _, el := range cl.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "Ref" {
			if bl, ok := kv.Value.(*ast.BasicLit); ok {
				ref, err := strconv.Unquote(bl.Value)
				return ref, err == nil
			}
		}
	}
	return "", false
}
