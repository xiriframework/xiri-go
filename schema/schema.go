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
	"github.com/xiriframework/xiri-go/component/barchart"
	"github.com/xiriframework/xiri-go/component/bulletchart"
	"github.com/xiriframework/xiri-go/component/button"
	"github.com/xiriframework/xiri-go/component/calendar"
	"github.com/xiriframework/xiri-go/component/callout"
	"github.com/xiriframework/xiri-go/component/card"
	"github.com/xiriframework/xiri-go/component/chat"
	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/component/descriptionlist"
	"github.com/xiriframework/xiri-go/component/emptystate"
	"github.com/xiriframework/xiri-go/component/expansion"
	"github.com/xiriframework/xiri-go/component/form"
	"github.com/xiriframework/xiri-go/component/gantt"
	"github.com/xiriframework/xiri-go/component/gaugechart"
	"github.com/xiriframework/xiri-go/component/heatmap"
	"github.com/xiriframework/xiri-go/component/imagetext"
	"github.com/xiriframework/xiri-go/component/info"
	"github.com/xiriframework/xiri-go/component/layout"
	"github.com/xiriframework/xiri-go/component/linechart"
	"github.com/xiriframework/xiri-go/component/links"
	"github.com/xiriframework/xiri-go/component/list"
	"github.com/xiriframework/xiri-go/component/markdown"
	"github.com/xiriframework/xiri-go/component/multistat"
	"github.com/xiriframework/xiri-go/component/pageheader"
	"github.com/xiriframework/xiri-go/component/piechart"
	"github.com/xiriframework/xiri-go/component/progress"
	"github.com/xiriframework/xiri-go/component/query"
	"github.com/xiriframework/xiri-go/component/radarchart"
	"github.com/xiriframework/xiri-go/component/sankey"
	"github.com/xiriframework/xiri-go/component/scatterchart"
	"github.com/xiriframework/xiri-go/component/section"
	"github.com/xiriframework/xiri-go/component/stat"
	"github.com/xiriframework/xiri-go/component/statgrid"
	"github.com/xiriframework/xiri-go/component/status"
	"github.com/xiriframework/xiri-go/component/stepper"
	"github.com/xiriframework/xiri-go/component/table"
	"github.com/xiriframework/xiri-go/component/tabs"
	"github.com/xiriframework/xiri-go/component/tachotime"
	"github.com/xiriframework/xiri-go/component/timeline"
	"github.com/xiriframework/xiri-go/component/toolbar"
	"github.com/xiriframework/xiri-go/component/tree"
)

// dataTypes: Komponententyp → Struct seines data-Felds.
var dataTypes = map[string]reflect.Type{
	"stat":          reflect.TypeFor[stat.StatData](),
	"status":        reflect.TypeFor[status.StatusData](),
	"callout":       reflect.TypeFor[callout.CalloutData](),
	"empty-state":   reflect.TypeFor[emptystate.EmptyStateData](),
	"progress":      reflect.TypeFor[progress.ProgressData](),
	"multiprogress": reflect.TypeFor[progress.MultiProgressData](),

	"card":             reflect.TypeFor[card.CardData](),
	"links":            reflect.TypeFor[links.LinksData](),
	"list":             reflect.TypeFor[list.ListData](),
	"infopoint":        reflect.TypeFor[info.InfoPointData](),
	"imagetext":        reflect.TypeFor[imagetext.ImageTextData](),
	"infotext":         reflect.TypeFor[info.InfoTextData](),
	"markdown":         reflect.TypeFor[markdown.MarkdownData](),
	"html":             reflect.TypeFor[layout.HtmlData](),
	"stat-grid":        reflect.TypeFor[statgrid.StatGridData](),
	"multi-stat":       reflect.TypeFor[multistat.MultiStatData](),
	"description-list": reflect.TypeFor[descriptionlist.DescriptionListData](),
	"timeline":         reflect.TypeFor[timeline.TimelineData](),
	"chat":             reflect.TypeFor[chat.ChatData](),

	"header":      reflect.TypeFor[layout.HeaderData](),
	"buttonline":  reflect.TypeFor[button.ButtonLineData](),
	"tabs":        reflect.TypeFor[tabs.TabsData](),
	"expansion":   reflect.TypeFor[expansion.ExpansionData](),
	"toolbar":     reflect.TypeFor[toolbar.ToolbarData](),
	"section":     reflect.TypeFor[section.SectionData](),
	"page-header": reflect.TypeFor[pageheader.PageHeaderData](),
	"divider":     reflect.TypeFor[layout.DividerData](),
	"spacer":      reflect.TypeFor[*layout.SpacerData](), // data ist immer null
	"container":   reflect.TypeFor[layout.ContainerData](),

	"barchart":     reflect.TypeFor[barchart.BarChartData](),
	"linechart":    reflect.TypeFor[linechart.LineChartData](),
	"piechart":     reflect.TypeFor[piechart.PieChartData](),
	"gaugechart":   reflect.TypeFor[gaugechart.GaugeChartData](),
	"bulletchart":  reflect.TypeFor[bulletchart.BulletChartData](),
	"heatmap":      reflect.TypeFor[heatmap.HeatmapData](),
	"calendar":     reflect.TypeFor[calendar.CalendarData](),
	"sankey":       reflect.TypeFor[sankey.SankeyData](),
	"gantt":        reflect.TypeFor[gantt.GanttData](),
	"radarchart":   reflect.TypeFor[radarchart.RadarChartData](),
	"scatterchart": reflect.TypeFor[scatterchart.ScatterChartData](),
	"tree":         reflect.TypeFor[tree.TreeData](),

	"form":      reflect.TypeFor[form.FormData](),
	"query":     reflect.TypeFor[query.QueryData](),
	"stepper":   reflect.TypeFor[stepper.StepperData](),
	"table":     reflect.TypeFor[table.TableData](),
	"tachotime": reflect.TypeFor[tachotime.TachoTimeChartData](),
}

