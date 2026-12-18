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
