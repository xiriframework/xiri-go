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
	"slices"
	"strings"
	"testing"
	"time"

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
	"github.com/xiriframework/xiri-go/component/url"
	"github.com/xiriframework/xiri-go/form/builder"
	"github.com/xiriframework/xiri-go/form/field"
	"github.com/xiriframework/xiri-go/protocol"
	"github.com/xiriframework/xiri-go/types/locale"
)

var update = flag.Bool("update", false, "Golden-Dateien neu schreiben")

// fixtures: Name = Dateiname ohne .json. Pflicht-Fixture je Typ heißt wie der Typ,
// weitere Varianten <type>--<variante>.
var fixtures = []struct {
	name string
	c    core.Component
}{
	{"stat", stat.New(42, "Geräte").Icon("devices")},
	{"stat--voll", stat.New("98 %", "Verfügbarkeit").Icon("speed").IconColor("success").SetTrend(1.5, stat.TrendUp).
		Prefix("≈").Suffix(" %").Color("primary").Reference("Vormonat").Link(url.NewUrl("/Verfuegbarkeit")).Compact()},
	{"stat--url", stat.New(0, "Geräte").SetURL(url.NewUrl("/api/Stat/Geraete")).WithReload(true)},
	{"card", card.NewCard(core.CardTypeTable, nil, "Übersicht", nil, nil, nil, false, false, nil).
		Add(stat.New(7, "Offen"))},

	// Data Entry
	{"form", form.NewForm(fields(), url.NewUrl("/api/Geraet/Save"), nil,
		[]*button.Button{button.NewSimpleFormButton("Speichern", url.NewUrl("/api/Geraet/Save"))}, nil, nil)},
	{"query", query.NewQueryWithFields(fields(), url.NewUrl("/api/Geraet/Liste"), nil, nil, nil)},
	{"stepper", mustStepper()},
	{"form--voll", form.NewForm(fields(), url.NewUrl("/api/Geraet/Save"), new("Gerät bearbeiten"), nil, new("xcol-6"), nil)},
	{"query--voll", query.NewQueryWithFields(fields(), url.NewUrl("/api/Geraet/Liste"),
		button.NewButtonLine("right", nil).Add(button.NewSimpleLinkButton("Neu", url.NewUrl("/Geraet/Neu"), core.ColorPrimary)),
		new("geraete"), map[string]any{"mandant": 1}).Add(stat.New(6, "Sechs"), nil).Collapsed(true).
		ShowActiveFilters(true).ShowResultCount(true).WithDisplay("xcol-6")},

	// Data Display
	{"table", geraeteTabelle()},
	{"table--voll", tabelleVoll()},
	{"table--url", tabelleURL()},
	{"links", links.New().Header("Weiterführend").
		Add(button.NewSimpleLinkButton("Dokumentation", url.NewUrl("/Doku"), core.ColorPrimary))},
	{"list", list.NewList(nil, nil).AddSection(list.NewListSection(nil, nil).
		AddItem(list.NewSimpleListSectionItem("Gerät 1", "online", url.NewUrl("/Geraet/1"), "devices", core.ColorSuccess)))},
	{"infopoint", info.NewInfoPoint("Seriennummer", "tag", "primary", nil, nil, nil, nil, nil, nil).WithSubtext("SN-4711")},
	{"imagetext", imagetext.New("/assets/sample-preview.svg", "Vorschau des Berichts").Header("Bericht")},
	{"infotext", info.NewInfoText("Daten werden stündlich aktualisiert.", nil)},
	{"markdown", markdown.New("## Hinweis\n\nDas ist **fett** und `code`.")},
	{"html", layout.NewHtml("<p>Freies <b>HTML</b></p>", nil)},
	{"stat-grid", statgrid.New().Title("Kennzahlen").Columns(2).Add(stat.New(12, "Online")).Add(stat.New(3, "Offline"))},
	{"multi-stat", multistat.New().Title("Flotte").Add(stat.New(40, "Fahrzeuge")).Add(stat.New("98 %", "Verfügbar"))},
	{"description-list", descriptionlist.New().Add("Hersteller", "ACME").Done().Add("Baujahr", "2024").Done()},
	{"timeline", zeitstrahl()},
	{"chat", unterhaltung()},

	// Layout & Navigation
	{"header", layout.NewHeader("Geräte", core.ColorPrimary, nil, nil)},
	{"buttonline", button.NewButtonLine("right", nil).Add(button.NewSimpleCloseButton("Schließen"))},
	{"tabs", tabs.NewTabs().AddTab(tabs.NewTab("Allgemein").AddContent(stat.New(1, "Eins"))).
		AddTab(tabs.NewTab("Details").AddContent(stat.New(2, "Zwei")))},
	{"expansion", expansion.NewExpansion().AddPanel(expansion.NewPanel("Details").AddContent(stat.New(3, "Drei")))},
	{"toolbar", toolbar.New().Title("Geräte").Icon("devices")},
	{"section", section.New().Title("Abschnitt").Add(stat.New(4, "Vier"))},
	{"page-header", pageheader.New("Geräte").Subtitle("Alle registrierten Geräte")},
	{"divider", layout.NewDivider().Text("Details")},
	{"spacer", layout.NewSpacer(nil)},
	{"container", layout.NewContainer(nil).Add(stat.New(5, "Fünf"))},

	// Feedback & Status
	{"status", status.New("Online").Tone(status.ToneSuccess)},
	{"callout", callout.New("info", "Wartung am Freitag ab 18 Uhr.").Title("Hinweis")},
	{"empty-state", emptystate.New("inbox", core.ColorPrimary, "Keine Einträge").WithDescription("Lege ein Gerät an.")},
	{"progress", progress.NewProgress(3, 10, "Schritte")},
	{"multiprogress", progress.NewMultiProgress("Status", 3, false, nil).
		AddLine("Offen", 3, core.ColorWarning, nil).AddLine("Erledigt", 7, core.ColorSuccess, nil)},
	{"status--voll", status.New("Wartung").Tone(status.ToneWarning).Variant(status.VariantDot).Icon("build").
		Hint("Seit 10 Uhr").AriaLabel("Status: Wartung")},
	{"callout--voll", callout.New("warning", "Zertifikat läuft ab.").Title("Achtung").Icon("warning").
		AddAction(button.NewSimpleLinkButton("Erneuern", url.NewUrl("/Zertifikat"), core.ColorPrimary)).Dismissible().Compact()},
	{"empty-state--voll", emptystate.New("inbox", core.ColorPrimary, "Keine Einträge").WithDescription("Lege ein Gerät an.").
		WithButton(button.NewSimpleLinkButton("Gerät anlegen", url.NewUrl("/Geraet/Neu"), core.ColorPrimary)).WithDisplay("xcol-6")},
	{"progress--voll", progress.NewProgress(0, 0, "Import").Color(core.ColorSuccess).Indeterminate().WithDisplay("xcol-6")},
	{"progress--url", progress.NewProgress(0, 0, "Import").SetURL(url.NewUrl("/api/Import/Fortschritt")).WithReload(true)},
	{"multiprogress--voll", progress.NewMultiProgress("Status", 1, true, nil).AddLine("Offen", 3, core.ColorWarning, nil).
		AddLine("Erledigt", 7, core.ColorSuccess, nil).AddTotal("Gesamt", nil, core.ColorPrimary, nil).Compact().WithDisplay("xcol-6")},
	{"multiprogress--url", progress.NewMultiProgress("Status", 3, false, nil).SetURL(url.NewUrl("/api/Status/Verteilung"))},
	{"card--voll", card.NewCardList("Details", card.NewCardListContent([]card.CardListContentLine{{Name: "Status", Content: "Aktiv"}})).
		WithHeaderSub("Gerät 1").WithHeaderIcon("info").WithHeaderIconColor("primary").WithTranslate(true).WithForceMinWidth(true).
		WithTableHeader().ButtonTop(button.NewSimpleLinkButton("Bearbeiten", url.NewUrl("/Geraet/1/Edit"), core.ColorPrimary)).
		ButtonBottom(button.NewSimpleLinkButton("Alle", url.NewUrl("/Geraet"), core.ColorPrimary)).WithCollapsed(true).
		WithMaxHeight("300px").WithPadding("sm").WithFlat(true).WithDisplay("xcol-6")},
	{"card--url", card.NewCard(core.CardTypeTable, nil, "Übersicht", nil, nil, nil, false, false, nil).
		SetURL(url.NewUrl("/api/Card/Uebersicht")).WithReload(true).WithCollapsible(true)},
	{"card--inhalt", card.NewCard(core.CardType("text"), "Freier Inhalt", "Notiz", nil, nil, nil, false, false, nil)},
	{"links--voll", links.New().Header("Weiterführend").HeaderSub("Hilfe").HeaderIcon("link", core.ColorPrimary).Compact().
		Add(button.NewSimpleLinkButton("Dokumentation", url.NewUrl("/Doku"), core.ColorPrimary)).WithDisplay("xcol-6")},
	{"list--voll", list.NewList(nil, nil).AddSection(list.NewListSection(nil, nil).WithName("Favoriten").
		AddItem(list.NewSimpleListSectionItem("Gerät 1", "online", url.NewUrl("/Geraet/1"), "devices", core.ColorSuccess).
			WithIconSet("material").WithFavorite(true, url.NewUrl("/api/Favorit/1"), "Favorit"))).WithDisplay("xcol-6")},
	{"list--url", list.NewList(nil, nil).SetURL(url.NewUrl("/api/Liste")).WithReload(true)},
	{"infopoint--voll", info.NewInfoPoint("Seriennummer", "tag", "primary", nil, nil, nil, nil, nil, nil).WithSubtext("SN-4711").
		WithUrl("/Geraet/1").WithUrlParams(map[string]string{"tab": "info"}).WithIconSet("material").WithDense(true).Compact().
		WithHtml().WithDisplay("xcol-6")},
	{"imagetext--voll", imagetext.New("/assets/sample-preview.svg", "Vorschau des Berichts").Header("Bericht").HeaderSub("Mai").
		HeaderIcon("image", core.ColorPrimary).Compact().WithDisplay("xcol-6")},
	{"infotext--voll", info.NewInfoText("Daten werden <b>stündlich</b> aktualisiert.", nil).WithHtml().WithDisplay("xcol-6")},
	{"stat-grid--voll", statgrid.New().Title("Kennzahlen").Columns(3).Add(stat.New(12, "Online").Icon("wifi")).WithDisplay("xcol-6")},
	{"stat-grid--url", statgrid.New().Title("Kennzahlen").Columns(2).SetURL(url.NewUrl("/api/Kennzahlen")).WithReload(true)},
	{"multi-stat--voll", multistat.New().Title("Flotte").Icon("local_shipping").IconColor("primary").VerticalItems().
		Add(stat.New(40, "Fahrzeuge")).WithDisplay("xcol-6")},
	{"multi-stat--url", multistat.New().Title("Flotte").Icon("local_shipping").IconColor("primary").VerticalItems().
		SetURL(url.NewUrl("/api/Flotte")).WithReload(true)},
	{"description-list--voll", descriptionlist.New().Columns(2).Layout("stacked").WithDisplay("xcol-6").
		Add("Handbuch", "/Doku/Handbuch").Icon("menu_book").Color(core.ColorPrimary).Type("link").Done()},
	{"timeline--voll", zeitstrahlVoll()},
	{"chat--voll", chatVoll()},
	{"header--voll", layout.NewHeader("Geräte", core.ColorPrimary, nil, nil).WithSize("h2").WithDisplay("xcol-6")},
	{"buttonline--voll", button.NewButtonLine("left", nil).Add(button.NewSimpleCloseButton("Schließen")).WithDisplay("xcol-6")},
	{"tabs--voll", tabs.NewTabs().AddTab(tabs.NewTab("Allgemein").WithIcon("info").WithDisabled(false).WithLazy(true).
		WithUnload(true).WithNoPadding(true).AddContent(stat.New(1, "Eins"))).AddTab(tabs.NewTab("Leer")).
		WithSelectedIndex(1).WithDynamicHeight(true).WithAnimationDuration("200ms").WithLazy(true).WithUnload(true).
		WithHeaderPosition(core.TabHeaderPositionBelow).WithAlignTabs(core.TabAlignmentCenter).WithStretchTabs(true).
		WithDisplay("xcol-6")},
	{"expansion--voll", expansion.NewExpansion().AddPanel(expansion.NewPanel("Details").WithDescription("Gerät 1").
		WithIcon("info").WithDisabled(false).WithExpanded(true).WithLazy(true).WithUnload(true).
		Buttons(button.NewButtonLine("right", nil).Add(button.NewSimpleLinkButton("Bearbeiten", url.NewUrl("/Geraet/1/Edit"), core.ColorPrimary))).
		AddContent(stat.New(3, "Drei"))).AddPanel(expansion.NewPanel("Verlauf").SetURL(url.NewUrl("/api/Geraet/1/Verlauf"))).
		WithMulti(true).WithDisplayMode(core.ExpansionDisplayModeFlat).WithTogglePosition(core.ExpansionTogglePositionBefore).
		WithHideToggle(true).WithLazy(true).WithUnload(true).WithDisplay("xcol-6")},
	{"toolbar--voll", toolbar.New().Title("Geräte").Icon("devices").Search(nil).
		Buttons(button.NewButtonLine("right", nil).Add(button.NewSimpleLinkButton("Neu", url.NewUrl("/Geraet/Neu"), core.ColorPrimary))).
		WithDisplay("xcol-6")},
	{"toolbar--suche", toolbar.New().Search(new("Gerät suchen"))},
	{"section--voll", section.New().Title("Abschnitt").Subtitle("Unterzeile").Icon("folder", core.ColorPrimary).Collapsible(false).
		Buttons(button.NewButtonLine("right", nil).Add(button.NewSimpleLinkButton("Mehr", url.NewUrl("/Mehr"), core.ColorPrimary))).
		Add(stat.New(4, "Vier")).WithDisplay("xcol-6")},
	{"page-header--voll", pageheader.New("Geräte").Subtitle("Alle registrierten Geräte").Icon("devices", core.ColorPrimary).
		Buttons(button.NewButtonLine("right", nil).Add(button.NewSimpleLinkButton("Neu", url.NewUrl("/Geraet/Neu"), core.ColorPrimary))).
		WithDisplay("xcol-6")},
	{"divider--voll", layout.NewDivider().Text("Details").Icon("info").Spacing("large").WithDisplay("xcol-6")},
	{"container--voll", layout.NewContainer(new("xcol-6")).Add(stat.New(5, "Fünf")).Add(layout.NewSpacer(nil))},

	// Charts
	{"barchart", barchart.New("umsatz").Title("Umsatz").Bar("Jan", 10).Bar("Feb", 12)},
	{"linechart", linechart.New("verlauf").XLabels("Jan", "Feb", "Mär").Line("Umsatz", []float64{1, 3, 2}).Done()},
	{"piechart", piechart.New("anteil").Slice("A", 3, core.ColorPrimary).Slice("B", 1, core.ColorSuccess)},
	{"gaugechart", gaugechart.New("auslastung").Value(42).Range(0, 100).Label("Auslastung")},
	{"bulletchart", bulletchart.New("ziel").Value(70).Target(80).Max(100).Label("Ziel")},
	{"heatmap", heatmap.New("last").XLabels("Mo", "Di").YLabels("Früh", "Spät").Cell(0, 0, 1).Cell(1, 1, 4)},
	{"calendar", calendar.New("tage").Year("2026").Cell("2026-01-05", 3).Cell("2026-01-06", 5)},
	{"tree", tree.New("org").Root(tree.NewNode("Firma").AppendChild(tree.NewNode("Werk").WithValue(1)))},
	{"sankey", sankey.New("fluss").Node("Quelle", core.ColorPrimary).Node("Ziel", core.ColorSuccess).Link("Quelle", "Ziel", 5)},
	{"gantt", gantt.New("plan").Rows("Bau").Task(0, "Fundament", 1767225600000, 1767830400000, core.ColorPrimary)},
	{"radarchart", radarchart.New("profil").Indicator("Tempo", 100).Indicator("Kraft", 100).Indicator("Ausdauer", 100).
		Series("Team", core.ColorPrimary, 60, 80, 70)},
	{"scatterchart", scatterchart.New("punkte").Axes("Gewicht", "Größe").
		Series("Messung", core.ColorPrimary, scatterchart.Point{X: 70, Y: 175}, scatterchart.Point{X: 80, Y: 182})},
	{"barchart--voll", barchart.New("umsatz").Title("Umsatz").BarNamed("Jan", "Jänner", 10).Link(url.NewUrl("/Umsatz/1")).LabelText("10 €").
		Bar("Feb", 12).ShowValues().WithLabelPosition(barchart.LabelPositionInside).Horizontal().YAxis(0, 20).XLabelRotate(45).
		Color(core.ColorPrimary).Compact().WithDisplay("xcol-6")},
	{"barchart--gestapelt", barchart.New("last").Mode(barchart.ModeStacked).
		StackedBarNamed("Mo", "Montag", barchart.SegNamed(3, "Grün", core.ColorSuccess), barchart.Seg(1, core.ColorError)).
		Link(url.NewUrl("/Last/Mo")).LabelText("4h")},
	{"barchart--heatmap", barchart.New("motor").Mode(barchart.ModeHeatmap).PointNamed(1767225600000, "Start", 2).
		Link(url.NewUrl("/Motor/1")).Point(1767229200000, 1)},
	{"barchart--url", barchart.New("umsatz").SetURL(url.NewUrl("/api/Umsatz")).WithReload(true)},
	{"linechart--voll", linechart.New("verlauf").Title("Verlauf").XLabels("Jan", "Feb").Line("Ist", []float64{1, 2}).
		Color(core.ColorPrimary).Dashed().Area().Done().YAxis(0, 5).Smooth().XLabelRotate(45).Color(core.ColorSecondary).
		Compact().WithDisplay("xcol-6")},
	{"linechart--url", linechart.New("verlauf").SetURL(url.NewUrl("/api/Verlauf")).WithReload(true)},
	{"piechart--voll", piechart.New("anteil").Title("Anteil").Slice("A", 3, "").Donut().NightingaleArea().Compact().WithDisplay("xcol-6")},
	{"piechart--url", piechart.New("anteil").SetURL(url.NewUrl("/api/Anteil")).WithReload(true)},
	{"gaugechart--voll", gaugechart.New("auslastung").Title("Auslastung").Value(42).Color(core.ColorWarning).Compact().WithDisplay("xcol-6")},
	{"gaugechart--url", gaugechart.New("auslastung").SetURL(url.NewUrl("/api/Auslastung")).WithReload(true)},
	{"bulletchart--voll", bulletchart.New("ziel").Title("Ziel").Value(70).Color(core.ColorSuccess).Compact().WithDisplay("xcol-6")},
	{"bulletchart--url", bulletchart.New("ziel").SetURL(url.NewUrl("/api/Ziel")).WithReload(true)},
	{"heatmap--voll", heatmap.New("last").Title("Last").XLabels("Mo").YLabels("Früh").Cell(0, 0, 1).Range(0, 10).
		ColorRange("#eee", "#609").ShowValues().XLabelRotate(45).Compact().WithDisplay("xcol-6")},
	{"heatmap--url", heatmap.New("last").SetURL(url.NewUrl("/api/Last")).WithReload(true)},
	{"calendar--voll", calendar.New("tage").Title("Tage").Range("2026-01-01", "2026-03-31").Cell("2026-01-05", 3).MinMax(0, 10).
		ColorRange("#eee", "#060").CellSize(12).Compact().WithDisplay("xcol-6")},
	{"calendar--url", calendar.New("tage").SetURL(url.NewUrl("/api/Tage")).WithReload(true)},
	{"sankey--voll", sankey.New("fluss").Title("Fluss").Node("Quelle", "").Node("Ziel", "").Link("Quelle", "Ziel", 5).Vertical().
		Compact().WithDisplay("xcol-6")},
	{"tree--voll", tree.New("org").Title("Organisation").Root(tree.NewNode("Firma").WithValue(3).
		AppendChild(tree.NewNode("Werk").Collapse().AppendChild(tree.NewNode("Halle")))).Orient("TB").Layout("radial").
		Compact().WithDisplay("xcol-6")},
	{"sankey--url", sankey.New("fluss").SetURL(url.NewUrl("/api/Fluss")).WithReload(true)},
	{"gantt--voll", gantt.New("plan").Title("Plan").Rows("Bau").Task(0, "Fundament", 1767225600000, 1767830400000, "").
		XRange(1767225600000, 1769904000000).Compact().WithDisplay("xcol-6")},
	{"gantt--url", gantt.New("plan").SetURL(url.NewUrl("/api/Plan")).WithReload(true)},
	{"radarchart--voll", radarchart.New("profil").Title("Profil").Indicator("Tempo", 0).Series("Team", "", 60).Area().Compact().
		WithDisplay("xcol-6")},
	{"scatterchart--voll", scatterchart.New("punkte").Title("Punkte").Series("Messung", "", scatterchart.P(70, 175, "Anna")).
		Compact().WithDisplay("xcol-6")},

	// Ohne Renderer in xiri-ng: Host-Apps zeichnen tachotime per eigenem Template.
	{"tachotime", tachotime.NewTachoTime("Woche", []tachotime.TachoTimeDay{}, nil)},
	{"tachotime--voll", tachotime.NewTachoTime("Woche", []tachotime.TachoTimeDay{tachotime.NewTachoTimeDay("2026-12-14",
		1765670400, 1765756800, []tachotime.TachoTimeData{tachotime.NewTachoTimeData(1765692000, 1765699200, 3, "02:00")},
		[]tachotime.TachoTimeDriveBlock{tachotime.NewTachoTimeDriveBlock(1765692000, 1765699200, 7200,
			tachotime.NewTachoTimeDriveBlockData(7200, "02:00", "06:00", "08:00"))},
		[]tachotime.TachoTimeDriveDay{tachotime.NewTachoTimeDriveDay(1765692000, 1765699200, 0,
			tachotime.NewTachoTimeDriveDayData("02:00", "06:00", "08:00"))},
		7200, 1800, 2700, 0, 11700)}, new("xcol-6"))},
}

