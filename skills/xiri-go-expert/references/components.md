# Komponenten (component package)

Import-Basis: `"github.com/xiriframework/xiri-go/component/"`

Alle Komponenten implementieren `Component.Print(ctx *core.UiContext) map[string]any`.

Alle `type`-Werte, die xiri-go ausgibt: `core.ComponentTypes()` (sortierte Kopie; Vertrag, Test in
`component/core/types_test.go`, Gegenstück `XIRI_COMPONENT_TYPES`/`COMPONENT_CATALOG` in xiri-ng).

## Page (`component/page`)

Container für eine komplette Seite mit Breadcrumbs.

```go
p := page.NewPage()
p.Bread("Home", xurl.NewUrl("/"), false)
p.Bread("Devices", xurl.NewUrl("/devices"), false)
p.Bread("Detail", nil, false)  // letzter ohne Link
p.Add(component)               // Komponente hinzufügen
p.AddNewRow(component)          // Neue Grid-Zeile erzwingen
p.Extra("customKey", value)     // Extra-Feld am Root-Level
p.Print(ctx)
```

## PageHeader (`component/pageheader`)

Seitentitel mit optionalem Icon und Buttons.

```go
ph := pageheader.New("devices.title")
ph.Subtitle("devices.subtitle")
ph.Icon("devices", core.ColorPrimary)
ph.Buttons(buttonLine)
ph.Print(ctx)
```

## Card (`component/card`)

Karte mit Header, Content und Buttons.

```go
// Table-Card
c := card.NewCard(core.CardTypeTable, tableComponent, "devices.list", nil, nil, nil, true, false, nil)
c.ButtonTop(addButton)                   // Icon-Buttons rechts im Card-Header
c.ButtonBottom(saveButton)               // Buttons unter dem Inhalt
c.WithHeaderSub("Stand 08:12")           // Untertitel
c.WithHeaderIcon("router")               // Material-Icon links im Header
c.WithHeaderIconColor("primary")         // Farbe des Header-Icons
c.WithTranslate(false)                   // Header nicht übersetzen (Default: true)
c.WithCollapsible(true)
c.WithCollapsed(true)                    // startet eingeklappt, macht die Card automatisch einklappbar
c.WithMaxHeight("400px")
c.WithFlat(true)                          // rahmenlos: kein Schatten/Hintergrund/Radius (s. u.)
c.Print(ctx)

// List-Card
c := card.NewCardList("info.title", cardListContent)
c.Print(ctx)

// AJAX-Card (lädt sich komplett von URL: Titel, Buttons, Inhalt)
c := card.NewCard(core.CardTypeTable, nil, "devices.list", nil, nil, nil, true, false, nil)
c.SetURL(xurl.NewUrl("/api/devices/table"))
c.WithReload(true)                       // nur mit SetURL; ohne warnt Print per slog.Warn
c.Print(ctx)
// Endpoint: fertige Card bauen und wc.Data(card) liefern → {"card": {...}}
```

**Nachladbares Panel (`refresh: "panel"`):** Eine Card mit `SetURL` ist ein Panel. Der Endpoint liefert
`card.DataResponse(ctx)` (Envelope `{"card": …}`, ab xiri-go 0.3.10); gibt ein Button oder eine Tabellenaktion
in der Card `response.NewReturnRefreshPanel()` zurück, lädt das Frontend nur diese Card neu — Titel, Buttons und
Inhalt, die restliche Seite bleibt stehen. Buttons dürfen im Header, unten oder in verschachtelten Komponenten
liegen. Muster: `patterns.md` §6b, Response: `responses.md` → ReturnRefreshPanel. Braucht xiri-ng >= 0.4.10.

**Spalten-Header bei Tabellen-Cards** (`CardTypeTable`) standardmäßig aus. Opt-in via `.WithTableHeader()` — gleicher Name wie auf `Dialog`, no-op für Nicht-Tabellen-Cards:

```go
c := card.NewCardList("Übersicht", content).WithTableHeader()
```

### Rahmenlose Card (`WithFlat`) — Card als Inhalt eines Expansion-Panels

