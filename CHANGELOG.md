# Changelog

Alle nennenswerten Änderungen an `github.com/xiriframework/xiri-go` werden hier festgehalten.

Format nach [Keep a Changelog](https://keepachangelog.com/de/1.1.0/),
Versionierung nach [Semantic Versioning](https://semver.org/lang/de/).

## [Unreleased]

## [0.11.1]

### Changed

- **Documentation only, no code changes.** `ReturnPoll` is for self-polling buttons, not for the status endpoint of a
  waiting dialog: it always sends `done: true`, which the dialog reads as "finished". Use `dialog.NewDialogWaitingNotDone()`
  there.
- `TreeConfig.PersistStateKey`: without a key, the expand state survives reloads (xiri-ng 0.11.1 or later), but not the table.

## [0.11.0]

### Removed

Vor 1.0 entfernt; wo nicht anders vermerkt, waren sie als deprecated markiert.

- **`TableBuilder.Text2Field`, `Text2IntField`, `Text2FloatField`, `Text2DateTimeField`, `Text2DateField`,
  `Text2DistanceField`, `Text2SpeedField`, `Text2BoolField`, `Text2TimeLengthField`:** Ersatz ist jeweils
  das `…NField` mit Slice statt `[2]`-Array (`TextNField`, `IntNField`, `FloatNField`, `DateTimeNField`,
  `DateNField`, `DistanceNField`, `SpeedNField`, `BoolNField`, `TimeLengthNField`).
- **`Icon.WithOptions`, `Icon.WithOption`:** Custom-Payload über `WithData`, Top-Level-Felder über das
  `options`-Argument von `icon.NewIcon`.
- **`FieldBuilder.WithColumnOrder`, `FieldBuilder.WithAccess`:** ersatzlos, beide waren wirkungslos. Eine
  geschützte Spalte gar nicht erst in die Tabelle aufnehmen.
- **`TableBuilder.SetQuery`:** ersatzlos, xiri-ng hat `options.query` nie gelesen. Das Feld
  `TableOptions.Query` und der Key `query` im Tabellen-JSON entfallen ebenfalls.
- **`formatter.FormatTimestampFullDate`:** `FormatTimestampDateTime` verwenden.
- **`field.ModelField.Filter`:** `Params` verwenden.
- **`table.FieldMetaTypeText2`:** nicht deprecated, ersatzlos. Seit den `Text2…Field` liefert kein Feld mehr den Typ `text2`.
- **`SetURL` und `WithReload` bei `barchart`, `bulletchart`, `calendar`, `gantt`, `gaugechart`, `heatmap`,
  `linechart`, `piechart`, `progress.Progress`, `progress.MultiProgress`, `sankey`, `stat`, `statgrid` und `tree`,
  dazu `chart.BaseChart.SetURL`, `SetReload`, `HasURL` und `PrintAjaxData`:** nicht deprecated, aber nie
  funktionsfähig. xiri-ng lädt bei diesen Typen nicht nach, die Komponente blieb leer oder stürzte ab. Zum Nachladen
  die Komponente in eine Card oder ein Expansion-Panel mit `SetURL` packen. `SetURL` bleibt bei card, list,
  multistat, table, query und expansion.

### Changed

- **Abhängigkeiten aktualisiert.** `labstack/echo/v4` 4.16.6, `modelcontextprotocol/go-sdk` 1.9.1 und
  `google/jsonschema-go` 0.4.4, dazu indirekt `golang.org/x/net` 0.65.0 (schließt GO-2026-7051). Keine API-Änderung.
- **Stabilitätsregel ab 1.0** (README „Stabilität“); `release.sh` prüft die Versionsnummer per `gorelease` gegen
  den letzten Tag.
- **`Button.WithOptions` und `Button.WithOption` sind nicht mehr deprecated.** Sie bleiben für strukturelle
  Top-Level-Felder; Custom-Payload gehört weiter in `WithData`.

### Added

- **Paket `protocol`: Protokollversion des JSON-Formats.** `protocol.Version` (1) und `protocol.Middleware()`, die
  den Header `X-Xiri-Protocol` auf jede Antwort setzt und per `Access-Control-Expose-Headers` auch für
  Cross-Origin-Frontends lesbar macht. xiri-ng warnt im Dev-Modus, wenn die Versionen abweichen.
  Optional: ohne Middleware ändert sich nichts.
- **`schema.Validate` für KI-erzeugtes Seiten-JSON:** nimmt eine Komponente oder eine Seite (Array) und meldet
  jeden Verstoß als `<JSON-Pointer>: <Grund>`, auch in Kind-Komponenten, höchstens 20 Zeilen. `schema.JSON`
  liefert die Schema-Datei.
- **MCP-Resource `xiri://schema`:** Der MCP-Server bietet das Komponenten-Schema als Resource an; die Tools
  `read_page` und `act` bleiben unverändert.
- **Paket `schema`: JSON Schema aller Komponententypen.** Je Typ ein Struct `<Name>Data` (z. B. `stat.StatData`),
  der das `data`-JSON von `Print` beschreibt; `schema/xiri.schema.json` und `schema.Validate`. `Print` und
  `PrintData` sind unverändert.
- **Golden-Files (`golden/`):** das echte `Print`-JSON jedes Komponententyps als Testdatei, gegen die xiri-ng rendert.

### Fixed

- **CSV-Export: ein einzelnes `-` (leeres Datum) bekommt kein `'` mehr vorangestellt.** Es ist keine Formel.
- **`heatmap` und `gantt` senden `xLabels`/`yLabels` bzw. `rows` ohne Builder-Aufruf als `[]` statt `null`.** xiri-ng
  stürzte bei `null` ab.
- **`component/timeline`: `Print()` liefert die Einträge unter `data`.** Bisher standen `items` und `orientation`
  auf oberster Ebene; xiri-ng liest `obj.data` und brach beim Rendern mit einem TypeError ab. Jetzt
  `{"type":"timeline","data":{"items":[…],"orientation":…},"display":…}` wie bei allen anderen Komponenten.
  Gefunden durch die neuen Golden-Files.

## [0.10.1]

### Changed

- **Abhängigkeiten aktualisiert.** `labstack/echo/v4` 4.16.5 und `xuri/excelize/v2` 2.11.1 (Patch-Releases), dazu
  indirekt `golang.org/x/net` 0.62.0. Keine API-Änderung.

## [0.10.0]

### Fixed

- **Excel-Export ohne Apostroph.** Text, der mit `=`, `+`, `-` oder `@` beginnt, bekam auch im Excel-Export (Daten
  und Kopfzeile) ein `'` vorangestellt, das dort sichtbar im Wert stand (`'-12,50`). Eine xlsx-Textzelle ist nie eine
  Formel, der Schutz entfällt dort. Im CSV bleibt er, lässt aber reine Zahlen durch (`-12,50`, `-1.234,56`, `+1234`).

### Changed

- **Mehrfach- und Text2-Zahlenfelder exportieren Zahlen.** `IntNField`, `FloatNField`, `DistanceNField` und
  `SpeedNField` liefern für CSV/Excel `[]table.ExportNumber` statt `[]string`: im CSV mit Dezimalzeichen des Locale,
  im Excel als Zahlenzellen mit Zahlformat. `Text2IntField` und `Text2FloatField` werden nicht mehr zu `"a - b"`
  verbunden, sondern wie die N-Felder auf zwei Spalten „Name“ und „Name 2“ aufgeteilt, immer beide, auch wenn der
  zweite Wert 0 ist. Wer den Export nach Spaltenposition einliest oder `GetData(ctx, OutputCSV/OutputExcel)` für
  diese Felder auswertet, muss nachziehen. Kein xiri-ng-Update nötig.

## [0.9.5]

### Added

- **Chat: Aktivitätsanzeige.** `chat.Page.Activity(text, since)` gibt `activity: {text, since?}` aus, z. B. „Agent
  arbeitet … (Bash)“. Der Client zeigt die Zeile über der Eingabe und zählt die Dauer ab `since` selbst hoch.
  Jede Seite ersetzt den Stand, ohne Aufruf (oder mit leerem Text) wird ausgeblendet; das gilt auch für `WithPage`
  und `Stream.Send`. Bei SSE muss die App deshalb auch beim Ende der Arbeit ein Event senden. Das SSE-Beispiel in
  der Doku sendet jetzt direkt nach `NewStream` den aktuellen Stand. Braucht xiri-ng >= 0.10.5; ältere Clients
  ignorieren das Feld.
- **Chat: Nachrichten als Markdown.** `chat.Message.Markdown()` setzt `"format": "markdown"`, der Client rendert den
  Text dann wie die Markdown-Komponente. Gedacht für Antworten eines Agenten, Nutzertext bleibt Klartext. Braucht
  xiri-ng >= 0.10.5 und `marked` in der App, sonst erscheint der Text als Klartext.
- **Markdown-Komponente** (`component/markdown`): `markdown.New(text)` zeigt Überschriften, Listen, Tabellen und Code.
  Roh-HTML im Text erscheint als Text (nur ein nacktes `<br>` bricht um), das Ergebnis läuft zusätzlich durch Angulars
  Sanitizer. Passt damit für Text von Nutzern oder einem LLM. Der Text wird nicht übersetzt.
- **Radar-Diagramm** (`component/radarchart`): `radarchart.New(id).Indicator(name, max).Series(name, color, values...)`,
  `Area()` füllt die Flächen.
- **Streudiagramm** (`component/scatterchart`): `scatterchart.New(id).Axes(x, y).Series(name, color, scatterchart.P(x, y, name)...)`.
- **Liegende Balken:** `barchart.Horizontal()` für die Modi simple und stacked.
- Die neuen Komponenten brauchen xiri-ng >= 0.10.5; Markdown zusätzlich `marked`, die Diagramme `echarts`.

## [0.9.4]

### Changed

- **Icon-Spalten exportieren den Hint statt des Rohwerts.** CSV, Excel und PDF einer `IconFieldFromSet`-Spalte
  zeigen jetzt den Text, den der Nutzer im Web als Tooltip sieht: den Row-Hint aus `WithRowHint`, sonst den
  übersetzten Icon-Hint, sonst wie bisher den Wert (also „Storniert“ statt „cancelled“). Das Web-JSON bleibt
  unverändert. Eigene PDF-Renderer (`GetFieldMetas` + `GetData(ctx, OutputPDF)`) bekommen damit ebenfalls den
  Hint; wer dort den Wert braucht, setzt `WithPDFFormatter`. Den Rohwert für alle Ausgaben stellt
  `.WithFormatter(table.FormatterFunc(func(v any, _ table.Row, _ table.OutputType, _ *core.UiContext) any { return fmt.Sprint(v) }))`
  wieder her. Kein xiri-ng-Update nötig.

## [0.9.3]

### Fixed

- **Optionales `IntField` lässt sich leeren.** xiri-ng sendet ein geleertes Zahlenfeld als `""`, `IntField.Parse`
  antwortete darauf mit 400 („value "" is not an int32“). Jetzt heißt `""` „kein Wert“: optional → `Value == nil`,
  `required` → Fehler `required`. Bewusst nicht der Default, denn der ist im Edit-Formular der gespeicherte Wert und
  bliebe sonst still erhalten. Gilt auch in Filtern (Key vorhanden, Wert `nil`) und in Rows-Unterfeldern. Achtung:
  Code, der bei optionalen Feldern `*f.Value` ohne nil-Check liest, panict jetzt beim Leeren. Das betrifft auch
  `BindReload`- und `BindSuggest`-Handler: Dort blieb ein geleertes Feld bisher still auf dem Default, jetzt ist
  `Value == nil` (die Suggest-Beispiele in der Skill-Doku sind entsprechend angepasst). Kein xiri-ng-Update nötig.

### Added

- **`IntField.SetDefault(*int32)`:** Wert aus einer nullable Spalte setzen. Bei `nil` wird das Feld leer angezeigt
  und bleibt beim Speichern leer. Ein Pointer direkt in `Default` scheitert weiterhin beim Validieren.

## [0.9.2]

### Fixed

- **Buttons sind wieder per Tastatur erreichbar.** `NewButton` setzte `tabIndex` ohne Angabe auf `-1`, dazu
  `form.NewForm` und `DefaultFormButtons` für den Back-Button. Damit waren Api-, Dialog-, Download- und Form-Buttons
  keine Tab-Stops, und der Hint gesperrter Buttons war nur per Maus erreichbar. Jetzt wird `tabIndex` nur gesendet,
  wenn er per `WithTabIndex` gesetzt ist; wer `-1` will, setzt `WithTabIndex(-1)`. Nur zusammen mit xiri-ng ≥ 0.10.2
  ausrollen: ältere Versionen geben Link-Buttons sonst zwei Tab-Stops.

## [0.9.1]

### Added

- **`table.ReorderRequest.After`:** Der Drop-Request trägt jetzt auch die ID der sichtbaren Zeile direkt über der
  Ablagestelle (`nil` ganz oben). Mit Filter-Formular war ein Drop unter die letzte sichtbare Zeile bisher nur als
  `before: null` erkennbar, also „ans Ende der ganzen Liste“; `After` sagt, wohin die Zeile tatsächlich gehört.
  Additiv: bestehende Handler laufen weiter. Gesendet wird `after` ab xiri-ng 0.10.1.

## [0.9.0]

### Added

- **`field.ChipsField`: Optionen mit String-ID.** `SelectOption{Value: "eth0", …}` gilt jetzt als Option statt als
  Freitext; `StrIDs()` liefert diese Chips. Ein Freitext gleich dem `Value` einer String-Option zählt als Option.
- **`ChipsField.SetSuggestionsURL(u, searchWith...)`:** Vorschläge beim Tippen wie bei `TextField`, Handler mit
  `builder.BindSuggest`. Der gewählte Vorschlag wird als Freitext-Chip eingefügt. Braucht xiri-ng ≥ 0.10.0.
- **`TableButton.WithSelectCount(min, max)`:** Select-Buttons und Bulk-Actions sind nur aktiv, solange die Anzahl
  ausgewählter Zeilen passt (0 = keine Grenze), z. B. `WithSelectCount(2, 2)` für „genau zwei Zeilen vergleichen“.
  Export `selectMin`/`selectMax`. Braucht xiri-ng ≥ 0.10.0.
- **`field.SelectField` mit String-Werten:** `SelectOption{Value: "allow", …}` landet nach dem Binden in
  `StrValue` (einfach) bzw. `StrValues` (`SetMultiple(true)`), statt mit „cannot convert string to int32“ zu
  scheitern. Im Filter- und Rows-Pfad liefert eine String-Mehrfachauswahl `[]string`. `Value`/`Values` bleiben für
  Zahlen-Options unverändert; gemischte Options gehen nur bei Einzelauswahl. Kein xiri-ng-Update nötig.
- **`TableBuilder.SetReorderURL(u)`: Zeilen per Drag&Drop umsortieren.** Das Frontend schickt nach dem Drop
  `{id, before}` (`table.ReorderRequest`, `before: null` = ans Ende der ganzen Liste) und lädt die Tabelle neu.
  Ziehbar nur unsortiert, ohne Suchtext und mit allen Zeilen auf einer Seite; `Build` warnt ohne sichtbares Feld
  `id` und bei `ServerSide`/`Tree`. Braucht xiri-ng ≥ 0.10.0.
- **`TableButton.WithDisabled(bool)`:** sperrt Select-Buttons, Bulk-Actions und Tabellen-Buttons. An Select-Buttons und
  Bulk-Actions braucht das xiri-ng ≥ 0.10.0.

### Changed

- **`ChipsField.Texts()` liefert String-Options nicht mehr**, nur noch echten Freitext. Wer sie dort gelesen hat,
  wechselt auf `StrIDs()`.
- **`ChipsField.SetFreeText(false)` wirkt:** `Validate` lehnt Strings ohne passende Option mit `not_allowed` ab, der
  Export enthält `freeText: false`. Bisher war die Einstellung wirkungslos. Das Frontend sperrt Freitext erst ab
  xiri-ng 0.10.0.
- **`SetAddURL` an Chips:** `WithCreated` darf auch eine String-ID liefern (ebenfalls ab xiri-ng 0.10.0).

### Documentation

- **Skill-Doku `xiri-go-expert`:** neue APIs beschrieben (`ChipsField.StrIDs`/`SetFreeText`/`SetSuggestionsURL`,
  `SelectField.StrValue`/`StrValues`, `TableBuilder.SetReorderURL`, `TableButton.WithSelectCount`/`WithDisabled`);
  `components.md` nennt den Hint als Tooltip am gesperrten Button (xiri-ng ≥ 0.10.0).

## [0.8.5]

### Added

- **`dialog.HandleDelRequestWithDialog`.** Wie `HandleDelRequest`, aber mit fertigem Dialog, etwa für eigene
  Button-Texte oder einen Warndialog. `HandleDelRequest` bleibt unverändert.

### Documentation

- **Skill `references/dialogs.md`:** `HandleDelRequestWithDialog` mit Beispiel, Button-Texte als Übersetzungsschlüssel;
  neue Eval für den Delete-Handler.

## [0.8.4]

### Documentation

- **Skill `references/pages.md`: vertikale Abstände im Grid (xiri-ng 0.8.0).** Der row-gap liefert den Abstand,
  page-header/section/table & Co. verlieren im Grid ihr margin-bottom. Grid-Spalten als `minmax(0, 1fr)` korrigiert.

## [0.8.3]

### Security

- `golang.org/x/net` 0.57 → 0.61: behebt GO-2026-6603, GO-2026-6610, GO-2026-6611, GO-2026-6612 und GO-2026-6617
  (HTTP/2). Weitere Module aktualisiert, u. a. `labstack/echo/v4` 4.16.0.

### Changed

- **Mindestversion Go 1.26** (`go.mod`), weil `golang.org/x/net` ab 0.60 sie voraussetzt.

## [0.8.2]

### Added

- **`chat.New`: Chat-Komponente (Typ `chat`).** Messenger-artiger Verlauf mit Eingabe, eigene Nachrichten rechts
  mit Status (`Sent`, `Delivered`, `Read`), fremde mit Name und Avatar. Aktualisierung per `WithPoll(sekunden)` oder
  `WithStream(url)` (SSE). Helfer für die Endpunkte: `NewPage`/`Add`/`HasOlder` (Seiten mit Änderungs-Cursor),
  `SendResult`, `ParseSend` (Trim, Pflicht, Länge in Zeichen, `clientId` ≤ 64), `Cursor` (Last-Event-ID vor
  `?cursor=`) und `NewStream` mit `Send`/`Ping`. `WithHeight` ist optional (Standard `60vh`). Braucht xiri-ng mit
  `chat`-Unterstützung.
- **`field.NewRowsField`: Formularfeld mit wiederholbaren Zeilen (Typ `rows`).** Unterfelder (`text`, `number`,
  `bool`, `select`) beschreiben eine Zeile, der Wert ist `[]map[string]any` (`Value`), Schlüssel = Unterfeld-ID;
  `number`-Zellen sind immer `int`. Parse und Validate laufen je Zelle über die Unterfelder (Trim, Pflicht, Pattern,
  Min/Max), dazu `SetMinRows`/`SetMaxRows`, `SetUnique` (Code `duplicate`, Fehler am ersten sichtbaren Unterfeld)
  und die UI-Schalter `SetSortable`, `SetAddable`, `SetRemovable`, `SetCopy`, `SetColumnWidth`, `SetAddText`.
  Leere Zeilen werden verworfen, Werte gesperrter Unterfelder nimmt der Server nicht vom Client. Unterfelder mit
  `SetForm(false)` stehen weder in `fields` noch in den Zeilenwerten des Exports und werden nicht vom Client
  übernommen; der Export enthält je Zeile nur Unterfeld-Schlüssel. Ein gesperrtes Feld behält seine Zeilen über
  `SetDefault(rows)`. Zellfehler stehen in `group.FieldErrors` unter `"<feld>.<zeile>.<unterfeld>"` (z. B.
  `items.2.label`), der Banner nennt „Positionen 3 · Bezeichnung“. Neu dafür: `FormGroup.AddFieldError`.
  `ExportForFrontendWithValues` nimmt den Wert auch als Struct-Slice (JSON-Tags = Unterfeld-IDs). Braucht xiri-ng
  mit `rows`-Unterstützung.

## [0.8.1]

### Fixed

- **Skill-Doku: `SetHide(true)` und Dialog-Buttons in `links.Links`.** Ein verstecktes Feld ist unsichtbar,
  sein Wert wird aber mitgesendet und validiert. Das gilt erst ab xiri-ng 0.7.0,
  vorher verwarf das Frontend solche Felder, und der Server bekam stumm den Default. Dialog-Buttons in einer
  Links-Karte werten ab derselben Version die ganze Antwort aus (`NewReturnGoto`, `NewReturnRefreshTable`,
  `NewReturnRefreshPanel`), bis 0.6.1 wirkte nur `NewReturnRefreshPage`.
- **Skill-Doku und Doc-Kommentar: `NewReturnRefreshTable` und Query-Ergebnis als Panel.** Ab xiri-ng 0.7.0
  lädt ein Top-Button (`SetButtonsTop`) mit `RefreshTable` nur die Tabelle statt Seite
  und Tabelle. Eine statische Tabelle (`SetData`) verhält sich wie bei `RefreshPanel` (nächstes Panel mit URL, sonst
  die Seite), statt nichts zu tun. Das Ergebnis einer Query mit URL ist ein Panel: `RefreshPanel` aus einer Aktion
  darin führt die Abfrage mit dem aktuellen Filter neu aus.

## [0.8.0]

### Fixed

- **`dialog.NewDialogForm` mit `header == nil`** stürzt nicht mehr ab, der Dialog hat dann keinen Titel.
- **`FileField` sendet `max` und `accept`.** Die bisherigen Keys `maxSize`/`allowedTypes`/`allowedExtensions`
  las xiri-ng nie, im Browser gab es weder Größenlimit noch Typfilter. `accept` sind `AllowedTypes` und
  `AllowedExtensions` kommagetrennt. Achtung: xiri-ng bis 0.6.0 verwirft eine zu große Datei ohne Meldung
  an den Nutzer, das Feld bleibt einfach leer; erst die nächste xiri-ng-Version zeigt eine Meldung.
- **Card mit `WithCollapsed(true)` lässt sich wieder öffnen:** sie sendet jetzt immer auch
  `collapsible: true`, auch nach `WithCollapsible(false)`. Vorher blieb sie ohne `WithCollapsible(true)` zu.
- **`TimeField` mit Subtyp `"time"`** (oder einem anderen unbekannten) rendert als `datetime`, `type` und
  `subtype` gleichermaßen. xiri-ng hatte für `time` keinen Renderer.
- **Hint-Warnung bei `NewTableButton`** nennt das Icon (es liegt dort in `text`).
- **Godoc und Skill-Doku:** `Card.WithReload` ist ein manueller Reload-Button (kein Polling, nur mit
  `SetURL`). `SetAccess`/`SetScenario`/`DBName` an Formularfeldern sind reine Metadaten. CSV-/Excel-Export
  braucht keinen `switch` auf `GetOutputType()`, `wc.Data(tbl)` liefert ihn (die Beispiele nannten nicht
  existierende `wc.CsvFromTable`/`wc.ExcelFromTable`). `FileField` ist als Data-URL im Formular-JSON
  dokumentiert, nicht als Multipart-Upload.

### Added

- **`slog.Warn` bei wirkungslosen Kombinationen:** `SelectField` mit `SelectAll` ohne `Multiple`,
  `TextField` mit Subtyp `textarea`/`html` und Vorschlägen (`SetSuggestions` mit Werten oder
  `SetSuggestionsURL`), Card mit `WithReload(true)` ohne `SetURL` (einmal pro Instanz beim Export bzw.
  `Print`) und Tabellen mit `SetSaveState(true)` ohne `SetSaveStateId` (bei `Build`).
- **Godoc und Skill-Doku zur Parameter-Reihenfolge**, wo gleiche Typen nebeneinander stehen: Icon/Hint/Farbe
  in `NewIcon`, `NewTableButton`, `AddButton`, `AddMenu`, `AddMenuItem`, `IconSet.Add`, `NewInfoPoint`;
  `NewCard`, `NewBoolField`, `NewUrlPrefix`, Dialog-Header-Position. CSV/Excel-Export ist per Default an,
  der Button erscheint aber nur mit `tbl.SetURL`. `InlineEdit.WithRefreshTable`/`WithRefreshPage`: der
  letzte Aufruf gewinnt.

### Changed

- **`FileField.Validate` prüft serverseitig.** Erwartet wird, was xiri-ng schickt: `[{name, data}]` mit
  `data` als `data:<mime>;base64,…`. Geprüft wird `MaxSize` pro Datei an den dekodierten Bytes (neuer Code
  `max_size` mit `{max}`, deutlich zu große Payloads schon vor dem Dekodieren), `required` auch bei leerer
  Liste. Einträge ohne `name`, ohne Data-URL oder mit kaputtem Base64 sind ein Fehler. **Bricht Aufrufer,**
  die einen anderen Wert übergeben, etwa einen reinen Dateinamen als String. Den MIME-Typ prüft Go nicht.

### Deprecated

- **`FieldBuilder.WithColumnOrder`** hatte nie eine Wirkung, Spalten erscheinen in Einfügereihenfolge.
- **`FieldBuilder.WithAccess`** (Tabelle) wurde weder exportiert noch ausgewertet. Eine geschützte Spalte
  rollenabhängig gar nicht erst aufnehmen.

## [0.7.1]

### Added

- **Deaktivierte Menüeinträge mit Begründung: `table.AddMenuEntries[T]` + `table.MenuEntry`.**
  Wie `AddMenu`, der Accessor liefert aber pro Eintrag `MenuEntry{URL, DisabledHint}`. Ein
  nicht-leerer `DisabledHint` zeigt den Eintrag deaktiviert und erklärt den Grund im Tooltip
  (z. B. „Stornieren" bei einer schon verbuchten Rechnung); beide Felder leer blendet ihn aus,
  `nil` den ganzen Button. Der Hint geht unübersetzt raus wie bei `WithRowHint`. `AddMenu` bleibt
  unverändert. **Braucht ein xiri-ng-Release nach 0.5.0**; ältere Frontends behandeln den
  gesperrten Eintrag als URL.

## [0.7.0]

### Added

- **Übersetzbare Prüffehler.** Benutzerrelevante Feldfehler sind jetzt `*field.ValidationError`
  mit `Code` und `Params`; `Error()` bleibt der bisherige englische Text. Hat der `UiContext` eine
  `TranslateFunc`, übersetzt die FormGroup den Key `validation.<Code>` und setzt `{field}`
  (übersetzte Feldbeschriftung) sowie die Params ein, z. B. `validation.max_length` →
  `Höchstens {max} Zeichen`. Codes: `required`, `min_length`/`max_length` `{min}`/`{max}`,
  `pattern`, `min`/`max` `{min}`/`{max}`, `min_items`/`max_items` `{min}`/`{max}`, `not_allowed`,
  `not_past`, `not_future`, `min_date`, `max_date`, `range_order`. Die Texte liefert die App;
  fehlt ein Key (oder liefert die Funktion `""`), bleibt der englische Text. Greift in
  `BindAndValidate`/`BindFromMap`, `ParseValues(Sparse)`, `ValidateValues`,
  `ParseAndValidate(Sparse)` und damit auch in Tabellenfiltern. Neu: `FormGroup.FieldErrorMessage`,
  `FormGroup.WrapFieldErrors`.
- **`table.ExportNumber{Value, Decimals}`** für Zahlenzellen in CSV/Excel. Eigene CSV-/Excel-Formatter
  können `ExportNumber` oder eine native Zahl (`int`, `int64`, `float64` …) liefern, dann wird
  die Zelle als Zahl ausgegeben. Damit lässt sich z. B. eine `TextField`-Spalte mit der Anzeige
  `€ 1.234,56` als Zahl exportieren.
- **`formatter.UsesCommaDecimal(loc)`** ist jetzt öffentlich (bisher paketintern).

### Changed

- **CSV-/Excel-Export liefert Excel-taugliche Zahlen.** Integer, Float, Distance, Pressure und
  Speed kommen als `ExportNumber` aus dem Formatter.
  - CSV: Das Dezimalzeichen folgt dem Locale (`de`: `1234,57`, `en`: `1234.57`), ohne
    Tausendertrenner und nie in Exponentialschreibweise.
  - Excel: Die Werte sind numerische Zellen mit dem Format `#,##0` bzw. `#,##0.00`.
  - Negative Zahlen bekommen kein `'` mehr. Der Formel-Schutz für Text bleibt.
  - Ist der Wert `nil`, bleibt die Zelle leer. `NaN`/`±Inf` werden als Text mit Formel-Schutz
    ausgegeben. Integer außerhalb ±2^53 bleiben exakt (natives `int64`, Excel ohne Zahlenformat).
  - Die CSV beginnt jetzt mit der UTF-8-BOM, sofern sie nicht leer ist.
  - Wer maschinell einliest und einen Punkt erwartet, liefert per `WithCSVFormatter` einen String.
- **Banner nennt die Feldbeschriftung statt der ID**, sobald der `UiContext` eine `TranslateFunc`
  hat: `err.Error()` lautet dann `Ort: Höchstens 50 Zeichen` statt `ort: …`. Der konkrete
  Fehlertyp ist in diesem Fall ein Wrapper um `group.FieldErrors`; `errors.As(err, &fe)` und
  `response.NewErrorResponseFromError` funktionieren unverändert, eine Typ-Assertion
  `err.(group.FieldErrors)` nicht mehr — auf `errors.As` umstellen. Ohne `TranslateFunc` ändert
  sich nichts.

## [0.6.0]
### Added

- **`SetAllowedFunc` an `ModelField`/`ModelListField`: serverseitige Autorisierung gewählter IDs.**
  `func(ids []int32) bool` ersetzt die Prüfung gegen die angebotene Liste — gedacht für Felder
  mit `URL` (Server-Suche, Treeselect), deren IDs der Server sonst nicht kennt. Der Hook sieht
  weder IDs aus `Sub` (immer abgelehnt) noch den unveränderten Default noch bei `ModelField` die
  `0`; `ModelListField` ruft ihn einmal mit allen übrigen IDs auf, bei keiner übrigen ID gar nicht.
  `false` lehnt ab (`… is not an allowed option`, bei `ModelListField` ohne konkrete ID). Eigene
  Fehler (DB) loggt die App selbst und gibt `false` zurück — der Validierungstext geht an den
  Client. Den Benutzer bindet die App per Closure, `UiContext` kennt ihn nicht. Empfehlung: bei
  jeder `URL` setzen. Greift in `BindAndValidate`, Tabellenfiltern und `BindReload` (dort bleibt
  der Default).

### Security

- **Doku: HTML-Komponenten escapen Record-Daten.** Die Beispiele für `HtmlField` und
  `layout.NewHtml` (Adress-Dialog) betteten Record-Daten ungeescaped ein. Sie nutzen jetzt
  `html.EscapeString`, und `descriptionlist` `Type("html")` sowie `info.WithHtml()` warnen jetzt
  ebenfalls. xiri-ng sanitisiert HTML ab der nächsten Version selbst: Scripts, Handler, `style`,
  `id` und `data-*` fallen dabei weg.

### Fixed

- **Direkt gesetzte Defaults an `ModelField`/`ModelListField` beim Binden.** Ein per
  `f.Default = 42` (`int` statt `int32`) gesetzter Default wurde von `BindValue` nicht übernommen,
  `Value` blieb still `0` und überschrieb beim Speichern den aktuellen Wert. Jetzt wird er wie ein
  Request-Wert nach `int32` gewandelt. Ein `ModelListField`-Default als `[]int32` (statt
  `ModelListValue`) ließ `Parse` paniken und wird jetzt angenommen; andere Typen (auch beim
  Multi-`SelectField`) liefern einen Fehler statt eines Panics. Das gilt für `BindAndValidate`,
  `BindFromMap` und `BindReload` und ebenso für `FormGroup.ParseValues`/`ParseAndValidate(Sparse)`
  (auch Tabellenfilter): dort läuft der Default jetzt durch `Parse`, wie beim Binden.
  **Verhaltensänderung** in diesen Group-Pfaden: ein `TextField`-Default wird wie beim Binden
  getrimmt, ein ungültiger Default ist ein Feldfehler statt eines durchgereichten Rohwerts.

- **Direkt gesetzte Defaults an `SelectField` (single, auch Radio) und `ChipsField`.** Ein
  `f.Default = 2` (`int` bei `int32`-Optionen) bzw. `[]string{…}` wurde von `ParseAndValidate` und
  Tabellenfiltern als ungültig abgelehnt, obwohl das Binden ihn annahm. `Parse` normalisiert den
  Default jetzt wie einen Request-Wert. **Verhaltensänderung:** numerische Chips-Defaults kommen als
  `int64` und werden gegen die Optionen geprüft; ein Select-Default ohne passende Option ist schon in
  `ParseValues` ein Feldfehler.

- **`TimeRangeField`/`TimeLimitField`/`GeoformField` mit Default ließen sich nicht binden,** wenn
  das Feld im Request fehlte (z. B. per `showWhen` versteckt) — bei disabled oder `Form=false`
  **immer**: `BindAndValidate`/`BindFromMap` schickten den typisierten Default als Request-Wert
  durch `Parse` (`timerange field expects map with start/end`, beim `NewTimeLimitField` schon mit
  dem Konstruktor-Default), `BindReload` ließ `Value` still `nil`. Die Bind-Pfade (auch
  `BindSuggest`) binden den Default jetzt wie `FormGroup.ParseValues` über `Parse(nil)`.
  `IntField` bindet dabei `int`-, `int32`- und `int64`-Defaults. **Verhaltensänderung:** ein
  direkt gesetzter `int`- oder `time.Time`-Default am `TimeField` kommt in `ParseValues` und
  Tabellenfiltern als `int64` (wie ein Request-Wert).

- **`GeoformField`/`TimeLimitField` prüfen Zahlen-Strings vollständig.** `Validate` las per
  `fmt.Sscanf` nur den Anfang: `"45 ,0)) UNION…"`, `"NaN"` oder `"7abc"` gingen durch und kamen
  unverändert bei der App an. Jetzt müssen Koordinaten und Radius ganze, endliche Dezimalzahlen sein,
  Stunden/Minuten 1–2 Ziffern. Timelimit prüft das auch bei `check: false`. **Verhaltensänderung:**
  Koordinaten als String mit Leerzeichen oder Hex werden abgelehnt; ein Timelimit-Wert der App
  außerhalb von 1–2 Ziffern blockiert das Speichern jetzt auch bei `check: false`.

- **`ModelField`/`ModelListField` akzeptieren nur angebotene IDs.** Bisher prüfte `Validate` nur
  den Typ; wer am Frontend vorbei postete (curl, MCP `act`), konnte jede Datensatz-ID binden,
  auch fremde (IDOR), in Formularen wie in Tabellenfiltern. Jetzt muss die ID in `Options`
  (aus `LoaderFunc`), sonst in `List` stehen und darf nicht in `Sub` sein — dieselbe Menge, die
  exportiert wird. Der unveränderte Default (aktueller Wert des Datensatzes, sofern nicht in `Sub`) und bei `ModelField`
  die `0` („nichts gewählt") gehen immer durch — den Default daher nur aus serverseitig
  autorisierten Daten setzen, nie aus Request-Input. Ist ein `LoaderFunc` gesetzt und die Liste leer — auch weil das Formular ohne
  `UiContext` gebaut wurde und `LoadOptions` nie lief —, wird jede andere ID abgelehnt.
  **Nicht geprüft** (nur `Sub`) wird bei gesetzter `URL` (Server-Suche/Treeselect liefert IDs
  außerhalb der Liste) und bei Feldern ohne Loader und ohne `List` (z. B. Optionen erst per
  `SetReloadOn`): dort muss die App die ID selbst autorisieren, am einfachsten per `SetAllowedFunc`
  (siehe Added). Eine `int64`-ID außerhalb des int32-Bereichs wird abgelehnt. Der Fehler lautet
  `model field <id>: id <n> is not an allowed option` (bzw. `modellist field …`).

- **Disabled-Felder in `FormGroup.ParseValues`/`ParseAndValidate(Sparse)` sind nicht mehr vom
  Client setzbar.** Bisher ignorierte nur `BindAndValidate` den Client-Wert eines disabled Felds;
  der Group-Pfad und damit jeder Tabellenfilter (`LoadFilterData`) übernahm ihn. Ein gesperrter
  Filter (z. B. eigener Mandant) ließ sich per curl oder MCP `act` überschreiben. Jetzt gilt wie
  bei `Form=false` immer der Default, auch im Sparse-Pfad. **Verhaltensänderung:** Ein ungültiger
  Default an einem disabled Filter lässt den Filter-Request jetzt scheitern.

- **`TextField.Pattern` wird exportiert und geprüft.** Das Feld stand seit jeher im Struct und in
  der Doku, wurde aber nie gelesen: weder kam `pattern` beim Frontend an, noch prüfte `Validate`.
  Jetzt geht `pattern` ans Frontend, und `Validate` verlangt einen Match des ganzen Werts. Das gilt
  für `BindAndValidate`, `BindReload` und Filter; der Fehler lautet `text field <id> has invalid
  format` und steht unter `fields.<id>`. Verankert wird wie in Angulars `Validators.pattern`
  (`a|b` → `^a|b$`). Leere Werte werden nicht geprüft. Neuer Setter `SetPattern(string)`: er paniert
  bei ungültigem Pattern und bei Syntax, die nur Go versteht (`(?i)`, `\A`, `\p{…}`, `[[:alpha:]]` …).
  Ein direkt gesetztes solches `Pattern` wird nicht exportiert und lässt `Validate` scheitern.
  **Verhaltensänderung:** Apps, die `Pattern` schon setzen, bekommen es jetzt im Browser und auf dem
  Server durchgesetzt. Auch Defaults werden geprüft: Ein Altwert, der nicht passt, blockiert das
  Speichern, selbst an einem per showWhen versteckten Feld. In `BindReload` bleibt `Value` dann `nil`.

- **`IntField` mit `Subtype "pint"` lehnt negative Werte serverseitig ab.** Bisher ging nur `min=0`
  ans Frontend; wer am Frontend vorbei postet (MCP `act`, curl), konnte negative Werte speichern.
  Jetzt meldet `Validate` `int field <id> must be >= 0` (`BindAndValidate` unter `fields.<id>`,
  Filter); `BindReload` verwirft den Wert und behält den Default. Ein negatives
  `Min` wird bei `pint` auf 0 angehoben, im Export wie in der Prüfung. **Verhaltensänderung:** Ein
  negativer Default an einem `pint`-Feld blockiert jetzt das Speichern, auch wenn das Feld disabled ist.

### Removed

- **`IntField.Pattern`.** Das Feld wurde nie gelesen, weder exportiert noch geprüft; eine Zuweisung
  tat still nichts und ist jetzt ein Compile-Fehler. Bereiche über `Min`/`Max`, formatierte
  Kennungen (feste Stellenzahl, führende Nullen) über `TextField` mit `Pattern`, sonstige
  Zahlenregeln in der App nach `BindAndValidate`.

## [0.5.0]
### Changed

- **`TextField` trimmt Werte standardmäßig.** `Trim` stand seit jeher im Struct, wurde aber nie
  ausgewertet. Jetzt entfernt `Parse` führenden und nachgestellten Whitespace (`strings.TrimSpace`).
  Das wirkt in `BindAndValidate`, `BindReload`, für die Kontextfelder von `BindSuggest` (der
  zurückgegebene Suchtext bleibt roh) und für gesendete Werte in `FormGroup.ParseValues`/
  `ParseAndValidate`; `Validate` (Min/Max/Required) prüft dort den getrimmten Wert. Auch Defaults
  werden beim Binden getrimmt (disabled/Form=false-Felder, fehlender Wert). Roh bleiben der
  Export ans Frontend und Defaults, die `FormGroup.ParseValues` bei fehlendem Key oder
  Form=false direkt übernimmt. `NewTextField` und `NewTextFieldWithLength` setzen `Trim: true`,
  neuer Setter `SetTrim(bool)`. Subtype `password` wird nie getrimmt.
  **Verhaltensänderung:** Apps bekommen Werte ab jetzt getrimmt; wer Whitespace braucht, setzt
  `SetTrim(false)`. Per Struct-Literal gebaute Felder bleiben ungetrimmt (Zero-Value).

## [0.4.3]
### Fixed

- **Pflicht-`TextField` lehnt leere Werte ab.** `Validate` prüfte `Required` nur auf `nil`; `""` und
  reiner Whitespace gingen durch. Wer am Frontend vorbei postet (MCP `act`, curl), konnte so
  Datensätze ohne Pflichtwert anlegen. Jetzt meldet `BindAndValidate` das Feld wie ein fehlendes
  (`text field <id> is required`, unter `fields.<id>` via `response.NewErrorResponseFromError`).
  Betrifft alle Subtypes (text, textarea, email, …). Nebenwirkung in `BindReload`: ein Pflicht-
  `TextField` mit leerem Default und leerem Request-Wert hat danach `Value == nil` statt `""` —
  Reload-Handler, die `*f.Value` lesen, müssen auf `nil` prüfen.

## [0.4.2]
### Added

- **Paket `mcp`.** `mcp.Handler(e, opts)` liefert einen MCP-Server (Streamable HTTP, offizielles
  Go-SDK) mit zwei generischen Tools: `read_page(route)` gibt das Seiten-JSON zurück,
  `act(url, method, data)` führt ein Formular oder einen Button mit `action: "api"` aus. Aufrufe
  laufen intern über `e.ServeHTTP` durch dasselbe Echo, also durch Routing und Middleware des Hosts;
  `Cookie` und `Authorization` werden weitergereicht (`Options.ForwardHeaders`). Der Agent handelt
  damit unter der weitergereichten Session und erreicht alles unter `/api/` — das Seiten-JSON ist der
  Katalog, keine Schranke. Der Host mountet den Pfad hinter derselben Auth-Middleware wie `/api`.
  Abgelehnt statt zerstört werden Binärantworten (Downloads), nicht-UTF-8-Bodies und Antworten über
  `Options.MaxResponseBytes` (Default 1 MiB); Status ≠ 200 steht als `HTTP <code>` in der ersten
  Zeile, ab 300 ist das Ergebnis `IsError`. Nicht unterstützt: Streaming, Host-basiertes Routing und
  `HTTPSRedirect`-Middleware am selben Echo; Antwort-Header inklusive `Set-Cookie` gehen verloren.
  `url` bzw. `route` werden mit und ohne `/api`-Prefix akzeptiert — Formulare und `api`-Buttons
  exportieren ihn (`xurl.NewUrlPrefix`), `goto` und Breadcrumbs nicht; der Agent reicht beides
  unverändert weiter. Neue Abhängigkeit `github.com/modelcontextprotocol/go-sdk`.

- **`core.ComponentTypes()`.** Liefert die sortierte Liste aller `type`-Werte, die xiri-go im Komponenten-JSON
  ausgibt (als Kopie). Ein Test scannt die Literale unter `component/` dagegen und gleicht, wenn xiri-ng im
  Workspace liegt, mit dessen `COMPONENT_CATALOG` (`goBuilder`) ab.
- **Textfeld-Vorschläge (mat-autocomplete).** `TextField.SetSuggestions(...string)` exportiert
  `list: [{id, name}]` (id == name; ohne Argumente `list: []`, damit ein Reload-Patch Vorschläge
  abräumen kann). `SetSuggestionsURL(u *url.Url, felder...)` exportiert `url` und `searchWith`; das
  Frontend fragt beim Tippen `POST url {search, <felder>}` ab (aktuelle Werte der genannten, enabled
  Formularfelder) und erwartet `[{id, name}]`. Neuer Handler-Helfer `builder.BindSuggest(c, kontextfelder...)`
  liefert den Suchtext und bindet genau diese Felder lenient (Allowlist, JSON-Body). Freie Eingabe
  bleibt gültig. Braucht xiri-ng ≥ 0.4.15.
- **Feldgenaue Validierungsfehler.** `BindAndValidate`, `BindFromMap`, `ParseValues`, `ValidateValues`
  und `ParseAndValidate[Sparse]` liefern `group.FieldErrors` (`map[string]string`, implementiert `error`)
  mit allen fehlgeschlagenen Feldern statt nur dem ersten. `response.NewErrorResponseFromError(err)`
  gibt sie als `fields` in der 400-Antwort aus; xiri-ng zeigt sie ab dem gleichzeitig veröffentlichten
  Release am Feld. `err.Error()` bleibt ein Text (`id: msg; id2: msg2`), bestehende Aufrufer laufen
  unverändert.

## [0.4.1]
### Fixed

- **`LoadFilterData` liefert den Default von `Form=false`-Feldern wieder mit.** Der Sparse-Pfad aus
  v0.4.0 hat ihn mitgestrichen — ein Feld, das nicht im Formular steht, sendet der Client aber nie,
  sein Default ist also die einzige Quelle. Damit verlor die Einzelobjekt-Ansicht (`SetForm(false)`
  plus `Default = <objectID>`, das Muster hinter `GetFiltersForSingleObject`) ihren Filterwert und
  der Report brach mit „filter 'x' not found" ab. Für Formularfelder bleibt es bei v0.4.0:
  ein nicht gesendeter Key bekommt keinen Default.

## [0.4.0]
**Nächstes Release: v0.4.0** — Wire-Format-Änderung (Zellobjekte), nicht als Patch-Bump veröffentlichen.

### Changed

- **Datumsformate folgen jetzt der Locale.** Deutsch (und DeAT, DeCH, Nb, Da, Fi) rendert `24.02.2024`
  statt ISO; Hr, Pl, Cs, Ro, Tr, Bg, Sl, Sk, Sr, Ru, Uk ebenfalls mit Punkt statt Slash; Nl `24-02-2024`;
  Hu `2024.02.24`; EnGB `FormatTime` 24 h statt 12 h. Unverändert: Sv (ISO), EnUS, Ja/ZhCN und die
  Slash-DMY-Gruppe (EnGB — nur das Datum, die Uhrzeit wechselt auf 24 h —, Es, Fr, It, Pt, PtBR, El,
  ArAE). `FormatDateTime` ist jetzt immer
  `FormatDate + " " + FormatTime`. Eine Zeile pro Locale in `formatter/datetime_test.go`. (E1 aus
  `todo/10-skill-audit-funde.md`)
- **Tabellenzellen von Datums-, Dauer-, `text2*`- und `*N`-Feldern sind Zellobjekte `{"d", "v"}`.**
  `d` ist die bisherige Anzeige, `v` der Rohwert (ISO-Datum, lokale ISO-Zeit `2006-01-02T15:04:05`,
  Sekunden, Zahl; `null` = leer); Feld-JSON bekommt `"cellObject": "string" | "number"`. xiri-ng sortiert nach `v`,
  zeigt `d` und editiert `v` — der Server bekommt beim Inline-Edit `"2024-02-25"` statt `"25.02.2024"`.
  **Braucht xiri-ng ≥ 0.4.14** (ältere Clients zeigen `[object Object]`). Weitere Keys im Objekt sind
  für spätere Erweiterungen reserviert. Integer-`v` > 2^53 ziehen im Browser gleich (Anzeige bleibt exakt).
  Apps, die Rows von Hand bauen (`NewTableDataResponse`) und Feld-Metadaten dieser Typen mitschicken,
  müssen `{d, v}` liefern. Antwortet der Server für die editierte Zelle mit einem Zellobjekt, übernimmt der
  Client es; mit einem nackten Wert bleibt dieser als Anzeige `d`, `v` wird der eingegebene Wert, kein Reload;
  ohne Antwort für die Zelle zeigt der Client `v` als Text und lädt URL-Tabellen neu (statische Daten behalten
  den Text). `Updates` plus `Refresh` ist weiterhin erlaubt (erst Patch, dann Reload); nicht unterstützt
  sind nur widersprüchliche Antworten, die dieselbe Zelle doppelt beschreiben oder ein Einzel-Zellupdate
  (`table: "update"`) mit einem Refresh kombinieren — dort gewinnt der Refresh. Nackte Werte in anderen Zellen werden
  zu `{d: value, v: null}` normalisiert (Konsolenwarnung) und sortieren wie leer.
  `dateTime`-`v` ist lokale Zeit ohne Offset: in der doppelten Stunde der DST-Rückstellung ist die
  Reihenfolge undefiniert (bewusst akzeptiert). Tabellen mit `SetSaveInputUrl`, die Datums-/Dauer-/
  `text2*`-/`*N`-Spalten enthalten, posten für diese Spalten jetzt `{d, v}` statt des Anzeigestrings
  (der Client sendet die ganzen Rows).
- **PDF-Ausgabe** von Datumsfeldern folgt denselben Locale-Formaten (kein Zellobjekt, nur das Format).
- **Inline-Edit für `date`, `dateTime`, `timeLength`** sendet jetzt `v` (`"2024-02-25"`,
  `"2024-02-25T15:05:00"`, Sekunden) statt des Anzeigestrings; `nil` heißt geleert. `text2`/`textn`
  bleiben wie bisher nicht inline-editierbar.

### Added

- **`Table.Cell(ctx, fieldID, row)`** formatiert eine Zelle wie `GetData` — für `ReturnInlineEdit.Updates`
  nach einem Inline-Save. Nicht für Link- und Buttons-Felder (`nil`; `GetData` ergänzt dort Link-Split
  bzw. Menüdaten), die per Refresh aktualisiert werden. Mit Zellobjekt wird es übernommen; mit nacktem Wert
  bleibt dieser als Anzeige, kein Reload; ohne Antwort zeigt der Client den eingegebenen Wert als Text
  (URL-Tabellen laden neu, sofern die Antwort nicht selbst refresht/navigiert; statische Daten behalten den Text).
- **`formatter.ParseLocalDateTime(v, ctx)`**, `CellDateLayout`, `CellDateTimeLayout`: parsen das `v`
  eines Datums-/Zeit-Inline-Edits in der Zeitzone des Users; eine bei der DST-Vorstellung nicht
  existierende Uhrzeit ist ein Fehler, keine stille Verschiebung.
- `DateField`/`DateTimeField`/`TimeLengthField` setzen `inputType` `date`/`datetime-local`/`number`
  als Default (per `WithInputType` überschreibbar).
- **`FormGroup.ParseValuesSparse` / `ParseAndValidateSparse`**: parsen ohne Field-Defaults, validieren nur
  vorhandene Keys.

### Fixed

- **`SetDisabled(true)` erreicht jetzt das Frontend.** `GetBaseExport` schreibt `disabled` ins Feld-JSON (auch im
  `ExportPatch`). Bisher wirkte das Flag nur serverseitig — das Binding verwarf den Wert, das Feld war im UI aber
  bedienbar. xiri-ng sperrt das Control ab 0.4.14 beim Aufbau. Ältere Clients (≤ 0.4.13) werten den Key bereits
  in `reloadOn`-Patches und beim Wiederaktivieren nach globalem Disable aus und sperren zusammengesetzte Felder
  visuell — das Control bleibt dort aber beim Aufbau enabled.
  (`todo/12-disabled-feld-export.md`)
- **`LoadFilterData` setzt keine Field-Defaults mehr** für fehlende Filter-Keys. Ein `NewSelectField`-Filter
  ohne gesendeten Wert lieferte bisher die erste Option und filterte damit ungewollt. Fehlende Keys fehlen
  jetzt in der Map (`if v, ok := filters["status"]; ok`). Formulare (`BindAndValidate`) bekommen weiterhin
  Defaults. (E4 aus `todo/10-skill-audit-funde.md`)
- **`FormatTimeLengthH`** nutzt das Dezimaltrennzeichen der Locale (`1,5 h` für De, `1.5 h` für EnUS).
- **`TimeField.MinDate`/`MaxDate`** werden jetzt auch als `min`/`max` ans Frontend exportiert, sodass
  eine absolute Grenze Picker und Server-Validierung zugleich begrenzt. `Min`/`Max` haben beim Export
  weiterhin Vorrang.

### Deprecated

- `ModelField.Filter` (wirkungslos, `Params` verwenden), `TableBuilder.SetQuery` (xiri-ng liest
  `options.query` nicht), Parameter `blocked` von `NewDialogWaitingDone` (von xiri-ng ignoriert),
  `formatter.FormatTimestampFullDate` (identisch mit `FormatTimestampDateTime`).

## [0.3.11]
### Changed

- **Doku zu `NewReturnRefreshPanel()`:** Fallback-Kette präzisiert. Ohne umschließende Card lädt das Frontend ab
  `xiri-ng >= 0.4.11` die Seite neu (0.4.10: nur Konsolenwarnung). Kein Code geändert.

### Added

- **`BaseField.SetAddURL(u)` zeigt neben dem Feld einen „+“-Button, der eine neue Option per Dialog anlegt.**
  Für `SelectField`, `ModelListField`, `ModelField` und `ChipsField`; exportiert `addUrl`. GET auf die URL
  liefert einen `dialog.NewDialogForm`, der POST antwortet mit `response.NewReturnDone().WithCreated(id, name)`
  — das Frontend hängt `{id, name}` an die Optionsliste und selektiert die Option (bei Mehrfachwerten
  zusätzlich zu den bestehenden). `id` muss den JSON-Typ der vorhandenen Options-IDs haben.
  Wirkung erst mit `@xiriframework/xiri-ng >= 0.4.11`; ältere Frontends ignorieren `addUrl`.

## [0.3.10]
### Added

- **`SelectField.SetSelectAll(bool)` blendet im Multi-Select einen „Alle / Keine“-Toggle ein.** Exportiert
  `selectAll: true`, aber nur zusammen mit `SetMultiple(true)`. Das Frontend zeigt dann über der Optionsliste
  eine Checkbox, die alle aktuell sichtbaren — also bei aktiver Suche nur die gefilterten — Optionen auswählt
  bzw. abwählt; deaktivierte Optionen bleiben unangetastet.

  Wirkung erst mit `@xiriframework/xiri-ng >= 0.4.10`; ältere Frontends ignorieren das Feld stillschweigend.

### Added

- **`response.NewReturnRefreshPanel()` lädt genau eine Card neu.** Liefert `{"done": true, "refresh": "panel"}`
  (mit `WithMessage` wie die anderen Return-Typen). Das Frontend lädt die URL der nächstgelegenen Card
  (`Card.SetURL`) erneut und übernimmt Titel, Buttons und Inhalt aus `card.DataResponse(ctx)` — die
  restliche Seite bleibt stehen. Gedacht für Panels auf Detailseiten (Versicherung, Leasing, Preise …),
  deren Aktionen bisher `NewReturnRefreshPage()` zurückgeben mussten. Frontend: `xiri-ng >= 0.4.10`.

- **`expansion.Panel.SetURL(u)`, `PrintData(ctx)`, `DataResponse(ctx)` — nachladbare Expansion-Panels.** Mit
  `SetURL` druckt `Print` nur die Shell (Header-Felder, `url`, leeres `data`); der Endpoint liefert
  `panel.DataResponse(ctx)` als `{"panel": {…}}` mit Titel, Beschreibung, Icon, Buttons und Inhalt. Ein
  `NewReturnRefreshPanel()` aus einem Header-Button des Panels, aus dem Inhalt oder einer Tabellenaktion lädt genau
  dieses Panel neu. Frontend: `xiri-ng >= 0.4.10`.

### Changed

- **`Card.DataResponse(ctx)` antwortet mit `{"card": {…}}` statt `{"data": {…}}`.** Das Frontend konnte
  die bisherige Form nie sinnvoll darstellen (die Header-Felder landeten als Key/Value-Zeilen im Inhalt);
  das eigene Envelope macht eine komplette Card eindeutig von Zeilen-Antworten (`response.NewDataResponse(rows)`)
  unterscheidbar. Endpoints, die Zeilen liefern, sind nicht betroffen.

## [0.3.9]
### Added

- **`TableBuilder.SetFlat(bool)` rendert eine Tabelle rahmenlos.** Setzt `flat` in den Table-Options.
  Das Frontend lässt Elevation, Hintergrund, Radius und das untere Außen-Margin weg. Gedacht für
  Tabellen, die als Inhalt in einem Expansion-Panel oder in einer Card liegen — bisher stand dort
  ein Rahmen im Rahmen. Pendant zu `Card.WithFlat(bool)`.

  Wirkung erst mit `@xiriframework/xiri-ng >= 0.4.9`; ältere Frontends ignorieren das Feld stillschweigend.


## [0.3.8]
### Added

- **`Panel.Buttons(*button.ButtonLine)` setzt Aktions-Buttons in den Header eines Expansion-Panels.**
  Gleiches Modell wie `Section.Buttons` und `PageHeader.Buttons`; das Feld `buttons` im Panel-JSON
  enthält `{class, buttons}`. Das Frontend rendert sie rechtsbündig im Panel-Header, Klick und Tastatur
  lösen nur die Button-Aktion aus und klappen das Panel nicht um. Bisher brauchte man dafür eine
  eigene Card mit `ButtonTop` im Panel, mit doppeltem Titel und Card-Schatten.

  Wirkung erst mit `@xiriframework/xiri-ng >= 0.4.8`; ältere Frontends ignorieren das Feld stillschweigend.

- **`Card.WithFlat(bool)` rendert eine Card rahmenlos.** Setzt das Feld `flat` im Card-JSON (auch im
  AJAX-Pfad mit `SetURL`). Das Frontend lässt Schatten, Hintergrund und Radius weg und rendert den Header
  nur, wenn er Inhalt hat. Gedacht für Cards, die als Inhalt in einem Expansion-Panel liegen; wer dort
  keinen Doppeltitel will, setzt einfach keinen Header.

  Wirkung erst mit `@xiriframework/xiri-ng >= 0.4.8`.


## [0.3.7]
### Added

- **`Tab.WithNoPadding(bool)` rendert einen Tab ohne Innenabstand.**
  Das Frontend gibt jedem Tab-Body 16px Padding; für randlose Inhalte wie Tabellen ließ sich das aus
  Go bisher nicht abschalten. `WithNoPadding(true)` setzt das Feld `noPadding` im Tab-JSON; nur das
  Padding des eigenen Tab-Bodys entfällt, umgebende Cards und verschachtelte Tabs bleiben unverändert.
  Gedacht für bündige Inhalte wie Tabellen; Cards mit Elevation brauchen das Padding, weil der
  Tab-Body ihre Schatten sonst abschneidet.

  Wirkung erst mit `@xiriframework/xiri-ng >= 0.4.7`; ältere Frontends ignorieren das Feld stillschweigend.


## [0.3.6]
### Added

- **`FieldMeta` liefert jetzt `Header` und `HeaderSpan`.**
  `GetFieldMetas()` ist die einzige Sicht, die externe Renderer (PDF, Excel, eigene Exporte) auf die
  Felder haben — `WithHeader(...)` / `WithHeaderSpan(...)` landeten bisher nur im JSON-Export. Damit
  ließen sich gruppierte Spaltenköpfe außerhalb des Frontends nicht nachbauen.

  Beide Werte sind `nil`, wenn am Field nichts gesetzt wurde. Rein additiv — bestehende Consumer
  bleiben unverändert.

### Security

- **Transitive Abhängigkeiten angehoben:** `golang.org/x/crypto`, `golang.org/x/net`,
  `golang.org/x/sys`, `golang.org/x/text` und `go-isatty`.

## [0.3.5]
### Added

- **Filter einklappen auch bei automatisch gewrappten Tabellen (`SetFilterCollapsed`).**
  `Query.Collapsed(bool)` gab es schon, erreichbar war es aber nur, wenn man die Query von Hand
  mit `query.NewQueryWithFormGroup(...)` gebaut hat. Wer die Tabelle über `SetFilter` ihre Query
  selbst erzeugen ließ, kam an das Expansion-Panel nicht heran — `saveStateId`, `Display` und
  `extraData` wurden durchgereicht, `collapsed` nicht.

  `TableBuilder.SetFilterCollapsed(bool)` schließt die Lücke und behält die Tri-State-Semantik:
  nicht gesetzt = kein Panel (Filter immer offen, unverändertes JSON), `false` = Panel aufgeklappt,
  `true` = Panel eingeklappt.

  ```go
  builder.SetFilter(fg).SetFilterCollapsed(true)
  ```

- **Abhängige Felder: Optionen vom Server nachladen (`SetReloadOn`).** Bisher konnte ein Feld per
  `SetShowWhen` nur abhängig von einem anderen Wert ein- und ausgeblendet werden; sein **Inhalt**
  war statisch, sobald das Formular gerendert war. `BaseField.SetReloadOn(reloadURL, fields...)`
  markiert ein Feld jetzt als inhaltlich abhängig: ändert sich einer der genannten Feldwerte,
  postet das Frontend die Trigger-Werte an die URL und merged den zurückgelieferten Feld-Patch.
  Der klassische Fall ist ein Select `status` auf „aktiv" und ein Multiselect, das danach nur noch
  die für „aktiv" gültigen Einträge anbieten darf — eine Liste, die nur der Server kennt.

  Neu dazu: `FormGroup.ExportPatch()` exportiert genau die Felder mit `ReloadOn` (gekeyed nach
  Feld-ID, `Form=false` übersprungen), `builder.BindReload()` bindet den Reload-Request nachsichtig
  — ein Reload passiert mitten im Ausfüllen, ein leeres Pflichtfeld ist dort normal und kein Fehler
  — und `response.NewReturnFields()` liefert die Antwort als `{"fields": {...}}`. `BindReload`
  bindet jedes Feld zuerst auf seinen Default, damit ein unbrauchbarer Request-Wert nicht einen
  nil-Wert hinterlässt, wo die Business-Logik den Default erwartet; der Overposting-Schutz von
  `BindAndValidate` gilt unverändert, die Extraktion teilen sich beide.

  Beide Richtungen bleiben abwärtskompatibel: ein älteres Frontend ignoriert die unbekannten Keys
  `reloadOn`/`reloadUrl`, und ein Formular ohne `SetReloadOn` verhält sich exakt wie bisher. Das
  Nachladen selbst braucht `@xiriframework/xiri-ng` in einer Version mit `reloadOn`-Unterstützung.
  Filter erben das Verhalten, weil sie dieselben Fields rendern.

  Dokumentiert in `skills/xiri-go-expert/references/form-fields.md` (Abschnitt „Abhängige Felder"),
  inklusive der bewusst gezogenen Grenzen: es gehen nur die Trigger-Werte an den Server, abhängige
  Treeselects dürfen kein eigenes `URL` setzen, und Step-übergreifende Abhängigkeiten in
  Multi-Step-Forms werden nicht unterstützt.

## [0.3.4]
### Documentation

- **Falsche Konstruktor-Signaturen in der Skill-Doku korrigiert.** `NewTextField`, `NewIntField`,
  `NewBoolField` und `NewTimeField` nehmen ihren Default als **Wert** (`string`, `int32`, `bool`,
  `int64`) — die Doku zeigte an 17 Stellen `nil` bzw. `&entity.Feld`, was nie kompilierte.
  Besonders irreführend bei `NewTimeField`: das dokumentierte `defaultValue (*int64)` legte ein
  „kein Default = nil" nahe, das die Library so nicht anbietet — real ist `0` ein echter Timestamp
  (1970-01-01) und `Parse(nil)` liefert `0`, nicht `nil`. Betrifft alle Versionen bis `v0.3.3`.

- **`NewDeviceListField` aus der Doku entfernt** — dieser Konstruktor existiert nicht. Korrekt ist
  `NewModelListField(id, name, required, "device", ids)`.

- **TimeField-Subtype-Default korrigiert.** Ein leerer `Subtype` exportiert `type: "datetime"`,
  nicht `"date"`; `"yearmonth"` fehlte in der Liste der gültigen Subtypes.

- **Neuer Guard-Test `form/field/skilldoc_test.go`.** Prüft die ausgelieferte Skill-Doku künftig
  automatisch gegen die echten Signaturen dieses Packages: jeder dokumentierte `field.New…` muss
  existieren, und `nil`/`&x` darf nicht an einen Wert-Parameter übergeben werden. Die Regel wird
  per `go/parser` aus den tatsächlichen Signaturen abgeleitet, nicht aus einer gepflegten Liste —
  `nil` bleibt daher bei Slice/Map-Defaults (`NewModelListField`, `NewArrayField`, `NewJsonField`)
  korrekt zulässig. Läuft in `go test ./...` und damit in `./release.sh` mit.

## [0.3.3]
### Added

- **`TableBuilder.SetDensity()` — die vollständige Zeilenhöhen-API.** Bisher gab es nur
  `SetDense(bool)`, das im Frontend als Alias für `compact` gilt — `relaxed` war von Go aus gar
  nicht erreichbar. Neu ist der Typ `Density` mit `DensityCompact`, `DensityRegular` und
  `DensityRelaxed`; gesetzt landet der Wert als `options["density"]` im JSON. `SetDense` bleibt als
  Legacy-Setter unverändert funktionsfähig und emittiert weiter `options["dense"]`; sind beide
  gesetzt, gewinnt im Frontend `density` (der Alias greift nur, wenn keine explizite Density
  ankommt). Braucht ein Frontend, das `density` versteht — das ist seit `xiri-ng` v0.2.49 der Fall.

- **`Button.WithHide()` / `TableButton.WithHide()`.** Das Frontend wertet `XiriButton.hide` seit
  der zugehörigen `xiri-ng`-Version in allen Renderpfaden aus — von Go aus war das Feld bisher nur
  über den deprecateten `WithOption("hide", …)`-Umweg erreichbar. Ein versteckter Button landet
  nicht im DOM und führt seine Aktion auch nicht aus (auch nicht per `WithAutoLoad`). Kein
  Berechtigungs-Contract: der Endpoint hinter dem Button muss ohnehin abgesichert sein.

- **Warnung bei Icon-Buttons ohne `hint`.** `Print()` emittiert für `ButtonTypeIcon`, `Fab` und
  `MiniFab` **kein** `text` — bei leerem Icon wandert `text` sogar in das `icon`-Feld. Für diese
  Typen ist `hint` damit die einzige Quelle, aus der das Frontend einen Accessible Name bauen kann;
  ohne `hint` melden Screenreader einen Button ohne Namen. Gemeldet wird das per `slog.Warn` in
  `Print()` — nicht im Konstruktor, weil der Hint auch später über `WithHint()` kommen darf und
  eine Warnung dort korrekte Fluent-Nutzung anmeckern würde. Pro Button wird höchstens einmal
  gewarnt, damit wiederholtes `Print()` das Log nicht flutet.

### Documentation

- **`xiri-go-expert` skill**: `SetDensity` in der Options-Liste (`tables.md`), Hinweis dass
  `SetDense` legacy ist, und ein neuer Abschnitt zu `hide` in `XiriNavigationField`
  (`url-routing.md`) — inklusive der ausdrücklichen Klarstellung, dass das **kein**
  Berechtigungs-Contract ist und der Server die Routes trotzdem absichern muss. Dazu in
  `components.md` je ein Abschnitt zu `WithHide` und dazu, dass `hint` bei Icon-Button-Typen
  Pflicht ist, weil `Print()` für sie kein `text` emittiert.

## [0.3.2]
### Added

- **Download-Buttons können die Datei im Tab anzeigen lassen statt sie zu speichern.**
  `WithTarget("_blank")` an einem Download-Button ist nicht mehr wirkungslos: das Frontend öffnet
  die Datei damit in einem neuen Tab — der Fall „generiertes PDF ansehen" statt „PDF in den
  Download-Ordner legen". Voraussetzung ist ein Content-Type, den der Browser rendern kann
  (`application/pdf`); `Content-Disposition` ist dafür irrelevant, weil das Frontend den Blob aus
  dem Response-Body selbst baut und nur noch den Dateinamen aus dem Header liest. Braucht
  `@xiriframework/xiri-ng` mit der zugehörigen Änderung — ältere Frontend-Versionen ignorieren
  `target` bei `download` weiterhin.

  Neu für die Kontexte, die vorher keinen Weg zu `target` hatten:
  `TableButton.WithTarget()` (Table-Top- und Bulk-Buttons; bisher nur über
  `GetButton().WithTarget()` erreichbar) und `FieldBuilder.WithButtonTarget(key, target)` für
  Zellen-Buttons — letzteres schreibt in die schon vorhandenen Button-Options, die als
  Top-Level-Keys im Button-JSON landen, ein Serializer-Change war nicht nötig. Unbekannte Keys
  ignoriert der Setter, damit er nach einem von `AddButton` verworfenen Out-of-Range-Key nicht
  ins Leere schreibt.

  Ohne Benutzer-Interaktion (`WithAutoLoad`) blockt der Browser das Tab — die Datei wird dann
  heruntergeladen. Das ist Absicht, nicht abgefangen.

### Documentation

- **`xiri-go-expert` skill**: neuer Abschnitt „Datei anzeigen statt herunterladen" in
  `components.md` (alle drei Button-Varianten) und in `tables.md` (Zellen-Buttons);
  `WithTarget` in der Chain-Methoden-Liste ergänzt, samt Hinweis welche Methoden `*TableButton`
  durchreicht.

## [0.3.1]
### Security

- **Dependencies aktualisiert, 15 Dependabot-Alerts geschlossen.** Beide direkten Dependencies
  angehoben: `echo/v4` v4.15.1 → v4.15.4 und `excelize/v2` v2.10.1 → v2.11.0 (letzteres schließt
  CVE-2026-54063, High). Damit ziehen die transitiven Module automatisch über die betroffenen
  Schwellen: `golang.org/x/crypto` v0.48.0 → v0.53.0 (13 Alerts, davon 7 kritisch),
  `golang.org/x/net` v0.51.0 → v0.56.0. Zusätzlich `golang.org/x/text` → v0.39.0 (GO-2026-5970).
  `govulncheck` meldet vorher wie nachher **0 aufgerufene** Schwachstellen — betroffen war also nur
  mitkompilierter, von dieser Library nicht erreichter Code; für Consumer, die dieselben Module
  selbst nutzen, war die Exposition dennoch real.

## [0.3.0]
Aufarbeitung eines Sicherheits- und Korrektheits-Audits: 13 bestätigte Findings behoben.
Enthält **vier Breaking Changes** — alle sind Verhaltensänderungen an Stellen, die vorher still
falsche Ergebnisse geliefert haben. Migration jeweils unter dem Eintrag.

### Added

- **`component/core`**: `UiContext.SafeDistance()` und `UiContext.SafePressure()` — nil-sichere
  Accessor-Methoden mit Defaults (Kilometer bzw. Bar), analog zu `SafeLocale`/`SafeTimezone`.
- **`types/*`**: `All()` in `timezone`, `locale`, `language`, `distance` und `pressure` — liefert
  alle gültigen Enum-Werte, nach numerischem Wert sortiert. Ersetzt das Iterieren über die
  bisherigen öffentlichen Maps; die zurückgegebene Slice ist pro Aufruf frisch alloziert.

### Changed

- ⚠️ **BREAKING — `types/*`: Die Enum-Lookup-Maps sind nicht mehr öffentlich.** `Names`, `Symbols`,
  `LocaleStrings`, `LanguageCodes` und `TimezoneStrings` waren schreibbare Package-Level-Maps —
  jeder Consumer konnte sie global überschreiben, mit latentem Data Race bei gleichzeitigem Lesen.
  Migration: für einzelne Werte `GetName()`, `GetSymbol()`, `GetIANA()`, `GetLocaleString()` bzw.
  `GetCode()` verwenden, zum Aufzählen das neue `All()`.
- ⚠️ **BREAKING — `component/table`: `LoadFilterData` gibt Bind-Fehler zurück.** Ein fehlerhafter
  Request-Body wurde bisher geloggt und als leere Filter-Map behandelt — ein ungültiger Body konnte
  damit einen ungefilterten Full-Table-Export auslösen (Kosten- und Datenrisiko). Leere Bodies sind
  unverändert erlaubt (echos Binder liefert dafür `nil`). Aufrufer mit `filters, _ := …` sehen den
  Fehler weiterhin nicht und sollten angepasst werden.
- ⚠️ **BREAKING — `form/field`: Ganzzahl-/ID-Konvertierungen sind verlustfrei.** Bruchzahlen,
  NaN/Inf und Werte außerhalb des `int32`-Bereichs werden abgelehnt statt still trunkiert oder
  gewrappt. Betrifft `IntField`, `ModelField`, `ModelListField` und `SelectField`. Bisher wurde
  `1.9` zu ID `1` und `"3000000000"` zu `-1294967296` — beides wählte still den falschen
  Datensatz. Requests mit solchen Werten liefern jetzt einen Fehler.
- ⚠️ **BREAKING — `form/field`: `NewNumberField` gibt `(*IntField, error)` zurück.** Der
  `float64`-Default wird nicht mehr nach `int32` trunkiert, sondern als Fehler gemeldet.
- **`form/field`: `SelectField`** matcht Optionen nur noch bei exaktem Wert — `2.9` trifft nicht
  mehr Option `2`. Nebeneffekt: numerische Optionen akzeptieren jetzt einheitlich `int`, `int32`,
  `int64` und `float64` als Eingabetyp (vorher je Optionstyp unterschiedlich).
- **`component/table`: Button-Keys werden validiert.** `AddButton`/`AddMenu` akzeptieren nur Keys
  von `0` bis `1000`; der Key wird bei der Serialisierung als Slice-Index benutzt, ein negativer
  Key führte zum Panic, ein sehr großer zu einer Riesenallokation. Abgelehnte Keys werden per
  `slog.Warn` gemeldet und ignoriert; `AddMenu` trägt sie auch nicht mehr in die parallele
  Menü-Zustandsverwaltung ein.

### Fixed

- **`component/table`: nil-Context-Panics in Formattern behoben.** `core.Component.Print` erlaubt
  `ctx == nil`, die Distance-/Speed-/Pressure-/Text2-/N-Formatter dereferenzierten aber
  `ctx.Distance`/`ctx.Pressure` direkt. Nutzen jetzt `SafeDistance()`/`SafePressure()`.
- **`component/table`: CSV-/Excel-Export mutiert die Eingabedaten nicht mehr.**
  `expandNFieldColumns` ist eine reine Funktion und baut neue Slices/Row-Maps, statt `td.data` und
  die Felddefinitionen in-place zu überschreiben. Ein späteres `Print` liefert damit dieselben
  Daten, und parallele Exports auf derselben `TableDataResponse` sind race-frei.
- **`component/table`: CSV-/Excel-Header werden gegen Spreadsheet-Formeln geschützt.**
  `sanitizeExportValue` lief nur über Datenzellen; ein `=HYPERLINK(...)` im übersetzten Feldnamen
  blieb in Excel ausführbar.
- **`component/table`: Nullzeiten in typed Tables werden leer dargestellt.** `DateField`/
  `DateTimeField` riefen `.Unix()` auch auf `time.Time{}` und lieferten `-62135596800` (Jahr 0001);
  jetzt `IsZero()`-Prüfung mit Timestamp `0`, wie bei den N-Varianten.
- **`component/table`: Pressure-Felder unterstützen kPa.** Enum und `FormatPressureLocale` kannten
  kPa längst, der Tabellenformatter behandelte nur PSI und fiel bei kPa auf den unveränderten
  Bar-Wert mit Einheit `" bar"` zurück.
- **`formatter`: `FormatInteger` verliert oberhalb von 2⁵³ keine Präzision mehr.** Der `int64` wurde
  vor dem Formatieren nach `float64` gecastet. Betraf auch die Tabellen-Integer-Formatter
  (`createIntegerFormatter`, `createText2IntFormatter`, `createIntegerNFormatter`).
- **`form/group`: `FormGroup.FormatNumber` bei nil Context.** Gab die Formatvorlage `"%.2f"` statt
  des formatierten Werts zurück.
- **`form/field`: `TimeRangeField` berechnet relative Min/Max-Tagesgrenzen lokal und DST-sicher.**
  Statt `time.Now() + n*86400` wird jetzt — wie bei `TimeField` — die lokale Mitternacht in der
  Zeitzone des Nutzers als Anker verwendet und mit `AddDate` gerechnet. Vorher hing die Grenze an
  der aktuellen Uhrzeit statt am Tagesbeginn und lag über einem DST-Sprung eine Stunde falsch.
  Beide Grenzen nutzen dasselbe `now` und können nicht mehr über Mitternacht auseinanderfallen.
- **`form/field`: `TimeRangeField.ExportForFrontend` berücksichtigt den Field-Default.** Ohne
  gebundenen Wert wurde der Default ignoriert und beide Enden auf „jetzt" gesetzt; Reihenfolge ist
  jetzt Wert → Default → jetzt.
- **`component/descriptionlist` / `component/timeline`: `Add()` gibt keinen veralteten Pointer
  mehr zurück.** Die Items lagen als `[]Item` im Slice, `Add` gab `&items[len-1]` zurück — nach
  einer `append`-Reallokation zeigte dieser Pointer auf den alten Speicher. „Erst alle `Add`, dann
  konfigurieren" verlor damit Änderungen. Jetzt `[]*Item`.
- **Doku**: `UiContext.SafeTimezone` dokumentierte UTC als Default, liefert aber `Europe/Vienna`
  (konsistent mit `SafeLocale` → `locale.De`); veralteter `uicontext/`-Verweis in `README.md`
  korrigiert — `UiContext` liegt in `component/core/context.go`.

## [0.2.31]
### Added

- **`component/progress`**: `Progress` — einzelne determinate Fortschrittsanzeige („current of total"), inkl. `Indeterminate()`-Modus. Für Share-of-Sum weiterhin `MultiProgress`.
- **`component/bulletchart`**: Chart-Builder als kompakte Gauge-Alternative (`value` / `target` / `max` / `label`).
- **`component/stat`**: `Stat.Reference(text)` — muted Benchmark-/Anker-Zeile neben dem Wert (z. B. „Gate ≥ 1,1"), macht die Zahl auf einen Blick einordbar.
- **`component/multistat`**: `MultiStat` — mehrere Kennzahlen in einer KPI-Karte, je mit eigener Farbe/Icon/Trend, unter gemeinsamem Header. Item-Typ ist `*stat.Stat`. Inkl. AJAX-Nachladen via `SetURL`/`WithReload` (Card-Muster). Items standardmäßig horizontal; `VerticalItems()` stapelt sie.
- **`component/stat`**: `Stat.Link(u)` — macht den Wert zu einem SPA-Navigations-Link (mit Query-Parametern); getrennt von `SetURL` (AJAX-Datenquelle). Wirkt u. a. pro Zahl in `multistat`.
- **`form/field`**: `radio`-Feldtyp — Single-Select über `SelectField` mit `type=radio`, für kleine Optionsmengen.

[Unreleased]: https://github.com/xiriframework/xiri-go/compare/v0.3.6...HEAD
[0.3.6]: https://github.com/xiriframework/xiri-go/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/xiriframework/xiri-go/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/xiriframework/xiri-go/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/xiriframework/xiri-go/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/xiriframework/xiri-go/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/xiriframework/xiri-go/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/xiriframework/xiri-go/compare/v0.2.31...v0.3.0
[0.2.31]: https://github.com/xiriframework/xiri-go/compare/v0.2.30...v0.2.31