func fields() []map[string]any {
	f, err := builder.NewFormBuilder(nil).
		AddField(field.NewTextField("name", "Name", true, "Gerät 1")).
		AddField(field.NewIntField("anzahl", "Anzahl", false, 2)).
		BuildAddForDisplay()
	if err != nil {
		panic(err)
	}
	return f
}

func mustStepper() *stepper.Stepper {
	s, err := stepper.NewStepper(url.NewUrl("/api/Assistent"), 2, []string{"Daten", "Bestätigen"},
		[][]map[string]any{fields(), {}}, "Zurück", "Weiter", "Fertig", nil)
	if err != nil {
		panic(err)
	}
	return s
}

type geraet struct {
	ID   int64
	Name string
}

func geraeteTabelle() *table.Table[geraet] {
	b := table.NewBuilder[geraet]()
	b.TextField("name", "Name", func(g geraet) string { return g.Name })
	t := b.Build()
	t.SetData([]geraet{{1, "Gerät 1"}, {2, "Gerät 2"}})
	return t
}

type knoten struct {
	ID       int64
	ParentID int64
	Name     string
	Datum    time.Time
	Menge    int
	Status   *table.IconRef
}

var knotenIcons = table.NewIconSet()

func tabelleVoll() *table.Table[knoten] {
	online := knotenIcons.AddWithOptions("online", "check_circle", core.ColorSuccess, "Online", map[string]any{"blink": true})
	b := table.NewBuilder[knoten]()
	b.IdField("id", "ID", func(k knoten) int64 { return k.ID }).WithWidth("60px").WithMinWidth("40px").WithHint("Schlüssel").
		WithDisplay("xcol-1").AlignRight().WithHeader("Stamm").WithHeaderSpan(2).WithSticky(true)
	b.IdField("parentId", "Eltern", func(k knoten) int64 { return k.ParentID })
	b.TextField("name", "Name", func(k knoten) string { return k.Name }).WithSearch(false).WithSort(false).
		WithTextPrefix("»").WithTextSuffix("«").WithEditableChipOptions([]table.EditableChipOption{
		{Value: "a", Label: "A", Color: core.ColorPrimary}, {Value: "b", Label: "B"}}).
		WithEditableOptionsUrl("/api/Optionen").WithEditableSearchOptionsUrl("/api/Suche")
	b.DateField("datum", "Datum", func(k knoten) time.Time { return k.Datum })
	b.IntField("menge", "Menge", func(k knoten) int { return k.Menge }).WithFooterSum()
	b.InputField("notiz", "Notiz", func(k knoten) any { return "" }).WithInputType("text").WithInputRequired(true).
		WithInputLang("de").WithInputPaste(true)
	b.IconFieldFromSet("status", "Status", func(k knoten) *table.IconRef { return k.Status }, knotenIcons)
	aktionen := b.ButtonsField("aktionen", "Aktionen", func(k knoten) map[string]string { return map[string]string{"0": "/Knoten/1"} }).
		AddButton(0, table.FieldButtonActionDownload, "picture_as_pdf", core.ColorPrimary, "PDF").WithButtonTarget(0, "_blank")
	table.AddMenuEntries(aktionen, 1, "more_vert", core.ColorPrimary, "Mehr", func(k knoten) []table.MenuEntry {
		return []table.MenuEntry{{URL: "/Knoten/1/Edit"}}
	}).AddMenuItem(table.FieldButtonActionLink, "edit", core.ColorPrimary, "Bearbeiten")
	b.SetClass("knoten").SetTitle("Knoten").SetTextNoData("Keine Knoten").
		SetEmptyState(emptystate.New("inbox", core.ColorPrimary, "Leer")).SetItemsPerPage(25).SetPageSizes([]int{25, 50}).
		SetButtonsTop([]*button.TableButton{button.NewTableButton(core.ButtonActionLink, "add", url.NewUrl("/Knoten/Neu"),
			"Neu", core.ColorPrimary, false, nil)}).
		SetDense(true).SetDensity(table.DensityCompact).SetMinWidth("800px").SetQuery(true).
		SetSaveState(true).SetSaveStateId("knoten").SetSaveInput("suche").SetSaveInputUrl("/api/Suche/Speichern").
		SetBorders(true).SetBordersHeader(true).SetFlat(true).SetSelect(true).
		AddMultiEditAndDeleteButtons("/api/Knoten/Multi", "/api/Knoten/MultiDelete").
		BulkActions(button.NewTableButton(core.ButtonActionApi, "archive", url.NewUrl("/api/Knoten/Archiv"), "Archivieren",
			core.ColorPrimary, false, nil).WithSelectCount(1, 50)).SelectAllResults().StickyBulkBar().SetFooter(true).SetServerSide(true).
		SetScrollHeight("400px").SetEditUrl("/api/Knoten/Edit").SetReorderURL(url.NewUrl("/api/Knoten/Reihenfolge")).
		Tree(table.TreeConfig{IdField: "id", ParentIdField: "parentId", TreeColumn: "name", CollapseAllDefault: true,
			HideCounts: true, PersistStateKey: "knoten", AddSubURL: url.NewUrl("/Knoten/Neu?parent={id}")}).
		TreeAddSubWhen(func(k knoten) bool { return k.ParentID == 0 }).SetHasFilter(true).SetDisplay("xcol-12")
	t := b.Build()
	t.SetData([]knoten{{1, 0, "Wurzel", time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC), 3, online},
		{2, 1, "Kind", time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC), 4, nil}})
	return t
}

