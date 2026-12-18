package schema

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xiriframework/xiri-go/component/core"
)

var update = flag.Bool("update", false, "xiri.schema.json neu schreiben")

func TestSchemaGolden(t *testing.T) {
	doc, err := Document()
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.MarshalIndent(doc, "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	if *update {
		if err := os.WriteFile("xiri.schema.json", got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile("xiri.schema.json")
	if err != nil || !bytes.Equal(got, want) {
		t.Errorf("xiri.schema.json ist veraltet: go test ./schema -update (%v)", err)
	}
}

// Jedes Golden (echte Print-Ausgabe) muss zum Schema passen: so fällt jeder Key auf, den Print ausgibt,
// den der <Name>Data-Struct aber nicht kennt, und jedes Pflichtfeld, das Print weglässt.
func TestEveryGoldenValidates(t *testing.T) {
	doc, err := Document()
	if err != nil {
		t.Fatal(err)
	}
	full, err := doc.Resolve(nil)
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join("..", "golden", "testdata", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("keine Golden-Dateien gefunden: %v", err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "meta.json") {
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// Auch gegen das Gesamtschema, wie es ein externer Validator (MCP-Resource) sieht.
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		if err := full.Validate(v); err != nil {
			t.Errorf("%s: Gesamtschema: %v", filepath.Base(path), err)
		}
		if err := Validate(b); err != nil {
			t.Errorf("%s: %v", filepath.Base(path), err)
		}
	}
}

func TestAllTypesHaveData(t *testing.T) {
	for _, typ := range core.ComponentTypes() {
		if _, ok := dataTypes[typ]; !ok {
			t.Errorf("%s hat keinen Data-Struct in dataTypes", typ)
		}
	}
}

// Kind-Komponenten und Buttons sind Teil des Vertrags, nicht beliebige Objekte: ein gültiges Golden, gezielt verfälscht.
func TestRejectsInvalidNested(t *testing.T) {
	for _, c := range []struct {
		name, golden string
		mutate       func(data map[string]any)
	}{
		{"Kind-Komponente mit fremdem Feld", "container--voll", func(d map[string]any) {
			d["components"].([]any)[0].(map[string]any)["data"].(map[string]any)["foo"] = 1
		}},
		{"Kind-Komponente unbekannten Typs", "container--voll", func(d map[string]any) {
			d["components"] = []any{map[string]any{"type": "gibtsnicht", "data": map[string]any{}}}
		}},
		{"Button mit fremdem Feld", "buttonline--voll", func(d map[string]any) {
			d["buttons"].([]any)[0].(map[string]any)["nonsense"] = true
		}},
		{"Buttonleiste der Card mit fremdem Feld", "card--voll", func(d map[string]any) {
			d["buttonsTop"].(map[string]any)["bogus"] = 1
		}},
	} {
		raw, err := os.ReadFile(filepath.Join("..", "golden", "testdata", c.golden+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := Validate(raw); err != nil {
			t.Fatalf("%s: Ausgangs-Golden ungültig: %v", c.name, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		c.mutate(doc["data"].(map[string]any))
		bad, _ := json.Marshal(doc)
		if err := Validate(bad); err == nil {
			t.Errorf("%s: ungültiges JSON wurde akzeptiert", c.name)
		}
	}
}