// unionFields: Felder vom Go-Typ any, die nur bestimmte JSON-Typen annehmen (any ergibt sonst ein leeres Schema).
var unionFields = map[string]map[string][]string{
	"stat":     {"value": {"string", "number"}},
	"toolbar":  {"search": {"boolean", "object"}},
	"calendar": {"range": {"string", "array"}},
}

// lazyTypes geben mit SetURL statt der Daten nur {url, reload} aus; die Daten lädt xiri-ng nach.
var lazyTypes = []string{"stat", "progress", "multiprogress", "list", "stat-grid", "multi-stat",
	"barchart", "linechart", "piechart", "gaugechart", "bulletchart", "heatmap", "calendar", "sankey", "gantt", "tree"}

// lazyExtra: Keys aus dem Data-Struct, die eine Komponente mit SetURL zusätzlich zu {url, reload} ausgibt.
// Fund: MultiProgress.Print gibt im URL-Modus auch header aus (und reload als null statt weggelassen).
// Fund: StatGrid.Print gibt im URL-Modus stats als null aus, dazu columns und title.
// Fund: MultiStat.Print gibt im URL-Modus items als null aus, dazu den Header (gewollt: bleibt beim Laden sichtbar).
var lazyExtra = map[string][]string{
	"multiprogress": {"header"},
	"stat-grid":     {"stats", "columns", "title"},
	"multi-stat":    {"items", "title", "icon", "iconColor", "verticalItems"},
}

// LazyData ist das data-Feld einer Komponente mit SetURL.
type LazyData struct {
	URL    string `json:"url"`
	Reload *bool  `json:"reload,omitempty"`
}

// Document baut das Schema: je Typ ein Zweig {type: const, data: $ref}. Jeder Typ aus core.ComponentTypes()
// braucht einen Data-Struct in dataTypes.
func Document() (*jsonschema.Schema, error) {
	defs := map[string]*jsonschema.Schema{}
	lazy, err := jsonschema.For[LazyData](nil)
	if err != nil {
		return nil, err
	}
	defs["lazy"] = lazy

	var branches []*jsonschema.Schema
	for _, typ := range core.ComponentTypes() {
		t, ok := dataTypes[typ]
		if !ok {
			return nil, fmt.Errorf("%s hat keinen Data-Struct in dataTypes", typ)
		}
		s, err := jsonschema.ForType(t, &jsonschema.ForOptions{TypeSchemas: map[reflect.Type]*jsonschema.Schema{
			// Kind-Komponenten (card, section, tabs …) prüft das Schema wie jede andere Komponente.
			reflect.TypeFor[core.ComponentJSON](): {Ref: "#/$defs/component"},
		}})
		if err != nil {
			return nil, fmt.Errorf("%s: %w", typ, err)
		}
		for _, p := range s.Properties {
			// *core.ComponentJSON wird zu {type: [null], $ref}: beides zugleich passt auf keinen Wert.
			if p.Ref != "" && slices.Contains(p.Types, "null") {
				*p = jsonschema.Schema{AnyOf: []*jsonschema.Schema{{Type: "null"}, {Ref: p.Ref}}}
			}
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
	defs["component"] = &jsonschema.Schema{OneOf: branches}
	return &jsonschema.Schema{
		Schema: "https://json-schema.org/draft/2020-12/schema",
		Title:  "xiri component",
		Defs:   defs,
		Ref:    "#/$defs/component",
	}, nil
}

func envelope(typ, data *jsonschema.Schema) *jsonschema.Schema {
	return &jsonschema.Schema{
		Type:       "object",
		Properties: map[string]*jsonschema.Schema{"type": typ, "data": data},
		Required:   []string{"type", "data"},
	}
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