func tabelleURL() *table.Table[geraet] {
	b := table.NewBuilder[geraet]()
	b.TextField("name", "Name", func(g geraet) string { return g.Name })
	b.SetCsv(true).SetExcel(true)
	t := b.Build()
	t.SetURL(url.NewUrl("/api/Geraet/Liste"))
	return t
}

func zeitstrahl() *timeline.Timeline {
	tl := timeline.New()
	tl.Add("Angelegt").Description("Gerät registriert").Datetime("2026-12-01 09:00")
	tl.Add("Gewartet").Datetime("2026-12-15 14:30")
	return tl
}

func zeitstrahlVoll() *timeline.Timeline {
	tl := timeline.New().WithOrientation(core.TimelineOrientationHorizontal).WithDisplay("xcol-6")
	tl.Add("Angelegt").Description("Gerät registriert").Datetime("2026-12-01 09:00").Icon("add").IconColor("primary")
	return tl
}

func render(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	return append(b, '\n')
}

// compare vergleicht got mit testdata/<name>.json; mit -update schreibt es die Datei neu.
func compare(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name+".json")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("%s: %v (go test ./golden -update)", name, err)
		return
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s: Golden weicht ab, go test ./golden -update\n--- got\n%s", name, got)
	}
}

func TestGolden(t *testing.T) {
	for _, f := range fixtures {
		compare(t, f.name, render(t, f.c.Print(nil)))
	}
}

