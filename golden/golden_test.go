// Package golden_test hält das echte Print-JSON jedes Komponententyps als Datei fest.
// xiri-ng kopiert testdata/ (npm run golden:sync) und rendert jede Datei; so fällt jede
// Abweichung zwischen Go-Ausgabe und Angular-Renderer im Test auf.
//
// Nach einer gewollten JSON-Änderung: go test ./golden -update, dann in xiri-ng npm run golden:sync.
package golden_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/xiriframework/xiri-go/component/card"
	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/component/stat"
)

var update = flag.Bool("update", false, "Golden-Dateien neu schreiben")

// fixtures: Name = Dateiname ohne .json. Pflicht-Fixture je Typ heißt wie der Typ,
// weitere Varianten <type>--<variante>.
var fixtures = []struct {
	name string
	c    core.Component
}{
	{"stat", stat.New(42, "Geräte").Icon("devices")},
	{"card", card.NewCard(core.CardTypeTable, nil, "Übersicht", nil, nil, nil, false, false, nil).
		Add(stat.New(7, "Offen"))},
}

func render(t *testing.T, c core.Component) []byte {
	t.Helper()
	b, err := json.MarshalIndent(c.Print(nil), "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

func TestGolden(t *testing.T) {
	for _, f := range fixtures {
		got := render(t, f.c)
		path := filepath.Join("testdata", f.name+".json")
		if *update {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%s: %v (go test ./golden -update)", f.name, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: Golden weicht ab, go test ./golden -update\n--- got\n%s", f.name, got)
		}
	}
}