`WithFlat(true)` entfernt Schatten, Hintergrund und Radius, auch am Card-Header. Der Header wird nur
gerendert, wenn er Inhalt hat (Titel, Untertitel, Icon, `ButtonTop`, Collapsible, Reload) — für eine
Card ohne eigenen Titel also einfach `""` als Header übergeben. Typischer Einsatz: Key/Value-Liste als
Inhalt eines Expansion-Panels, dessen Titel und Buttons schon im Panel-Header stehen (siehe
[Expansion](#expansion-componentexpansion)). Wirkt auch im AJAX-Pfad (`SetURL`). Braucht xiri-ng >= 0.4.8.

```go
content := card.NewCardListContent([]card.CardListContentLine{
    {Name: "IMEI", Content: "862272080384789"},
    {Name: "Eingebaut", Content: "seit 15.04.2026"},
})
inner := card.NewCardList("", content).WithFlat(true).WithDisplay("xcol xcol-md-12")
```

`WithDisplay("xcol xcol-md-12")` ist nötig, weil `xiri-dyncomponent` Cards sonst nur `xcol-md-6 xcol-xl-4`
breit rendert — im Panel wäre die Tabelle dann ein Drittel breit.

### CardListContent

```go
content := card.NewCardListContent([]card.CardListContentLine{
    {Name: "Name", Content: "Device 1"},
    {Name: "Status", Content: "Online"},
})
content.SetDense(true)
```

### CardListField (custom fields)

```go
content := card.NewCardListContentFields(
    []card.CardListField{{ID: "name", Name: "Name", Format: "text"}, {ID: "status", Name: "Status", Format: "html"}},
    []map[string]interface{}{{"name": "Device 1", "status": "Online"}},
)
```

### Multi-Component Card (Card.Add)

Eine Card kann mehrere beliebige Sub-Components in einem xcol-Grid hosten — Card-Header bleibt darüber. Sobald `Add(...)` mindestens einmal aufgerufen wurde, ignoriert das Frontend `content`/`fields` und rendert stattdessen die Sub-Components via `xiri-dyncomponent`. Layout pro Component via `WithDisplay("xcol-…")`.

```go
c := card.NewCard(core.CardTypeTable, nil, "Activity", nil, ptr("show_chart"), ptr("primary"), false, false, nil)
c.WithPadding("md").                                           // Innen-Padding (Token oder CSS-Wert)
  Add(barchart.New("activity").Mode(barchart.ModeSimple).
        BarNamed("M", "Monday", 3).BarNamed("T", "Tuesday", 9). /* ... */
        Compact().                                              // ohne eigene mat-card-Hülle
        WithDisplay("xcol-12")).
  Add(stat.New("18h", "Today").Compact().WithDisplay("xcol-6")).
  Add(stat.New("32h", "Last 7 days").Compact().WithDisplay("xcol-6"))
```

`Add(component)` akzeptiert jeden `core.Component` (Stat, BarChart, DescriptionList, Timeline, …). Der `cardType`-Parameter ist im Multi-Component-Modus irrelevant — `core.CardTypeTable` als Platzhalter ist OK.

#### `Card.WithPadding(value string)`

Innen-Padding der Sub-Components-Fläche im Multi-Component-Modus.

- **Tokens:** `"xs" | "sm" | "md" | "lg" | "xl"` — gemappt auf `--xiri-spacing-*` (xs=4, sm=8, md=16, lg=24, xl=32 px).
- **Freier CSS-Wert:** `"16px"`, `"1rem"`, `"var(--xiri-spacing-md)"`.
- **Default:** `"md"` (16 px).
- **xs-Viewport (<576 px) IMMER 8 px** — der konfigurierte Wert greift erst ab `sm`. Wirkt nicht im Tabellen-Modus (CardListContent / fields), dort bleibt das Padding wie zuvor.

#### `Compact()` auf Sub-Components

Folgende Components zeichnen *standardmäßig* eine eigene mat-card. Im Multi-Component-Modus erzeugt das einen Card-in-Card-Look. `Compact()` lässt die innere mat-card weg und zeigt den Inhalt flach:

| Komponente | Compact-Methode |
| --- | --- |
| `stat.Stat` | `s.Compact()` |
| `barchart.BarChart` | `bc.Compact()` |
| `imagetext.ImageText` | `it.Compact()` |
| `info.InfoPoint` | `ip.Compact()` |
| `links.Links` | `l.Compact()` |
| `progress.MultiProgress` | `mp.Compact()` |

Umgekehrt — eine **Card selbst** als flacher Inhalt in einem anderen Container (Expansion-Panel, Tab) —
ist `Card.WithFlat(true)`, siehe oben. Für eine **Tabelle** an derselben Stelle: `TableBuilder.SetFlat(true)`,
siehe `references/tables.md`.

## Stat (`component/stat`)

Einzelne Statistik-Kachel.

```go
s := stat.New("42", "devices.total")
s.Icon("devices")
s.IconColor(string(core.ColorPrimary))
s.Suffix("km")
s.SetTrend(5.2, stat.TrendUp)
s.Print(ctx)

// AJAX-Stat
s := stat.New("", "devices.total")
s.SetURL(xurl.NewUrl("/api/stats/devices"))
s.WithReload(true)

// Compact-Stat (für Multi-Component-Cards)
// Skipt die eigene mat-card-Hülle und nutzt kleinere Schrift, damit Stats
// flach in einer äußeren Card sitzen (kein Card-in-Card-Look).
s := stat.New("18h", "Today").Compact().WithDisplay("xcol-6")
```

## StatGrid (`component/statgrid`)

Grid-Layout für mehrere eigenständige Stat-**Karten**.

> **Für zusammengehörige Zahlen → `MultiStat` (siehe unten), nicht StatGrid.**
> StatGrid ist für separate, je-für-sich-stehende KPIs. Ein Satz verwandter
> Kennzahlen (z. B. „offen / läuft / fertig") gehört in **eine** MultiStat-Karte.

```go
sg := statgrid.New()
sg.Title("dashboard.stats")
sg.Columns(3)
sg.Add(stat.New("42", "devices.total").Icon("devices"))
sg.Add(stat.New("3", "devices.offline").Icon("warning").IconColor(string(core.ColorError)))
sg.Add(stat.New("98%", "devices.uptime").Icon("check_circle").IconColor(string(core.ColorSuccess)))
sg.Print(ctx)
```

## MultiStat (`component/multistat`)

> **Standard für mehrere zusammengehörige Zahlen.** Baue **nicht** mehrere `stat`
> nebeneinander (eigene `xcol`-Spalten) und **kein** `StatGrid` mit N Karten, wenn
> die Zahlen inhaltlich zusammengehören — nimm **ein** `MultiStat`. Das ist
> kompakter, hat einen gemeinsamen Header, ist responsiv (Items brechen auf
> schmalen Breiten sauber um) und liest sich als eine Kennzahlen-Einheit.

Mehrere Kennzahlen in **einer** Karte — je mit eigener Farbe/Icon/Trend, unter
gemeinsamem Header (Titel + Kopf-Icon). Anders als `StatGrid` (N separate Karten)
sitzen alle Items nebeneinander in derselben Karte. Item-Typ ist `*stat.Stat` —
alle stat-Setter (`Icon`, `Color`, `Prefix`, `Suffix`, `SetTrend`, `Link`) gelten pro Zahl.

```go
ms := multistat.New()
ms.Title("dashboard.orders.today")
ms.Icon("shopping_cart")
ms.IconColor("primary")
ms.Add(stat.New(12, "orders.open").Icon("inventory").Color("orange"))
ms.Add(stat.New(8, "orders.running").Icon("sync").Color("blue"))
ms.Add(stat.New(45, "orders.done").Icon("check_circle").Color("green").SetTrend(5, stat.TrendUp))
ms.Print(ctx)
```

Farbe/IconColor sind hier freie Strings (wie bei `stat`), nicht `core.Color`.
Header (`Title`/`Icon`/`IconColor`) ist optional — ohne rendert die Karte nur die
Zahlen. Items werden standardmäßig **horizontal** angeordnet (Icon links neben
Wert/Label); `VerticalItems()` stapelt sie stattdessen (Icon oben).

**AJAX-Nachladen** (`SetURL` + `WithReload`, wie `card`): Items werden vom Backend
geladen, Header bleibt sofort sichtbar, `WithReload(true)` zeigt einen Reload-Button.

```go
ms := multistat.New().Title("Live-Kennzahlen").Icon("monitoring").IconColor("accent")
ms.SetURL(c.apiUrl("multistat", "live"))   // Frontend lädt Items per POST
ms.WithReload(true)
// Endpoint liefert die Items via ms.DataResponse(ctx) bzw. wc.Data(ms)
```

**Klickbare Zahl** (`stat.Link`): macht einen Wert zu einem SPA-Navigations-Link
(inkl. Query-Parametern). Unterscheidet sich von `stat.SetURL` (= AJAX-Datenquelle).

```go
ms.Add(stat.New(12, "Offen").Icon("inventory").Color("orange").
    Link(xurl.NewUrl("/Orders/Table?status=open")))
```

## Tabs (`component/tabs`)

Tab-Container.

```go
t := tabs.NewTabs()

tab1 := tabs.NewTab("tab.overview").WithIcon("info")
tab1.AddContent(overviewComponent)
t.AddTab(tab1)

tab2 := tabs.NewTab("tab.details").WithLazy(true).WithNoPadding(true)   // Content on-demand, randloser Body
tab2.AddContent(detailComponent)
t.AddTab(tab2)

// Chain-Methoden auf *Tabs:
t.WithSelectedIndex(0)
t.WithDynamicHeight(true)                                   // Höhe an Content anpassen
t.WithAnimationDuration("300ms")
t.WithLazy(true)                                             // Default-Lazy für alle Tabs
t.WithUnload(true)                                           // Content bei Tab-Wechsel zerstören
t.WithHeaderPosition(core.TabHeaderPositionAbove)            // Above | Below
t.WithAlignTabs(core.TabAlignmentStart)                      // Start | Center | End
t.WithStretchTabs(true)                                      // Volle Breite
t.WithDisplay("xcol-md-12")

t.Print(ctx)
```

Tab-Chain-Methoden: `.WithIcon(string)`, `.WithDisabled(bool)`, `.WithLazy(bool)` (override), `.WithUnload(bool)` (override), `.WithNoPadding(bool)` (Default false; entfernt nur das Padding des eigenen Tab-Bodys, nicht das umgebender Cards oder verschachtelter Tabs; für bündige Inhalte wie Tabellen — Cards brauchen das Padding, sonst werden ihre Schatten abgeschnitten; braucht xiri-ng >= 0.4.7), `.AddContent(core.Component)`.

## Expansion (`component/expansion`)

Akkordeon-Panels.

```go
e := expansion.NewExpansion()

panel := expansion.NewPanel("section.general").
    WithIcon("settings").
    WithDescription("Allgemeine Einstellungen").
    WithExpanded(true).                                      // Initial offen
    Buttons(button.NewButtonLine("small", nil).              // Aktions-Buttons rechts im Panel-Header
        Add(button.NewDialogButton("map", xurl.NewUrl("/gps/map"), core.ColorPrimary,
            core.ButtonTypeIcon, "Karte", false, nil, nil))) // Icon-Button: text = Icon-Name, hint = Pflicht
panel.AddContent(formComponent)
e.AddPanel(panel)

// Chain-Methoden auf *Expansion:
e.WithMulti(true)                                            // mehrere Panels gleichzeitig offen
e.WithDisplayMode(core.ExpansionDisplayModeDefault)          // Default | Flat
e.WithTogglePosition(core.ExpansionTogglePositionBefore)     // Before | After (Pfeil-Position)
e.WithHideToggle(false)                                      // true versteckt den Expand-Pfeil
e.WithLazy(true)                                             // Panel-Content on-demand
e.WithUnload(true)                                           // Content bei Close zerstören
e.WithDisplay("xcol-md-12")

e.Print(ctx)
```

Panel-Chain-Methoden: `.WithDescription(string)`, `.WithIcon(string)`, `.WithDisabled(bool)`, `.WithExpanded(bool)`,
`.WithLazy(bool)` (override), `.WithUnload(bool)` (override), `.Buttons(*button.ButtonLine)` (Header-Buttons, wie
`Section.Buttons`; braucht xiri-ng >= 0.4.8), `.AddContent(core.Component)`, `.SetURL(*url.Url)` (nachladbares Panel,
s. u.; braucht xiri-ng >= 0.4.10).

### Nachladbares Panel (`SetURL`) — Panel mit eigener URL und `RefreshPanel`

Ein Panel mit `SetURL` druckt nur seine Shell (Titel, Icon, Flags, `url`, leeres `data`); das Frontend lädt es
per POST von dieser URL. Der Endpoint liefert `panel.DataResponse(ctx)` → `{"panel": {…}}` mit Titel,
Beschreibung, Icon, **Header-Buttons** und Inhalt. Gibt ein Header-Button, ein Button im Inhalt oder eine
Tabellenaktion im Panel `response.NewReturnRefreshPanel()` zurück, lädt genau dieses Panel neu — die anderen
Panels und die Seite bleiben stehen. `expanded`/`disabled`/`lazy`/`unload` kommen weiterhin aus der Page-Shell.

```go
// Page: Shell
p := expansion.NewPanel("Versicherung").WithIcon("shield").WithExpanded(true).
    SetURL(c.apiUrl("Vehicle", id, "Panel", "Insurance"))
e := expansion.NewExpansion().WithMulti(true).AddPanel(p)

// Panel-Endpoint: komplettes Panel, wc.Data serialisiert DataResult.Body
func (c *Controller) InsurancePanel(ctx echo.Context) error {
    wc := webcontext.GetWebContext(ctx)
    panel := expansion.NewPanel("Versicherung").WithIcon("shield").
        Buttons(button.NewButtonLine("small", nil).
            Add(button.NewSimpleDialogButton("Bearbeiten", c.apiUrl("Vehicle", id, "Insurance", "Edit"), core.ColorPrimary))).
        AddContent(card.NewCardList("", content).WithFlat(true).WithDisplay("xcol xcol-md-12"))
    return wc.Data(panel)
}

// Dialog-Submit
return wc.Component(response.NewReturnRefreshPanel().WithMessage("Gespeichert", response.MessageSuccess))
```

Vollständiges Muster: `patterns.md` §7c. Für Cards gilt dasselbe mit `Card.SetURL` (`{"card": …}`).

### Panel mit Header-Buttons + rahmenloser Card (statt Card-in-Panel)

**Nicht** eine Card mit `ButtonTop` in ein Panel legen — das ergibt doppelten Titel und Card-Schatten im
Panel. Stattdessen: Buttons an das Panel, Inhalt als `WithFlat(true)`-Card ohne Header.

```go
content := card.NewCardListContent([]card.CardListContentLine{
    {Name: "IMEI", Content: "862272080384789"},
    {Name: "Eingebaut", Content: "seit 15.04.2026"},
    {Name: "Box-Status", Content: "Ja (Status 1)"},
})

p := expansion.NewPanel("GPS-Einbau").
    WithIcon("gps_fixed").
    WithExpanded(true).
    Buttons(button.NewButtonLine("small", nil).
        // Icon-Button: bei ButtonTypeIcon ist "text" der Icon-Name, "hint" der Accessible Name (Pflicht);
        // die letzten drei Parameter sind disabled, tabIndex (*int), options (map[string]any)
        Add(button.NewDialogButton("map", xurl.NewUrl("/gps/map"), core.ColorPrimary,
            core.ButtonTypeIcon, "Karte", false, nil, nil)).
        // Text-Button geht genauso:
        Add(button.NewSimpleLinkButton("Bearbeiten", xurl.NewUrl("/gps/edit"), core.ColorPrimary))).
    AddContent(card.NewCardList("", content).WithFlat(true).WithDisplay("xcol xcol-md-12"))

e := expansion.NewExpansion().WithMulti(true).AddPanel(p)
```

Klick, Enter und Space auf einem Header-Button führen nur die Button-Aktion aus, das Panel klappt nicht
um. `WithDisabled(true)` am Panel sperrt nur den Toggle, nicht die Buttons — die sperrt man am Button.
Header-Buttons sind auch bei geschlossenem Panel sichtbar; `WithAutoLoad` feuert deshalb sofort.

### Tabelle als Panel-Inhalt (`SetFlat`)

Eine Tabelle bringt normalerweise ihre eigene mat-card mit Schatten mit — im Panel ist das ein Rahmen im
Rahmen. `TableBuilder.SetFlat(true)` nimmt Elevation, Hintergrund, Radius und das untere Außen-Margin weg;
das Panel halbiert dann zusätzlich seinen Seitenabstand. Braucht xiri-ng >= 0.4.9.

```go
tb := table.NewBuilder[Device]()
tb.TextField("name", "device.name", func(d Device) string { return d.Name })
tb.TextField("imei", "device.imei", func(d Device) string { return d.IMEI })
tb.SetFlat(true)                      // kein eigener Rahmen — das Panel liefert ihn
tb.SetDensity(table.DensityCompact)
tb.SetPagination(false)
tb.SetSearch(false)                   // ohne Titel/Suche/Buttons bleibt die Header-Leiste ganz weg

tbl := tb.Build()
tbl.SetData(devices)

e := expansion.NewExpansion().
    WithMulti(false).
    WithUnload(true).                 // Tabelle beim Schließen aus dem DOM nehmen
    AddPanel(expansion.NewPanel("Standort Wien").
        WithIcon("place").
        WithDescription("3 Geräte").
        AddContent(tbl))
```

Anders als bei der Card braucht die Tabelle **kein** `WithDisplay("xcol-md-12")` — `xiri-dyncomponent`
rendert Tabellen ohnehin volle Breite.

## Section (`component/section`)

Abschnitt mit Titel, Icon und verschachtelten Komponenten.

```go
s := section.New()
s.Title("section.devices")
s.Subtitle("section.devices.sub")
s.Icon("devices", core.ColorPrimary)
s.Collapsible(false)
s.Buttons(buttonLine)
s.Add(tableComponent)
s.Print(ctx)
```

## Form (`component/form`)

Formular-Komponente (rendert FormGroup-Fields).

```go
header := "vehicle.add"
f := form.NewForm(fields, xurl.NewUrl("/api/vehicle/save"), &header, buttons, nil, ctx)
// fields: []map[string]interface{} aus fg.ExportForFrontendWithValues(defaults)
// header, display: *string (nil = kein Header / Default-Display)
// buttons: []*button.Button (nil = Standard Back+Save)
f.Print(ctx)
```

## Dialog (`component/dialog`)

Modale Dialoge.

```go
// Frage-Dialog (Löschen bestätigen)
content := &dialog.DialogQuestionContent{Icon: "delete", Question: "Wirklich löschen?"}
d := dialog.NewDialog(core.DialogTypeQuestion, "dialog.delete", content,
    []*button.Button{
        button.NewSimpleCloseButton("cancel"),
        button.NewSimpleApiButton("delete", xurl.NewUrl("/api/device/123/delete"), core.ColorError),
    }, nil, nil)
d.Print(ctx)

// Form-Dialog
d := dialog.NewDialog(core.DialogTypeForm, "dialog.edit", formComponent, buttons, nil, nil)
```

Der Header steht in den Kurz-Konstruktoren an wechselnder Stelle: `NewDialogForm(fields, u, header *string, …)` an
3., `NewDialogDelete/NewDialogWarning(text, u, extra, header *string, …)` an 4., `NewDialogWaiting(text, u, header
string, …)` an 3. Stelle als `string`. Details: `dialogs.md`.

## DescriptionList (`component/descriptionlist`)

Schlüssel-Wert-Liste.

```go
dl := descriptionlist.New()
dl.Columns(2)
dl.Add("Name", "Device 1")
dl.Add("Status", "Online").Color(core.ColorSuccess).Type("badge")
dl.Add("IP", "192.168.1.1").Icon("lan")
dl.Add("Notiz", "<b>"+html.EscapeString(note)+"</b>").Type("html")  // rohes HTML: Nutzerdaten escapen (import "html")
dl.Print(ctx)
```

## Timeline (`component/timeline`)

Zeitstrahl — vertikal (Default) oder horizontal.

```go
tl := timeline.New()
tl.Add("Erstellt").Description("Von Admin").Datetime("2024-01-15").Icon("add").IconColor(string(core.ColorSuccess))
tl.Add("Bearbeitet").Description("Name geändert").Datetime("2024-01-16").Icon("edit")
tl.Print(ctx)

// Horizontal (statt vertikal)
tl.WithOrientation(core.TimelineOrientationHorizontal)
// core.TimelineOrientationVertical = "vertical"    (Default)
// core.TimelineOrientationHorizontal = "horizontal"

// Layout im 12-Spalten-Grid
tl.WithDisplay("xcol-md-12")

// Item-Chain-Methoden:
// .Description(string) .Datetime(string) .Icon(string) .IconColor(string)
```

## Chat (`component/chat`)

Messenger-artiger Verlauf: neue Nachrichten unten, Eingabe mit Senden. Eigene Nachrichten (`Own`) rechts mit
Status, fremde links mit Name und Avatar (sonst Initialen). Aktualisierung per Polling (`WithPoll`) oder SSE
(`WithStream`); ohne beides nur nach dem eigenen Senden.

```go
c := chat.New("Ticket/42/Chat").
	WithPoll(5).                      // oder WithStream("Ticket/42/Chat/Stream")
	WithPlaceholder("chat.placeholder").
	WithMaxLength(4000).
	WithHeight("60vh")              // Standard 60vh; "100%" füllt einen Container mit fester Höhe
```

Ein Endpunkt `url` für alles. Der Cursor ist frei wählbar (z. B. Änderungssequenz) und muss auch
**geänderte** Nachrichten liefern (Status „gelesen“), nicht nur neue:

```go
e.GET("/api/Ticket/:id/Chat", func(ec echo.Context) error {
	if before := ec.QueryParam("before"); before != "" {
		msgs, more := store.Before(before, 20)       // ältere Nachrichten
		return ec.JSON(200, toPage(msgs, "", more).Print())
	}
	msgs, cur, more := store.Since(chat.Cursor(ec.Request())) // "" = Startseite (neueste 20)
	return ec.JSON(200, toPage(msgs, cur, more).Print())
})

e.POST("/api/Ticket/:id/Chat", func(ec echo.Context) error {
	in, err := chat.ParseSend(ec.Request().Body, 4000)
	if err != nil {
		return ec.JSON(400, map[string]string{"error": err.Error()})
	}
	m := store.Save(user, in.Text, in.ClientID)    // clientId speichern: Duplikate bei "Erneut senden" erkennen
	return ec.JSON(200, chat.SendResult(chat.NewMessage(m.ID, m.Text, m.Time).Own().Status(chat.Sent).ClientID(in.ClientID)))
})

func toPage(msgs []Msg, cursor string, more bool) *chat.Page {
	p := chat.NewPage(cursor).HasOlder(more)
	if job := agent.Running(ticketID); job != nil {   // eigener Zustand der App
		p.Activity("Agent arbeitet … ("+job.Tool+")", job.Started)
	}
	for _, m := range msgs {
		msg := p.Add(m.ID, m.Text, m.Time)
		if m.UserID == user.ID {
			msg.Own().Status(m.Status).ClientID(m.ClientID)
		} else {
			msg.From(m.UserName).Avatar(m.AvatarURL)
			if m.IsAgent {
				msg.Markdown() // Agent-Antwort als Markdown, Nutzertext bleibt Klartext
			}
		}
	}
	return p
}
```

**Markdown pro Nachricht:** `Message.Markdown()` setzt `"format": "markdown"`, der Client rendert den Text dann wie
die Markdown-Komponente (Tabellen, Listen, Code; Roh-HTML erscheint als Text, nur ein nacktes `<br>` bricht um).
Gedacht für Antworten eines Agenten; eigene Nachrichten der Nutzer ohne `Markdown()` lassen. Die App braucht
`marked` (optionale peerDependency von xiri-ng), sonst zeigt der Chat den Text als Klartext.

**Aktivität** („Agent arbeitet …“): `Page.Activity(text, since)` zeigt über der Eingabe eine Zeile mit animierten
Punkten; bei `since` hängt der Client die mitlaufende Dauer an („· 0:42“, ab 1 h „1:02:05“). Text also ohne Dauer und
fertig formuliert schicken, er wird nicht übersetzt. Zero-Time = ohne Dauer, leerer Text oder kein Aufruf = kein Feld.
JSON: `"activity": {"text": "…", "since": 1793000000}`. Jede Startseite, Poll-Antwort und jedes SSE-Event **ersetzt**
den Stand, fehlt das Feld, blendet der Client die Zeile aus; Seiten für `?before=` ignoriert er. Daraus folgt:

- Poll: jede Antwort auf `?cursor=` bringt den aktuellen Stand mit, auch ohne neue Nachrichten.
- SSE: jedes Event bringt `activity` mit, solange gearbeitet wird. Endet die Arbeit, muss ein Event kommen (auch ohne
  neue Nachrichten), sonst bleibt die Zeile stehen. Direkt nach `NewStream` einmal den Stand senden, sonst sieht der
  Client nach einem Reconnect bis zur nächsten Änderung eine veraltete Aktivität und Nachrichten aus der Lücke nicht.

Braucht xiri-ng >= 0.10.5.

SSE (Cookie-Auth, `EventSource` sendet keine Header):

```go
e.GET("/api/Ticket/:id/Chat/Stream", func(ec echo.Context) error {
	s, err := chat.NewStream(ec.Response())
	if err != nil {
		return err
	}
	cur := chat.Cursor(ec.Request())
	send := func() error {                          // Änderungen seit cur samt aktueller Aktivität
		msgs, next, _ := store.Since(cur)
		cur = next
		return s.Send(toPage(msgs, cur, false))
	}
	if send() != nil {                              // sofort: Stand nach (Re-)Connect
		return nil
	}
	tick := time.NewTicker(25 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ec.Request().Context().Done():
			return nil
		case <-tick.C:
			if s.Ping() != nil {
				return nil
			}
		case <-hub.Changed(ticketID):               // eigener Pub/Sub der App, auch bei Start/Ende der Aktivität
			if send() != nil {
				return nil
			}
		}
	}
})
```

„Gelesen“ setzt die App selbst, z. B. wenn der Empfänger Nachrichten über `Since` abruft.

## BarChart (`component/barchart`)

Bar-Chart mit drei Modi (`ModeSimple`, `ModeStacked`, `ModeHeatmap`). Frontend rendert via **echarts v6** (in `xiri-ng` als optionale peerDependency — nur installieren, wenn Bar-Charts verwendet werden).

```go
import "github.com/xiriframework/xiri-go/component/barchart"

// Simple — ein Wert pro Kategorie
bc := barchart.New("weekly").
    Mode(barchart.ModeSimple).
    Title("Weekly activities").
    YAxis(0, 12).
    Color(core.ColorPurple).
    Bar("M", 3).Bar("T", 9).Bar("W", 5)

// Stacked — pro Kategorie mehrere farbige Segmente
bc := barchart.New("strain").
    Mode(barchart.ModeStacked).
    Title("Vehicle strain").
    YAxis(0, 4).
    StackedBar("M",
        barchart.Seg(2, core.ColorGreen),
        barchart.Seg(1, core.ColorYellow),
        barchart.Seg(1, core.ColorRed))

// Heatmap — viele dünne Bars über Zeit (timeMs = unix milliseconds)
bc := barchart.New("engine").
    Mode(barchart.ModeHeatmap).
    Title("Engine system").
    Color(core.ColorPurple)
for _, s := range samples {
    bc.Point(s.TimestampMs, s.Value)
}
```

### Tooltip-Vollnamen (axis-Label kurz, Tooltip ausgeschrieben)

Pro Mode gibt es eine *Named*-Variante, die einen separaten Tooltip-Text annimmt.
Die kurze `label` bleibt auf der X-Achse, `name` erscheint im Tooltip.

```go
// Simple
bc.BarNamed("M", "Monday", 3).BarNamed("T", "Tuesday", 9)

// Stacked — Bar-Name + optional Segment-Namen
bc.StackedBarNamed("M", "Monday",
    barchart.SegNamed(2, "Low strain", core.ColorGreen),
    barchart.SegNamed(1, "Medium strain", core.ColorYellow),
    barchart.SegNamed(1, "High strain", core.ColorRed))

// Heatmap
bc.PointNamed(timestampMs, "Repeat #3", 1.0)
```

`Bar/StackedBar/Point` (ohne Suffix) bleiben gültig — `name` wird nur in der JSON-Ausgabe gesetzt, wenn explizit gegeben.

### Klickbare Balken (Navigation)

`Link(u *url.Url)` macht den **zuletzt hinzugefügten** Balken/Punkt klickbar — das Frontend navigiert beim Klick zur URL. Direkt nach dem zugehörigen `Bar`/`StackedBar`/`Point` aufrufen. Funktioniert in allen drei Modi. Es ist ein Frontend-Link → mit `url.NewUrl(...)` (ohne Prefix) erstellen; serialisiert via `Print()` als `url` im Bar-JSON. Balken ohne `Link` sind nicht klickbar (kein Cursor-Pointer).

```go
bc := barchart.New("weekly").Mode(barchart.ModeSimple).
    Bar("M", 3).Link(xurl.NewUrl("/day/mon")).
    Bar("T", 8).Link(xurl.NewUrl("/day/tue")).
    Bar("W", 6)   // ohne Link → nicht klickbar

// http(s)-URLs öffnen im Frontend in einem neuen Tab, interne Routen via Router.
```

### Wert-/Text-Labels auf den Balken

`ShowValues()` zeigt pro Balken ein Label. Standard ist der Wert; `LabelText(s)` überschreibt das Label des **zuletzt hinzugefügten** Balkens mit eigenem Text (z. B. `"8h"`). Position via `WithLabelPosition(LabelPositionTop|LabelPositionInside)` — Default `top` (über dem Balken), `inside` schreibt weißen Text in den Balken. In `ModeStacked` wird jedes Segment mit seinem Wert beschriftet (immer innen); `LabelText` greift dort am Balken, ist aber primär für simple gedacht. `ModeHeatmap` ignoriert Labels.

```go
bc := barchart.New("weekly").Mode(barchart.ModeSimple).
    ShowValues().                                     // Werte über den Balken
    WithLabelPosition(barchart.LabelPositionInside).  // optional: im Balken
    Bar("M", 3).LabelText("3h").                      // eigener Text statt "3"
    Bar("T", 8)                                       // zeigt "8"
```

### X-Achsen-Labels drehen (lange Beschriftungen)

`XLabelRotate(deg int)` dreht die X-Achsen-Beschriftung um `deg` Grad (gültig **-90..90**; `90` = vertikal, `60`/`45` = schräg). Hilft bei schmalen Bars mit langen Labels — das Frontend erzwingt dabei die Anzeige **aller** Labels (kein Ausdünnen). Kein Effekt in `ModeHeatmap` (Zeitachse).

```go
bc := barchart.New("weekly").
    Bar("Montag", 3).Bar("Dienstag", 8).Bar("Mittwoch", 6).
    XLabelRotate(60)   // schräg; 90 = vertikal
```

Dieselbe Methode gibt es auf `linechart.LineChart` (auch via `LineBuilder`) und `heatmap.Heatmap` (dreht dort die X-/Spalten-Labels).

### Liegende Balken

`Horizontal()` legt die Balken quer: Kategorien auf der y-Achse, erster Balken oben, Wert-Labels rechts. Die Höhe wächst mit der Zahl der Balken. Gut für lange Beschriftungen und Ranglisten. Gilt für `ModeSimple` und `ModeStacked`.

```go
bc := barchart.New("ranking").Horizontal().ShowValues().
    Bar("Wien", 42).Bar("Graz", 31).Bar("Linz", 18)
```

### Optionen / AJAX

```go
bc.WithDisplay("xcol-md-6")          // Grid-Layout-Klasse
bc.SetURL(xurl.NewUrlPrefix("/api/strain", "/api"))  // Daten kommen lazy via URL
bc.WithReload(true)                  // periodisches Reload im AJAX-Modus
bc.PrintData(ctx)                    // nur das data-Objekt (für AJAX-Endpoints)
bc.DataResponse(ctx)                 // {"data": ...} envelope für DataResult
```

### Konstanten

```go
barchart.ModeSimple | ModeStacked | ModeHeatmap
barchart.Segment{Value, Color, Name}
barchart.Seg(value, color)                       // ohne Tooltip-Name
barchart.SegNamed(value, name, color)            // mit Tooltip-Name
```

## LineChart (`component/linechart`)

Multi-Linien-Chart mit gemeinsamer Kategorie-X-Achse. Tooltip zeigt alle Linien-Werte am gehoverten Punkt. Verwendet die geteilte echarts-Basis (`xiri-echarts-host`).

```go
import "github.com/xiriframework/xiri-go/component/linechart"

lc := linechart.New("revenue").
    Title("Monthly revenue").
    XLabels("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug").
    Line("Product A", []float64{100, 120, 150, 180, 170, 195, 205, 210}).Color(core.ColorBlue).Done().
    Line("Product B", []float64{80, 95, 110, 130, 125, 145, 150, 160}).Color(core.ColorGreen).Done().
    Line("Forecast",  []float64{90, 108, 130, 155, 148, 170, 178, 185}).Color(core.ColorPurple).Dashed().Done().
    Smooth().                  // alle Linien als geglättete Kurve
    YAxis(0, 220).
    Compact()                  // ohne eigene mat-card-Hülle (für Multi-Component-Cards)
```

Pro-Linien-Optionen via `LineBuilder`-Chain: `.Color(c)`, `.Dashed()`, `.Area()` (Fill unter der Linie). `.Done()` gibt den `LineChart` zurück für weitere Kette.

`XLabelRotate(deg int)` dreht die X-Achsen-Labels um `deg` Grad (-90..90; `90` = vertikal) — hilft bei langen Kategorie-Beschriftungen. Auch via `LineBuilder` verfügbar (`.XLabelRotate(45)`).

AJAX-Mode: `lc.SetURL(u).WithReload(true)`, `lc.PrintData(ctx)`, `lc.DataResponse(ctx)`.

## PieChart (`component/piechart`)

Pie- oder Donut-Chart. Tooltip zeigt Name + Wert + Prozent.

```go
import "github.com/xiriframework/xiri-go/component/piechart"

pc := piechart.New("traffic").
    Title("Traffic sources").
    Slice("Direct", 1234, core.ColorBlue).
    Slice("Search", 856,  core.ColorGreen).
    Slice("Social", 423,  core.ColorPurple).
    Slice("Email",  187,  core.ColorOrange).
    Slice("Other",  92,   core.ColorGray)

donut := piechart.New("storage").
    Title("Storage usage").
    Donut().                   // Ring statt Pie
    Slice("Used", 78, core.ColorWarning).
    Slice("Free", 22, core.ColorLightGray).
    Compact()

// Nightingale (Rose-Style — Slice-Radien skalieren mit dem Wert)
rose := piechart.New("severity").
    Title("Bug severity").
    Nightingale().             // 'radius'-Skalierung (Default)
    // .NightingaleArea()      // alternativ 'area'-Skalierung
    Slice("Critical", 8,  core.ColorRed).
    Slice("High",     22, core.ColorWarning).
    Slice("Medium",   41, core.ColorYellow).
    Slice("Low",      73, core.ColorGreen)
```

## RadarChart (`component/radarchart`)

Netzdiagramm: mehrere Serien über dieselben Kriterien vergleichen. Ein Wert je Indikator, in Indikator-Reihenfolge.

```go
import "github.com/xiriframework/xiri-go/component/radarchart"

rc := radarchart.New("products").
    Title("Produktvergleich").
    Indicator("Tempo", 10).          // max 0 = Achse skaliert selbst
    Indicator("Preis", 10).
    Indicator("Qualität", 10).
    Series("Modell A", core.ColorBlue, 8, 4, 7).
    Series("Modell B", "", 5, 8, 6). // ohne Farbe: Standard-Rotation
    Area()                           // Flächen füllen
```

Weiter: `Compact()`, `WithDisplay(d)`. Kein AJAX-Modus.

## ScatterChart (`component/scatterchart`)

Streudiagramm: Zusammenhang zweier Größen, Punkte in Serien gruppiert. Achsen skalieren auf den Datenbereich, nicht ab 0.

```go
import "github.com/xiriframework/xiri-go/component/scatterchart"

sc := scatterchart.New("shops").
    Title("Fläche und Umsatz").
    Axes("Fläche (m²)", "Umsatz (Mio. €)").   // Übersetzungsschlüssel, "" = ohne Titel
    Series("Filialen", core.ColorBlue,
        scatterchart.P(120, 4.2, "Wien"),     // Name im Tooltip, "" = ohne
        scatterchart.P(80, 2.5, "Graz"))
```

Weiter: `Compact()`, `WithDisplay(d)`. Kein AJAX-Modus.

## GaugeChart (`component/gaugechart`)

Einzelwert auf einem Bogen.

```go
import "github.com/xiriframework/xiri-go/component/gaugechart"

g := gaugechart.New("cpu").
    Title("CPU").
    Value(72).
    Range(0, 100).             // Default 0..100
    Color(core.ColorWarning).
    Label("%").                // Einheits-Label unter dem Wert
    Compact()                  // ohne Achsen-Beschriftung + ohne eigene Card
```

## Heatmap (`component/heatmap`)

2D-Matrix-Heatmap mit X/Y-Kategorien.

```go
import "github.com/xiriframework/xiri-go/component/heatmap"

h := heatmap.New("activity").
    Title("Activity by hour and weekday").
    XLabels("00", "06", "12", "18").
    YLabels("Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun").
    Range(0, 30).                                 // visualMap min/max (optional, sonst auto)
    ColorRange("#ede9fe", "#7c3aed").             // CSS low → high (optional)
    ShowValues()                                  // Werte in Zellen anzeigen (optional)

for _, m := range measurements {
    h.Cell(m.HourIdx, m.DayIdx, m.Value)
}
```

`XLabelRotate(deg int)` dreht die X-/Spalten-Labels um `deg` Grad (-90..90; `90` = vertikal) — nützlich für lange Spalten-/Bereichsnamen.

## Calendar (`component/calendar`)

GitHub-Style Calendar-Heatmap.

```go
import "github.com/xiriframework/xiri-go/component/calendar"

c := calendar.New("contributions").
    Title("2025 contributions").
    Year("2025").                                 // oder Range("2025-01-01", "2025-06-30")
    MinMax(0, 8).
    ColorRange("#e6f4ea", "#2e7d32")

for _, day := range days {
    c.Cell(day.Date /* "YYYY-MM-DD" */, day.Count)
}
```

## Tree (`component/tree`)

Hierarchischer Baum.

```go
import "github.com/xiriframework/xiri-go/component/tree"

root := tree.NewNode("Company").WithValue(200).AppendChild(
    tree.NewNode("Engineering").WithValue(80).AppendChild(
        tree.NewNode("Frontend").WithValue(30),
        tree.NewNode("Backend").WithValue(30),
        tree.NewNode("DevOps").WithValue(20),
    ),
    tree.NewNode("Sales").WithValue(60),
    tree.NewNode("Operations").WithValue(40).Collapse(),  // initial eingeklappt
)

t := tree.New("org").
    Title("Org chart").
    Root(root).
    Orient("LR").                                 // 'LR' (default), 'RL', 'TB', 'BT'
    Layout("orthogonal")                          // oder "radial"
```

## Sankey (`component/sankey`)

Flussdiagramm mit gerichteten Verbindungen.

```go
import "github.com/xiriframework/xiri-go/component/sankey"

s := sankey.New("energy").Title("Energy flow").
    Node("Coal",  core.ColorGray).
    Node("Gas",   core.ColorBlue).
    Node("Solar", core.ColorYellow).
    Node("Grid",  core.ColorPurple).
    Node("Industry", "")                         // "" = kein expliziter Node-Color

s.Link("Coal",  "Grid", 30).
  Link("Gas",   "Grid", 25).
  Link("Solar", "Grid", 15).
  Link("Grid", "Industry", 38)

s.Vertical()                                      // optional vertikale Ausrichtung
```

## Gantt (`component/gantt`)

Gantt-Chart über echarts custom-series. Zeiten als unix milliseconds.

```go
import "github.com/xiriframework/xiri-go/component/gantt"

t0 := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC).UnixMilli()
day := int64(86400000)

g := gantt.New("project").Title("Project plan").
    Rows("Design", "Build", "Test", "Release").
    Task(0, "Wireframes", t0,         t0+7*day,  core.ColorBlue).
    Task(0, "Mockups",    t0+5*day,   t0+12*day, core.ColorPurple).
    Task(1, "API",        t0+7*day,   t0+24*day, core.ColorGreen).
    Task(2, "QA",         t0+24*day,  t0+32*day, core.ColorWarning).
    Task(3, "Go-live",    t0+35*day,  t0+36*day, core.ColorRed).
    XRange(t0, t0+40*day)                         // optional: sichtbarer X-Bereich
```

## Eigenes Chart-Component bauen

Alle echarts-Charts außer `barchart` (eigene Felder) teilen sich `chart.BaseChart` (`component/chart/`) als Feld `base`. Für einen neuen Chart-Typ:

1. Neues Package `component/<type>chart/`. Struct hält ein Feld `base *chart.BaseChart`. Builder mit `.Title(t)`, `.Color(c)`, `.Compact()`, `.WithDisplay(d)`, `.SetURL(u)`, `.WithReload(r)` als Forward-Methoden.
2. `Print(ctx)` ruft `base.Envelope("<type>chart", data, nil)`. `data` enthält `base.PrintBaseData(ctx)` plus die typ-spezifischen Felder.
3. Angular-Seite: neuer Component `xiri-<type>chart` mit `[option]` an `xiri-echarts-host` (siehe linechart/piechart als Vorlage).

## EmptyState (`component/emptystate`)

Leerzustand-Anzeige.

```go
es := emptystate.New("devices", core.ColorPrimary, "Keine Geräte")
es.WithDescription("Fügen Sie ein neues Gerät hinzu")
es.WithButton(button.NewSimpleLinkButton("add", xurl.NewUrl("/devices/add"), core.ColorPrimary))
es.Print(ctx)
```

## Progress (`component/progress`)

Ein Balken „current of total" für echten Prozessfortschritt (Backfill, Import). Für Anteile an einer Summe
`MultiProgress` nehmen.

```go
p := progress.NewProgress(42, 100, "Import")          // current, total, label → value = 42 %
p.Color(core.ColorSuccess)
p.Indeterminate()                                      // unbekannter Fortschritt
p.SetURL(c.apiUrl("import/progress")).WithReload(true) // AJAX: Endpoint liefert p.DataResponse(ctx)
p.Print(ctx)  // {"type": "progress", "data": {"label", "current", "total", "value", "color"?, "indeterminate"?}}
```

## MultiProgress (`component/progress`)

Fortschrittsbalken mit mehreren Zeilen.

```go
online, offline, total, sum := "42", "3", "45", 45
mp := progress.NewMultiProgress("Verteilung", 5, false, nil)   // display *string
mp.AddLine("Online", 42, core.ColorSuccess, &online)           // value *string
mp.AddLine("Offline", 3, core.ColorError, &offline)
mp.AddTotal("Gesamt", &sum, core.ColorPrimary, &total)         // sum *int, value *string
mp.Print(ctx)
```

## List (`component/list`)

Listen-Komponente mit Sektionen.

```go
name := "Favoriten"
section := list.NewListSection(&name, nil)   // name *string
section.AddItem(list.NewSimpleListSectionItem("Device 1", "Online", xurl.NewUrl("/device/1"), "devices", core.ColorSuccess))
section.AddItem(list.NewSimpleListSectionItem("Device 2", "Offline", xurl.NewUrl("/device/2"), "devices", core.ColorError))

l := list.NewList(nil, nil)                  // sections, display *string
l.AddSection(section)
l.Print(ctx)
```

## Links (`component/links`)

Link-Karte.

```go
lk := links.New()
lk.Header("navigation.title")
lk.HeaderIcon("menu", core.ColorPrimary)
lk.Add(button.NewSimpleLinkButton("Geräte", xurl.NewUrl("/devices"), core.ColorPrimary))
lk.Add(button.NewSimpleLinkButton("Benutzer", xurl.NewUrl("/users"), core.ColorSecondary))
lk.Print(ctx)
```

Dialog-Buttons in der Liste werten die Dialog-Antwort voll aus: `NewReturnGoto`, `NewReturnRefreshPage`,
`NewReturnRefreshTable` (lädt die Seite neu) und `NewReturnRefreshPanel` (nächster Panel-Host: Card/Expansion mit
URL oder das Ergebnis einer Query mit URL, sonst die Seite).
Bis xiri-ng 0.6.1 wirkte nur `NewReturnRefreshPage`.

## Toolbar (`component/toolbar`)

Toolbar mit Suche und Buttons.

```go
tb := toolbar.New()
tb.Title("devices.toolbar")
tb.Icon("devices")
placeholder := "Suchen..."
tb.Search(&placeholder)   // *string
tb.Buttons(buttonLine)
tb.Print(ctx)
```

## Query (`component/query`)

Filter-Bereich für Tabellen.

```go
saveStateId := "devices-filter"
q := query.NewQueryWithFormGroup(filterGroup, filterValues, xurl.NewUrl("/api/devices/table"), nil, &saveStateId, nil)
q.Collapsed(true) // Expansion-Panel, eingeklappt; ohne Aufruf gar kein Panel
q.Print(ctx)
```

Lässt die Tabelle ihre Query selbst erzeugen (`SetFilter`), setzt man dasselbe am Builder:
`builder.SetFilter(fg).SetFilterCollapsed(true)`. Mit `saveStateId` merkt sich das Frontend den
vom User geklappten Zustand — Details in `table-filtering.md`.

## Stepper (`component/stepper`)

Mehrstufiger Wizard.

```go
s, err := stepper.NewStepper(
    xurl.NewUrl("/api/wizard/save"),
    2,
    []string{"Schritt 1", "Schritt 2"},
    [][]map[string]any{step1Fields, step2Fields},   // je Schritt fg.ExportForFrontend()
    "Zurück", "Weiter", "Fertig", nil,              // display *string
)
s.Print(ctx)
```

## Layout-Helfer (`component/layout`)

```go
layout.NewSpacer(nil)                                    // Leerraum (display *string)
layout.NewContainer(nil)                                 // Container für Verschachtelung
layout.NewHeader("Titel", core.ColorPrimary, nil, nil)   // Überschrift (size, display *string)
layout.NewDivider().Text("Abschnitt").Spacing("large")   // Trennlinie
layout.NewHtml("<b>HTML</b>", nil)                        // Raw HTML
```

## Button (`component/button`)

### Konstruktoren im Überblick

| Konstruktor                 | Action                       | Wann verwenden                                    |
| --------------------------- | ---------------------------- | ------------------------------------------------- |
| `NewButton`                 | beliebig                     | maximale Kontrolle — Low-Level                    |
| `NewLinkButton`             | `ButtonActionLink`           | Angular-Route (`routerLink`)                      |
| `NewHrefButton`             | `ButtonActionHref`           | Externer Link / `<a href>`                        |
| `NewApiButton`              | `ButtonActionApi`            | POST, keine Response-Aktion                       |
| `NewDialogButton`           | `ButtonActionDialog`         | POST → öffnet MatDialog mit Response              |
| `NewFormButton`             | `ButtonActionForm`           | Form-Submit (Save)                                |
| `NewDownloadButton`         | `ButtonActionDownload`       | POST → File-Download                              |
| `NewCloseButton`            | `ButtonActionClose`          | Dialog schließen                                  |
| `NewBackButton`             | `ButtonActionBack`           | Zurück-Navigation                                 |
| `NewTableButton`            | beliebig, `ButtonTypeIcon`   | Icon-only — für Table-Top/Select-Buttons          |

#### Datei anzeigen statt herunterladen

`WithTarget("_blank")` an einem Download-Button lässt das Frontend die Datei in einem neuen Tab
**anzeigen** statt sie zu speichern — der Fall „generiertes PDF ansehen":

```go
button.NewDownloadButton("PDF", url.NewUrl("/report/pdf"), core.ColorPrimary,
    core.ButtonTypeRaised, "", &filename, false, nil, nil).
    WithTarget("_blank")

// Table-Top/Bulk-Button
button.NewTableButton(core.ButtonActionDownload, "pdf", tblUrl, "PDF", core.ColorAccent, false, nil).
    WithTarget("_blank")

// Zellen-Button pro Zeile
builder.ButtonsField("actions", "actions", accessor).
    AddButton(0, table.FieldButtonActionDownload, "picture_as_pdf", core.ColorPrimary, "PDF").
    WithButtonTarget(0, "_blank")
```

Voraussetzung ist ein Content-Type, den der Browser rendern kann (`application/pdf`).
`Content-Disposition` spielt keine Rolle — das Frontend baut den Blob selbst. Ohne
Benutzer-Interaktion (z. B. `WithAutoLoad`) blockt der Browser das Tab; die Datei wird dann
heruntergeladen.

### Simple-Konstruktoren (3 Parameter, sane defaults)

```go
button.NewSimpleLinkButton   (text string, u *url.Url, color core.Color) *Button
button.NewSimpleDialogButton (text string, u *url.Url, color core.Color) *Button
button.NewSimpleApiButton    (text string, u *url.Url, color core.Color) *Button
button.NewSimpleFormButton   (text string, u *url.Url) *Button
button.NewSimpleCloseButton  (text string) *Button        // defaults: Primary, Stroked
button.NewSimpleBackButton   (text string) *Button
```

**Beispiele:**

```go
button.NewSimpleLinkButton("Details",  c.pageUrl("detail"), core.ColorPrimary)
button.NewSimpleDialogButton("Löschen", c.apiUrl("delete"), core.ColorError)
button.NewSimpleApiButton("Aktivieren", c.apiUrl("activate"), core.ColorSuccess)
button.NewSimpleFormButton("Speichern", c.apiUrl("save"))
button.NewSimpleCloseButton("Abbrechen")
button.NewSimpleBackButton("Zurück")
```

### Voll-Konstruktoren (mehr Kontrolle)

Alle teilen eine ähnliche Signatur — Unterschiede liegen in der `action`-Konstante und optional spezifischen Params. Typisches Beispiel:

```go
button.NewLinkButton(
    text       string,
    u          *url.Url,
    color      core.Color,
    buttonType core.ButtonType,
    hint       string,   // Tooltip — KEIN Icon!
    disabled   bool,
    tabIndex   *int,
    options    map[string]any,
) *Button
```

**Position 5 (`hint`) ist der Tooltip, nicht das Icon.** Die Kurzformen (`NewLinkButton`,
`NewApiButton`, `NewDialogButton`, …) haben keinen Icon-Parameter — ein Icon-Name an Position 5
ergibt einen Button ohne Icon mit Tooltip „edit“. Das Icon kommt per `WithIcon`:

```go
// Text + Icon
button.NewLinkButton("Bearbeiten", u, core.ColorPrimary, core.ButtonTypeIconText, "", false, nil, nil).
    WithIcon("edit")

// Nur Icon: bei ButtonTypeIcon ist text der Icon-Name, hint der Accessible Name (Pflicht)
button.NewLinkButton("edit", u, core.ColorPrimary, core.ButtonTypeIcon, "Bearbeiten", false, nil, nil)
```

Ein Icon rendern nur `ButtonTypeIcon`, `IconText`, `Fab` und `MiniFab`. Bei `Raised`, `Basic`,
`Stroked` und `Flat` lässt `Print()` das Icon weg — auch mit `WithIcon`. Für Text mit Icon also
`ButtonTypeIconText` nehmen.

### Chain-Methoden auf `*Button`

```go
btn.WithHint("Details anzeigen")
btn.WithIcon("edit")                         // Icon (nur Icon/IconText/Fab/MiniFab rendern es, siehe oben)
btn.WithDisabled(true)                       // gesperrt; mit WithHint bleibt er hover-/fokussierbar und zeigt den Hint als Tooltip (xiri-ng ≥ 0.10.0)
btn.WithData(map[string]any{"_csv": true})  // Custom-Payload an Frontend (siehe unten)
btn.WithAutoLoad(true)                       // Aktion einmalig automatisch beim Laden auslösen (siehe unten)
btn.WithTarget("_blank")                     // Link/Href: neuer Tab; ButtonActionDownload: im Tab anzeigen (siehe oben)
btn.WithHide(true)                           // Button gar nicht rendern (siehe unten)
// … siehe button.go für weitere Optionen (WithTabIndex, WithDefault, WithOption, …)
```

`*TableButton` reicht `WithData`, `WithAutoLoad`, `WithTarget`, `WithHide` und `WithDisabled` an den
darunterliegenden `*Button` durch, dazu kommt `WithSelectCount(min, max)` für Select-Buttons und Bulk-Actions
(siehe `tables.md`); alles andere via `GetButton()`.

### Button ausblenden via `WithHide`

`WithHide(true)` lässt den Button im Frontend **gar nicht** rendern — er landet nicht im DOM und
führt seine Aktion auch nicht aus (auch nicht per `WithAutoLoad`). Gedacht für ein Backend, das je
Nutzer entscheidet, was angeboten wird:

```go
btn := button.NewSimpleApiButton("Löschen", u, core.ColorError).
    WithHide(!user.MayDelete)
```

**Kein Berechtigungs-Contract.** Das ist reine Darstellung; der Endpoint hinter dem Button muss
ohnehin abgesichert sein. Genauso gut ist es, den Button serverseitig gar nicht erst zu bauen —
`WithHide` lohnt, wenn dieselbe Struktur für alle gebaut und pro Nutzer nur maskiert wird.

### Accessible Name bei Icon-Buttons: `hint` ist Pflicht

Für `ButtonTypeIcon`, `ButtonTypeFab` und `ButtonTypeMiniFab` emittiert `Print()` **kein** `text`
(bei leerem Icon wandert `text` sogar in das `icon`-Feld). Das Frontend kann den Accessible Name
dieser Buttons also nur aus `hint` bauen — ohne `hint` meldet ein Screenreader einen Button ohne
Namen. `Print()` warnt in dem Fall per `slog.Warn` (einmal pro Button).

```go
button.NewTableButton(core.ButtonActionDialog, "edit", u, "Bearbeiten", core.ColorPrimary, false, nil)
//                                                        ^^^^^^^^^^^^ hint — nicht weglassen
```

### Custom-Payload via `WithData`

Wenn ein Button (typisch `ButtonActionApi`, `ButtonActionDownload`) zusätzliche Daten ans Backend mitsenden soll, die **nicht** im Filter stehen, nutze `WithData(map[string]any)`. Das Frontend liest die Payload unter `XiriButton.data` und merged sie beim Klick mit der Filter-Data in den POST-Body:

```go
// CSV-Download-Trigger (das Backend liest _csv im Filter-Body und schaltet auf CSV-Output)
csvBtn := button.NewTableButton(
    core.ButtonActionDownload, "csv", url, "CSV", core.ColorAccent, false, nil,
).WithData(map[string]any{"_csv": true})

// API-Call mit Kontext
btn := button.NewSimpleApiButton("Aktivieren", url, core.ColorSuccess).
    WithData(map[string]any{"reason": "manual", "auditTrail": true})
```

Verhalten:
- Leere/`nil`-Payload ⇒ kein `data`-Key im JSON.
- `WithData` schlägt ein eventuell vorhandenes `WithOption("data", …)` (gewinnt im Print).
- `TableButton` hat dieselbe Pass-Through-Methode (`*TableButton.WithData`).

> **Nicht** `WithOption("csv", true)` o. ä. verwenden — landet als Top-Level-Feld am Button-JSON, das Frontend liest dort nicht. `WithOption`/`WithOptions` sind nur für strukturelle Top-Level-Felder gedacht.

### Auto-Load via `WithAutoLoad`

Standardmäßig lädt ein Filter mit Button (ButtonLine in der Query) erst beim **Klick**. Mit `WithAutoLoad(true)` triggert das Frontend die Button-Aktion **einmalig automatisch beim Laden** — sobald der Button nicht mehr disabled ist (d. h. der Filter gültig/vorhanden ist). Gedacht für datenladende Aktionen (`ButtonActionApi`, `ButtonActionDownload`), damit die Daten ohne initialen Klick erscheinen:

```go
// Filter-Button, der die Ergebnisse sofort beim Seitenaufruf lädt
reloadBtn := button.NewSimpleApiButton("Suchen", c.apiUrl("query/table"), core.ColorPrimary).
    WithAutoLoad(true)
```

Verhalten:
- Feuert **genau einmal**; spätere Filter-Änderungen lösen kein erneutes Auto-Load aus (der Nutzer klickt dann wie gewohnt).
- `false`/nicht gesetzt ⇒ kein `autoLoad`-Key im JSON (backward-kompatibel).
- `TableButton` hat dieselbe Pass-Through-Methode (`*TableButton.WithAutoLoad`).
- Alternative ohne Button: Query mit gesetzter `url` lädt bereits automatisch beim ersten gültigen Filter-Zustand (siehe `references/table-filtering.md`).

### ButtonLine (Container)

```go
bl := button.NewButtonLine("right", nil)   // "right" = rechtsbündig; "" → default "right"
bl.Add(button1)
bl.Add(button2)
bl.WithDisplay("xcol-md-12")
bl.Print(ctx)

// Partial-Refresh-Varianten:
bl.PrintData(ctx)              // nur data (für AJAX-Refresh)
bl.PrintButtons(ctx)           // nur []map für Button-Array
bl.DataResponse(ctx)           // response.DataResult wrapper
```

Details zu class-Werten (`"right"`, `"left"`, `"center"`, `"small"`) und Einsatz in PageHeader/Section: `references/pages.md`.

## ImageText (`component/imagetext`)

```go
it := imagetext.New("/api/image/device/1", "Device Info Text")
it.Header("device.name")
it.HeaderSub("device.model")
it.Print(ctx)
```

## Icon (`component/icon`)

```go
i := icon.NewIcon("check_circle", "Aktiv", core.ColorSuccess, nil)
i.WithData(map[string]any{"badge": 3})  // Custom-Payload unter Top-Level "data" (analog Button)
```

Custom-Payload-Konvention wie beim Button: `WithData` für Frontend-Daten. Weitere Top-Level-Felder nur über das `options`-Argument von `NewIcon`.

### Parameter-Reihenfolge Icon/Hint/Farbe

Jede Funktion ordnet Icon, Hint/Text und Farbe anders an. `core.Color` ist ein `string`-Typ, ein String-Literal an
der falschen Stelle kompiliert also, und das Ergebnis ist still falsch. Benannte Konstanten (`core.ColorPrimary`)
statt Literalen verwenden, dann fällt ein Dreher beim Lesen auf.

| Funktion                                  | Reihenfolge                                                    |
| ----------------------------------------- | -------------------------------------------------------------- |
| `icon.NewIcon`                            | `(icon, hint, color, options)`                                 |
| `button.NewTableButton`                   | `(action, icon, u, hint, color, disabled, options)`            |
| `FieldBuilder.AddButton`                  | `(key, action, icon, color, hint)`                             |
| `table.AddMenu`                           | `(fb, key, icon, color, hint, accessor)`                       |
| `FieldBuilder.AddMenuItem`                | `(action, icon, color, text)`                                  |
| `IconSet.Add`                             | `(value, icon, color, hint)` — `value` und `icon` sind Strings |
| `info.NewInfoPoint`                       | `(text, icon, iconColor string, …)` — drei Strings in Folge    |
| `card.NewCard`                            | `(…, header, headerSub, headerIcon, headerIconColor *string, translateHeader, forceMinWidth bool, display)` — lieber `nil` übergeben und `WithHeaderSub`/`WithHeaderIcon`/`WithHeaderIconColor` setzen |

## InfoText / InfoPoint (`component/info`)

```go
info.NewInfoText("Hinweis: Dieses Feature ist Beta.", nil)   // display *string
// (text, icon, iconColor string, subtext *string, url *string, urlParams map[string]string, iconSet *string, dense *bool, display *string)
info.NewInfoPoint("192.168.1.1", "lan", string(core.ColorPrimary), nil, nil, nil, nil, nil, nil)
info.NewInfoText("Hinweis: <b>Beta</b>", nil).WithHtml()  // Text als HTML rendern (opt-in, auch auf InfoPoint)
```

Mit `WithHtml()` sind Text und Subtext rohes HTML: Nutzerdaten mit `html.EscapeString` escapen. xiri-ng sanitisiert (ab der nächsten Version), `style`, `id` und `data-*` werden dabei entfernt.

## Markdown (`component/markdown`)

Formatierter Text als Markdown (Überschriften, Listen, Tabellen, Code). xiri-ng rendert mit `marked`: Roh-HTML im Text erscheint als Text, nur ein nacktes `<br>` (etwa in Tabellenzellen) bricht um. Zusätzlich läuft das Ergebnis durch Angulars Sanitizer, `javascript:`-Links fallen weg. Damit passt es für Text von Nutzern oder einem LLM, ohne Escapen. Für vertrauenswürdiges HTML: `info.NewInfoText(...).WithHtml()`. Der Text wird nicht übersetzt. In der App muss `marked` installiert sein (optionale peerDependency von xiri-ng).

```go
import "github.com/xiriframework/xiri-go/component/markdown"

md := markdown.New("## Ergebnis\n\n- **42** offene Tickets\n- SLA eingehalten").
    WithDisplay("xcol-md-6")   // optional, Default volle Breite
```

## TachoTime (`component/tachotime`)

Fahrtenschreiber-/Lenkzeit-Diagramm. Siehe `references/tachotime.md` für Konstruktoren und Beispiel.