// meta.json trägt die Protokollversion; xiri-ng prüft sie gegen XIRI_PROTOCOL_VERSION.
func TestGoldenMeta(t *testing.T) {
	compare(t, "meta", render(t, map[string]any{"protocol": protocol.Version}))
}

// Jeder Typ, den xiri-go ausgibt, braucht eine Pflicht-Fixture mit seinem Namen.
func TestGoldenCoversAllTypes(t *testing.T) {
	byName := map[string]core.Component{}
	for _, f := range fixtures {
		byName[f.name] = f.c
	}
	var missing []string
	for _, typ := range core.ComponentTypes() {
		c, ok := byName[typ]
		if !ok {
			missing = append(missing, typ)
			continue
		}
		if got := c.Print(nil)["type"]; got != typ {
			t.Errorf("Fixture %s gibt type %v aus", typ, got)
		}
	}
	if len(missing) > 0 {
		t.Errorf("Fixture fehlt für: %s", strings.Join(missing, ", "))
	}
}

func unterhaltung() *chat.Chat {
	p := chat.NewPage("")
	p.Add("m1", "Hallo, ist das Gerät online?", time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)).From("Anna")
	p.Add("m2", "Ja, seit 8 Uhr.", time.Date(2026, 12, 18, 9, 1, 0, 0, time.UTC)).Own()
	return chat.New("/api/Chat/1").WithPage(p)
}

