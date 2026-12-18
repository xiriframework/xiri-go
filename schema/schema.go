// Package schema beschreibt das JSON aller Komponententypen als JSON Schema (xiri.schema.json).
//
// Quelle sind die <Name>Data-Structs der Komponentenpakete: sie beschreiben das data-Feld, das Print ausgibt.
// Der Test prüft jedes Golden (golden/testdata) gegen das Schema; xiri-ng generiert daraus seine TS-Typen
// (npm run schema:types). Neue Komponente: <Name>Data anlegen, hier in dataTypes eintragen, go test ./schema -update.
package schema

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/xiriframework/xiri-go/component/callout"
	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/component/emptystate"
	"github.com/xiriframework/xiri-go/component/progress"
	"github.com/xiriframework/xiri-go/component/stat"
	"github.com/xiriframework/xiri-go/component/status"
)

// dataTypes: Komponententyp → Struct seines data-Felds.
var dataTypes = map[string]reflect.Type{
	"stat":          reflect.TypeFor[stat.StatData](),
	"status":        reflect.TypeFor[status.StatusData](),
	"callout":       reflect.TypeFor[callout.CalloutData](),
	"empty-state":   reflect.TypeFor[emptystate.EmptyStateData](),
	"progress":      reflect.TypeFor[progress.ProgressData](),
	"multiprogress": reflect.TypeFor[progress.MultiProgressData](),
}

// unionFields: Felder vom Go-Typ any, die nur bestimmte JSON-Typen annehmen (any ergibt sonst ein leeres Schema).
var unionFields = map[string]map[string][]string{
	"stat": {"value": {"string", "number"}},
}

// lazyTypes geben mit SetURL statt der Daten nur {url, reload} aus; die Daten lädt xiri-ng nach.
var lazyTypes = []string{"stat", "progress", "multiprogress"}

// lazyExtra: Keys aus dem Data-Struct, die eine Komponente mit SetURL zusätzlich zu {url, reload} ausgibt.
// Fund: MultiProgress.Print gibt im URL-Modus auch header aus (und reload als null statt weggelassen).
var lazyExtra = map[string][]string{"multiprogress": {"header"}}

// LazyData ist das data-Feld einer Komponente mit SetURL.
type LazyData struct {
	URL    string `json:"url"`
	Reload *bool  `json:"reload,omitempty"`
}

// Document baut das Schema: je Typ ein Zweig {type: const, data: $ref}. Typen ohne Data-Struct sind
// vorerst nur über ihren Namen bekannt (data beliebig), bis sie migriert sind.
func Document() (*jsonschema.Schema, error) {
	defs := map[string]*jsonschema.Schema{}
	lazy, err := jsonschema.For[LazyData](nil)
	if err != nil {
		return nil, err
	}
	defs["lazy"] = lazy

	var branches []*jsonschema.Schema
	var untyped []any
	for _, typ := range core.ComponentTypes() {
		t, ok := dataTypes[typ]
		if !ok {
			untyped = append(untyped, typ)
			continue
		}
		s, err := jsonschema.ForType(t, nil)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", typ, err)
		}
		for name, types := range unionFields[typ] {
			s.Properties[name].Types = types
		}
		defs[typ] = s
		data := &jsonschema.Schema{Ref: "#/$defs/" + typ}
		if slices.Contains(lazyTypes, typ) {
			l := &jsonschema.Schema{Ref: "#/$defs/lazy"}
			if extra := lazyExtra[typ]; extra != nil {
				l = lazy.CloneSchemas()
				for _, k := range extra {
					l.Properties[k] = s.Properties[k].CloneSchemas()
				}
			}
			data = &jsonschema.Schema{AnyOf: []*jsonschema.Schema{data, l}}
		}
		branches = append(branches, envelope(&jsonschema.Schema{Const: jsonschema.Ptr[any](typ)}, data))
	}
	if len(untyped) > 0 {
		branches = append(branches, envelope(&jsonschema.Schema{Enum: untyped}, nil))
	}
	return &jsonschema.Schema{
		Schema: "https://json-schema.org/draft/2020-12/schema",
		Title:  "xiri component",
		Defs:   defs,
		OneOf:  branches,
	}, nil
}

func envelope(typ, data *jsonschema.Schema) *jsonschema.Schema {
	s := &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{"type": typ}, Required: []string{"type"}}
	if data != nil {
		s.Properties["data"] = data
		s.Required = append(s.Required, "data")
	}
	return s
}

var resolved = sync.OnceValues(func() (*jsonschema.Resolved, error) {
	doc, err := Document()
	if err != nil {
		return nil, err
	}
	return doc.Resolve(nil)
})

// Validate prüft eine Komponente (JSON-Objekt) gegen das Schema.
func Validate(component []byte) error {
	rs, err := resolved()
	if err != nil {
		return err
	}
	var v any
	if err := json.Unmarshal(component, &v); err != nil {
		return fmt.Errorf("kein gültiges JSON: %w", err)
	}
	return rs.Validate(v)
}
