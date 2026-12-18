---
name: xiri-go-expert
description: Experte für die xiri-go Go-Library. Verwende diesen Skill IMMER wenn Go-Code geschrieben wird der xiri-go importiert (github.com/xiriframework/xiri-go), oder wenn der User nach Komponenten, Formularen, Tabellen, Filter-Parsing, URL-Prefixes/Sidebar-Routing, Dialogen, Responses, UiContext, Inline-Edit, abhängigen Formularfeldern (SetReloadOn/ExportPatch), Textfeld-Vorschlägen/Autocomplete mit Freitext (SetSuggestions/SetSuggestionsURL/BindSuggest), „Neu anlegen“-Button an Select-Feldern (SetAddURL/WithCreated), Bulk-Actions/MassEdit/MassDelete oder dem Builder-Pattern der xiri-go Library fragt. Ebenso wenn die App für Agenten/KI geöffnet werden soll (MCP-Server, mcp.Handler, read_page/act, „App für Agenten zugänglich machen").
---

# xiri-go Expert

Go-Framework für JSON-driven UIs (`github.com/xiriframework/xiri-go`). Das Angular-Frontend **xiri-ng** rendert die JSON-Ausgabe.

**Arbeitsweise:** Diese Datei ist nur Navigation + minimale Anker. Für jede konkrete Aufgabe die passende Reference-Datei lesen (siehe Tabelle unten) — **nicht** alles hier suchen.

## Architektur

```
FormGroup/Builder → *.Print(ctx *core.UiContext) → map[string]any → JSON → xiri-ng rendert
```

- **HTTP:** Echo v4 · **ORM:** GORM · **UiContext** per Request
- **Protokollversion:** `e.Use(protocol.Middleware())` setzt `X-Xiri-Protocol`; xiri-ng warnt mit `xiriProtocolInterceptor`
  im Dev-Modus bei Abweichung. Ein Breaking Change am JSON erhöht `protocol.Version` (und `XIRI_PROTOCOL_VERSION` in xiri-ng).
- **Typische Projekt-Convention:** Die meisten Projekte wrappen `echo.Context` + `UiContext` in einen eigenen Web-Context-Helper (z. B. `wc := webcontext.GetWebContext(ctx)`), der die xiri-go-`response.*`-Funktionen und Error-Codes dünn kapselt. Erwartetes Interface:
  - Daten/Pages: `Page(p)`, `Data(comp)`, `Dialog(dlg)` — `Data(...)` handled CSV/Excel-Export automatisch (Content-Type + Disposition aus `response.DataResult.Type`).
  - Navigation/Refresh: `Goto(url)`, `RefreshPage()`, `RefreshTable()`, `Done()`
  - Dialoge: `DeleteDialog(name)`
  - Context: `UiContext()`
  - Errors: `BadRequest`, `Unauthorized`, `Forbidden`, `NotFound`, `InternalServerError`, `ServiceUnavailable` — alle `(msg)`.
    `BadRequest(err.Error())` nach `BindAndValidate` verliert die Feldzuordnung — der Wrapper sollte dort
    `c.JSON(400, response.NewErrorResponseFromError(err))` senden, damit xiri-ng die Meldungen am Feld zeigt.
- **Ohne Wrapper** direkt über xiri-go: `response.NewReturnDone()`, `response.NewReturnGoto(url)`, `response.NewReturnRefreshPage()`, `response.NewReturnRefreshTable()`, `response.NewReturnRefreshPanel()`, `response.NewDataResponse(data)`, `response.NewErrorResponse(msg)`, `response.NewErrorResponseFromError(err)`. Siehe `references/responses.md`.

## URL-Handling — die wichtigste Regel

```go
import xurl "github.com/xiriframework/xiri-go/component/url"

xurl.NewUrl("/devices")                      // Frontend-Link (kein Prefix)
xurl.NewUrlPrefix("/devices", "/api/v1")     // API-Endpoint (mit Prefix) — erst Pfad, dann Prefix
u.Add("edit").Add("42")                       // Chain-Append (ein Segment pro Add)
u.Print()        // ohne Prefix
u.PrintPrefix()  // mit Prefix — das geben ALLE Komponenten aus (auch Link-Buttons, Breadcrumbs)
```

**Regel:** Komponenten wählen **nicht** zwischen `Print()`/`PrintPrefix()` — sie geben immer `PrintPrefix()` aus. Page-/Link-URLs daher mit `NewUrl` (leerer Prefix) bauen, API-URLs (`tbl.SetURL`, `form.NewForm`, Dialog-Submit) mit `NewUrlPrefix`; `PrintPrefix()` nur wo `string` erwartet wird. Controller-Helper + Sidebar-Pattern: **`references/url-routing.md`**.

**Query-String in Navigations-Links ist erlaubt:** `xurl.NewUrl("/Admin/Devices/Table?config=98")` funktioniert für Frontend-Links (Button `action: 'link'`, cardlink, links/list/sidenav, Tabellen-Link-Felder) — das Frontend parst den `?…`-Teil zu Route-Query-Params (via `xiriUrl`-Pipe in xiri-ng). `Add(...)` hängt nur Path-Segmente an (`/…/98`); für Query-Params den String direkt an `NewUrl` übergeben.

## Was wann lesen

| Du baust / brauchst …                                    | Lies                                        |
| -------------------------------------------------------- | ------------------------------------------- |
| **Eine ganze Seite** (Page, Grid-Layout, Header, Farben) | `references/pages.md`                       |
| **Eine Tabelle** (Spalten, Row/Top/Bulk-Buttons)         | `references/tables.md`                      |
| **Einen Dialog** (Delete inkl. `HandleDelRequest`/eigene Button-Texte, Form, Table, Waiting, Component) | `references/dialogs.md`                     |
| **Ein Formular** (Felder, showWhen, Validierung)         | `references/form-fields.md` + `form-builder.md` |
| **Abhängige Felder** (Optionen vom Server nachladen)     | `references/form-fields.md` (Abschnitt „Abhängige Felder“) |
| **Wiederholbare Zeilen** (Positionen, Listen in einem Formular) | `references/form-fields.md` (Abschnitt „RowsField“) |
| **Filter + Pagination** mit GORM                         | `references/table-filtering.md`             |
| **End-to-End Pattern** (CRUD, MassEdit, MassDelete, Stepper, Inline-Edit, Dashboard) | `references/patterns.md`                    |
| **Response-Typen** (Refresh, Goto, DataResult, DataResponse) | `references/responses.md`                   |
| **Locale-Formatter** (Datum, Zahlen, Distanz, Pressure)  | `references/formatter.md`                   |
| **UiContext / Translator / Locale-Setup**                | `references/uicontext.md`                   |
| Eine nicht-tabellen Komponente (Tabs, Timeline, BarChart, Markdown, Chat mit Aktivität/Markdown …) | `references/components.md`                  |
| Accordion/Expansion-Panel mit Buttons im Header, Card oder Tabelle ohne Schatten (`WithFlat` / `SetFlat`) | `references/components.md` (Expansion, Card), `references/tables.md` |
| **Nachladbares Panel** — Card oder Expansion-Panel mit eigener URL (`SetURL` + `DataResponse`), Aktion lädt nur dieses Panel neu (`NewReturnRefreshPanel`) | `references/patterns.md` §6b/§7c, `references/responses.md` (ReturnRefreshPanel) |
| TachoTime (Fahrtenschreiber)                             | `references/tachotime.md`                   |
| Enum-Werte                                               | `references/enums.md`                       |
| Field-Methoden-Details (Table-Builder-Chain)             | `references/table-builder.md`               |
| **App für Agenten öffnen** (MCP-Server, read_page/act), **KI-erzeugte Seiten prüfen** (`schema.Validate`, Resource `xiri://schema`) | `references/mcp.md` |

## Absolute Minimal-Anker (Signatur-Gerüst)

Wenn du nichts lesen willst, ist das die Notfall-Zusammenfassung. Für alle echten Aufgaben: Reference-Datei lesen.

### Imports-Block

```go
import (
    "github.com/xiriframework/xiri-go/component/core"
    "github.com/xiriframework/xiri-go/component/page"
    "github.com/xiriframework/xiri-go/component/pageheader"
    "github.com/xiriframework/xiri-go/component/button"
    "github.com/xiriframework/xiri-go/component/table"
    "github.com/xiriframework/xiri-go/component/barchart"
    "github.com/xiriframework/xiri-go/component/form"
    "github.com/xiriframework/xiri-go/component/dialog"
    "github.com/xiriframework/xiri-go/form/field"
    formbuilder "github.com/xiriframework/xiri-go/form/builder"
    "github.com/xiriframework/xiri-go/response"
    xurl "github.com/xiriframework/xiri-go/component/url"
)
```

### Table-Grundgerüst

```go
b := table.NewBuilder[Row]()
b.IdField("id", "ID", func(r Row) int64 { return r.ID })
b.TextField("name", "Name", func(r Row) string { return r.Name })
tbl := b.Build()
tbl.SetURL(c.apiUrl("data"))

// Data-Handler
filters, err := tbl.LoadFilterData(ctx)   // Fehler NICHT verwerfen: ein fehlerhafter
if err != nil {                           // Body würde sonst als "kein Filter" gelten
    return err                            // und einen Full-Table-Export auslösen
}
pg := tbl.LoadPaginationParams()  // entfernen bei client-seitiger Pagination (default)
tbl.SetData(rows)
return wc.Data(tbl)
```

### Form-Field Konstruktoren (id, name, required, default)

Der Default ist ein **Wert**, kein Pointer — `nil` kompiliert nicht. Ohne Default den Nullwert
übergeben (`""`, `0`, `false`). `Value` ist nach `BindAndValidate` dagegen ein Pointer:

```go
field.NewTextField    (id, name, required, "")         // Value: *string
field.NewIntField     (id, name, required, 0)          // Value: *int32 (optional + geleert → nil)
field.NewIntField     (id, name, false, 0).SetDefault(row.X)  // nullable Spalte (*int32): nil → leer
field.NewBoolField    (id, name, required, false)      // Value: *bool
field.NewTimeField    (id, name, required, 0)          // Value: *int64 (Unix)
field.NewSelectField  (id, name, required, opts)       // Value: int32 (String-Options: StrValue string)
field.NewSelectField  (id, name, required, opts).SetMultiple(true)  // Values: []int32 (String-Options: StrValues []string)
field.NewSelectField  (id, name, required, opts).SetMultiple(true).SetSelectAll(true)  // + „Alle / Keine“-Toggle
field.NewModelField   (id, name, required, "group", 0) // Value: int32
// Subtypes auf TextField: "email" | "tel" | "url" | "password" | "textarea"
field.NewTextField(...).SetSuggestions("Wien", "Graz")        // feste Vorschläge (mat-autocomplete), freie Eingabe bleibt
field.NewTextField(...).SetSuggestionsURL(u, "dept")          // Vorschläge beim Tippen: POST {search, dept} -> [{id, name}]; Handler: builder.BindSuggest
```

### Abhängige Felder (Optionen vom Server nachladen)

`SetShowWhen` blendet ein Feld ein/aus, `SetReloadOn` lädt seinen **Inhalt** neu:

```go
reloadURL := xurl.NewUrlPrefix("/Portal/Thing/FormReload", "/api")
tags.BaseField.SetReloadOn(reloadURL, "status")   // beides Pflicht, sonst wird nichts exportiert

// Handler hinter reloadURL:
status, tags, fg := ctrl.buildThingForm(wc.UiContext())
if err := formbuilder.BindReload(c, fg); err != nil {   // nachsichtig: leeres Pflichtfeld ist ok
    return wc.BadRequest(err.Error())
}
tags.Options = ctrl.tagsForStatus(status.Value)
return c.JSON(http.StatusOK, response.NewReturnFields(fg.ExportPatch()))
```

Das Frontend postet **nur die Trigger-Werte**, behält Werte die es in der neuen Liste noch gibt und
verwirft den Rest. Filter erben das. Details + Grenzen in `references/form-fields.md`.

### Vorschläge für Textfelder (Autocomplete, Freitext bleibt)

Ein `TextField` kann Vorschläge anbieten, ohne die Eingabe auf sie zu beschränken — anders als
`SelectField` (Pflichtauswahl) und `ChipsField` (Mehrfachwerte). Feste Liste, Nachladen beim
Tippen oder beides; bei `SetSuggestionsURL` gehen die aktuellen Werte anderer Felder als Kontext mit:

```go
city := field.NewTextField("city", "CITY", false, "").
    SetSuggestions("Wien", "Graz", "Linz").                                  // list: [{id, name}], id == name
    SetSuggestionsURL(xurl.NewUrlPrefix("/Portal/City/Suggest", "/api"), "country")  // url + searchWith

// Handler hinter der URL: POST {"search": "gr", "country": 3} -> [{"id": "Graz", "name": "Graz"}]
country := field.NewIntField("country", "COUNTRY", false, 0)
search, err := formbuilder.BindSuggest(c, country)   // bindet NUR die übergebenen Kontextfelder, nachsichtig
if err != nil {
    return wc.BadRequest(err.Error())
}
var countryID int32
if country.Value != nil {   // geleertes Feld kommt als "" → Value nil
    countryID = *country.Value
}
return c.JSON(http.StatusOK, ctrl.citiesFor(countryID, search))   // []map[string]any{"id","name"}
```

Regeln: `search` ist im Body reserviert und wird als Kontext-ID ignoriert. Nur **enabled** Kontextfelder
werden gesendet und gebunden. Kommen die Vorschläge erst per `SetReloadOn`, initial `SetSuggestions()`
(leer → `list: []`) setzen — sonst rendert das Frontend erst ein normales Textfeld und tauscht das
Element beim Patch aus. Ein Reload-Patch der Liste löscht den getippten Text nie.

`ChipsField.SetSuggestionsURL` funktioniert genauso (gleicher Handler mit `BindSuggest`): der gewählte
Vorschlag wird als Freitext-Chip eingefügt, daher nur mit `FreeText` (Default) sinnvoll.

### Neue Option per Dialog anlegen („+“-Button)

`SetAddURL` zeigt neben Select/ModelList/Model/Chips einen „+“-Button; GET liefert den Dialog, der
POST meldet die neue Option zurück, das Feld übernimmt und selektiert sie:

```go
tags.BaseField.SetAddURL(xurl.NewUrlPrefix("/Portal/Tag/AddDialog", "/api"))

// GET  → wc.Component(dialog.NewDialogForm(fields, addURL, &header, nil, nil, nil))
// POST → nach BindAndValidate + Create:
return wc.Component(response.NewReturnDone().WithCreated(tag.ID, tag.Name).WithMessage("Angelegt", response.MessageSuccess))
```

`id` muss den JSON-Typ der vorhandenen Options-IDs haben (Zahl bei ModelList/Model, Zahl oder String bei Chips). Details in
`references/form-fields.md` (Abschnitt `SetAddURL`).

### FormBuilder

```go
fb := formbuilder.NewFormBuilder(wc.UiContext())
fb.AddField(nameField)

fields, _ := fb.BuildAddForDisplay()   // für form.NewForm
fg, _, _  := fb.BuildAdd()              // für BindAndValidate
if err := formbuilder.BindAndValidate(ctx, fg); err != nil {
    // err ist group.FieldErrors (alle Felder, id → Meldung); "fields" im 400 zeigt xiri-ng am Feld
    return ctx.JSON(http.StatusBadRequest, response.NewErrorResponseFromError(err))
}
// Werte direkt: if nameField.Value != nil { entity.Name = *nameField.Value }
```

### Filter-Typen (Single vs. Multi)

| Field                           | Go-Typ in `filters` map       |
| ------------------------------- | ----------------------------- |
| TextField                       | `string`                      |
| IntField                        | `int` (nicht `int32`; `Value` am Feld ist `*int32`); geleert: Key mit `nil` |
| BoolField                       | `bool`                        |
| TimeField                       | `int64`                       |
| SelectField                     | Option-Value-Typ              |
| SelectField + `.SetMultiple(true)` | `field.ModelListValue` (`[]int32`); bei String-Options `[]string` |
| ModelListField                  | `field.ModelListValue`        |
| ChipsField                      | `[]interface{}` (int64-IDs, String-IDs, Freitext); `IDs()`/`StrIDs()`/`Texts()` |

GORM-Integration (mit `, ok` Guards, leere Werte raus) → `references/table-filtering.md`.

### Responses

```go
response.NewReturnRefreshPage()          // Seite neu laden
response.NewReturnRefreshTable()         // Table reload
response.NewReturnGoto("/path")          // Navigation
response.NewReturnDone()                 // Fertig
response.NewReturnSuccess("Gespeichert") // Snackbar
resp.WithMessage("Text", response.MessageSuccess)
response.NewReturnInlineEdit().WithUpdates(upd).WithRefreshTable()
response.NewReturnPoll(statusUrl, 2000)  // selbst-pollender Button (.WithText / .WithButton)
response.NewButtonPatch().WithText("Erledigt").WithColor("success").Disable() // Button am Ende ändern (.WithButton)
tbl.SetPoll(2000)                        // Tabelle pollt selbsttätig (auto-refresh), solange gesetzt
```

### Farben / Button-Types

```go
core.ColorPrimary | Secondary | Tertiary | Accent | Warning | Error | Success
  // + Extended: Emerald/Red/Yellow/Green/Blue/Purple/Orange/Gray/LightGray/DarkGray/White/Black/Inherit
core.ButtonTypeRaised | Basic | Stroked | Flat | Fab | MiniFab | Icon | IconText
```

Bei den Kurzformen (`NewLinkButton`, `NewApiButton`, `NewDialogButton`, …) ist Position 5 der
Tooltip (`hint`), **nicht** das Icon. Icon per `.WithIcon("edit")`; sichtbar nur bei
`Icon`/`IconText`/`Fab`/`MiniFab` — Text mit Icon = `ButtonTypeIconText`.

## Wichtige Do-nots

- **Kein** `NewTextareaField` — `NewTextField` mit `.Subtype = "textarea"`. Vorschläge
  (`SetSuggestions`/`SetSuggestionsURL`) rendert eine Textarea nicht (`slog.Warn`).
- **Icon/Hint/Farbe-Reihenfolge nicht raten** — sie ist in jeder Funktion anders und `core.Color` nimmt jeden
  String. Tabelle in `references/components.md` → „Parameter-Reihenfolge Icon/Hint/Farbe“.
- **Kein** `NewMultiSelectField` — `NewSelectField(...).SetMultiple(true)`.
- **Kein eigener „Alle auswählen“-Button** neben einem Multi-Select — `SetSelectAll(true)` am `SelectField` (Frontend-Toggle über der Liste, wirkt auf die sichtbaren/gefilterten Optionen; nur mit `SetMultiple(true)`, sonst `slog.Warn`).
- **Kein** `NewDeviceListField` — `NewModelListField(id, name, required, "device", ids)`.
- **Kein `nil` als Default-Argument** bei Text/Int/Bool/Time — das sind Wert-Parameter, nicht
  Pointer. Nullwert übergeben (`""`, `0`, `false`). `nil` ist nur bei Slice/Map-Defaults erlaubt
  (`NewModelListField`, `NewArrayField`, `NewJsonField`).
- **`NewRowsField`** neben `NewArrayField` (Liste gleich aufgebauter Zeilen, Wert `[]map[string]any`, Fehler `items.2.label`):

  ```go
  items := field.NewRowsField("items", "POSITIONEN", true, []field.FormField{
      field.NewTextField("label", "BEZEICHNUNG", true, ""),
      field.NewBoolField("required", "PFLICHT", false, true),
  }).SetMaxRows(50).SetAddText("POSITION_HINZUFUEGEN")
  ```

- **Keine** URL-Strings konkatenieren — `*xurl.Url` via Controller-Helper.
- **`LoadPaginationParams` NACH `LoadFilterData`** (liest aus gespeicherten Filtern). Nur bei **Server-Side-Pagination** nötig — client-seitig (xiri-ng default) weglassen.
- **`ButtonsField`-Keys sind Strings** (`"0"`, `"1"`), nicht Ints.
- **Chips in Tabellen-Zellen**: `b.ChipsField(id, name, accessor)` (pure Display, accessor → `[]table.Chip`). Für editierbare Multi-Select-Chips siehe `WithEditableChipOptions(...)` (anderer Mechanismus).
- **Filter-Guards**: `if v, ok := filters[k].(string); ok && v != ""` — leere Werte erzeugen sonst falsche WHERE-Clauses. Nicht gesendete Filter-Keys **fehlen** in der Map (`LoadFilterData` setzt keine Field-Defaults, anders als `BindAndValidate`). Ausnahme: Felder mit `SetForm(false)` sendet der Client nie, deren Default kommt weiter mit (Einzelobjekt-Filter).
- **`SetReloadOn` braucht URL *und* Feld-IDs.** Fehlt eines, wird gar nichts exportiert und das Feld
  verhält sich wie ein normales — kein Fehler, nur wirkungslos.
- **Im Reload-Handler `BindReload`, nicht `BindAndValidate`.** Letzteres scheitert an leeren
  Pflichtfeldern, die mitten im Ausfüllen völlig normal sind.
- **Abhängige `ModelListField`/Treeselects ohne `URL` bauen.** Mit URL lädt das Frontend den Baum
  selbst und ignoriert die gepatchte Liste.
- **Kein `SelectField` oder `ChipsField`, wenn der Wert frei getippt werden darf** und die Liste nur
  hilft — `NewTextField(...).SetSuggestions(...)` bzw. `.SetSuggestionsURL(u, kontextIDs...)`.
- **Im Vorschlags-Handler `BindSuggest(c, kontextfelder...)`**, nicht `BindAndValidate`/`BindReload`:
  nur die übergebenen Felder werden gebunden, der Suchtext kommt als Rückgabewert.
- **Kein eigener „Neu anlegen“-Button neben einem Select** — `f.BaseField.SetAddURL(u)` und im
  Dialog-POST `NewReturnDone().WithCreated(id, name)` statt `RefreshPage`/`RefreshTable`.