func chatVoll() *chat.Chat {
	p := chat.NewPage("c1").HasOlder(true).Activity("Agent arbeitet", time.Date(2026, 12, 18, 9, 2, 0, 0, time.UTC))
	p.Add("m1", "Hallo", time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)).From("Anna").Avatar("/avatar/anna.png")
	p.Add("m2", "**Ja**", time.Date(2026, 12, 18, 9, 1, 0, 0, time.UTC)).Own().Status(chat.Read).ClientID("c-1").Markdown()
	return chat.New("/api/Chat/1").WithStream("/api/Chat/1/Stream").WithPoll(5).WithPlaceholder("Nachricht").WithMaxLength(500).
		WithHeight("100%").ReadOnly().WithDisplay("xcol-6").WithPage(p)
}

// Jede Datei in testdata/ gehört zu einer Fixture: eine verwaiste Datei würde xiri-ng weiter ein
// Format rendern lassen, das Go nicht mehr ausgibt.
func TestGoldenNoOrphans(t *testing.T) {
	names := map[string]bool{"meta.json": true}
	for _, f := range fixtures {
		names[f.name+".json"] = true
	}
	files, err := filepath.Glob(filepath.Join("testdata", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if !names[filepath.Base(path)] {
			t.Errorf("%s hat keine Fixture: löschen oder Fixture ergänzen", path)
		}
	}
}

// Mit Kontext (Locale, Übersetzer) muss Print dieselben Keys ausgeben wie mit nil: das Schema beschreibt beide.
func TestPrintWithContextKeepsKeys(t *testing.T) {
	ctx := &core.UiContext{Locale: locale.De, Translate: func(key string) string { return "übersetzt:" + key }}
	keys := func(m map[string]any) []string {
		var k []string
		for key, v := range m {
			k = append(k, key)
			if data, ok := v.(map[string]any); ok && key == "data" {
				for dk := range data {
					k = append(k, "data."+dk)
				}
			}
		}
		slices.Sort(k)
		return k
	}
	for _, f := range fixtures {
		if got, want := keys(f.c.Print(ctx)), keys(f.c.Print(nil)); !slices.Equal(got, want) {
			t.Errorf("%s: Keys mit Kontext %v, ohne %v", f.name, got, want)
		}
	}
}
