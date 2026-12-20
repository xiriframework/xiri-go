# xiri-go

Go library for type-safe UI components, form builders, and API response types. Generates JSON structures for the [xiri-ng](https://github.com/xiriframework/xiri-ng) Angular frontend.

## Installation

```bash
go get github.com/xiriframework/xiri-go
```

## Overview

xiri-go provides Go types and builders for generating JSON that drives the xiri-ng Angular UI library. Every UI component implements the `Component` interface:

```go
type Component interface {
    Print(ctx *core.UiContext) map[string]any
}
```

`*core.UiContext` carries per-request locale, timezone and an optional `Translate` function; it is nil-safe (pass `nil` for defaults).

### Packages

- **component/** - UI component builders (table, form, card, dialog, stepper, tabs, etc.)
- **form/** - Form field and group builders with struct binding
- **formatter/** - Number, date, and time formatting utilities
- **response/** - HTTP response helpers for Echo framework
- **types/** - Shared type definitions
- **component/core/** - `UiContext` (request context with locale and timezone), `Component` interface, `TranslateFunc`

## Quick Start

A complete, runnable Echo server that serves a full page (header + data table) as JSON
for the xiri-ng frontend to render. Copy, `go mod tidy`, run, done.

```go
package main

import (
    "net/http"

    "github.com/labstack/echo/v4"
    "github.com/xiriframework/xiri-go/component/core"
    "github.com/xiriframework/xiri-go/component/page"
    "github.com/xiriframework/xiri-go/component/pageheader"
    "github.com/xiriframework/xiri-go/component/table"
)

type Device struct {
    ID   int64
    Name string
}

func main() {
    e := echo.New()
    e.GET("/api/devices", devicesPage)
    e.Logger.Fatal(e.Start(":8080")) // xiri-ng dev server proxies /api here
}

func devicesPage(c echo.Context) error {
    ctx := &core.UiContext{} // per-request locale/timezone/translator; nil-safe defaults

    // Typed table over the Device struct (inline data — no extra endpoint needed).
    b := table.NewBuilder[Device]()
    b.IdField("id", "ID", func(r Device) int64 { return r.ID })
    b.TextField("name", "Name", func(r Device) string { return r.Name }).WithSort(true)
    tbl := b.Build()
    tbl.SetData([]Device{{ID: 1, Name: "Alpha"}, {ID: 2, Name: "Beta"}})

    // Assemble the page and return its JSON.
    p := page.NewPage()
    p.Add(pageheader.New("Devices").Icon("devices", core.ColorPrimary))
    p.Add(tbl)
    return c.JSON(http.StatusOK, p.Print(ctx))
}
```

The matching frontend is a single Angular "DynPage" route that fetches this URL and renders
the JSON via `xiri-dyncomponent` — see the [xiri-ng Quick Start](https://github.com/xiriframework/xiri-ng#quick-start).
For larger apps, give a table its own data endpoint via `tbl.SetURL(...)` and return
`wc.Data(tbl)` / `tbl.DataResponse(ctx)`; details in the bundled skill (below).

## Start a new project (and let Claude help)

The fastest path to a new Xiri app is to install **both** Claude Code skills, then describe
what you want to build:

- **`xiri-go-expert`** — bundled in this repo (see below). Knows every builder, response type,
  filter/pagination pattern, dialog and URL-routing convention.
- **`xiri-ng-expert`** — bundled in [xiri-ng](https://github.com/xiriframework/xiri-ng#claude-code-integration--xiri-ng-expert-skill).
  Knows the Angular side: `provideXiriServices`, `xiri-dyncomponent`, tables, forms, theming.

With both installed, Claude can scaffold the backend handlers **and** the matching Angular
shell from a single prompt — no need to read the full API by hand.

## Requirements

- Go 1.26+
- [Echo v4](https://github.com/labstack/echo) (for HTTP response helpers)

## Stabilität

Ab 1.0 gilt [Semantic Versioning](https://semver.org/lang/de/):

- **Stabil** sind alle exportierten Namen außerhalb von `internal/` und das JSON-Protokoll gemäß `X-Xiri-Protocol`.
- **Patch** behebt nur Fehler. **Minor** fügt nur hinzu; Altes wird höchstens als deprecated markiert.
  **Major** entfernt oder benennt um. In Go heißt das ein neuer Modulpfad (`github.com/xiriframework/xiri-go/v2`).
- Was deprecated ist, bleibt bis zum nächsten Major bestehen. Der `Deprecated:`-Kommentar nennt den Ersatz.

`release.sh` prüft die Go-API mit [`gorelease`](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) gegen den letzten
Tag und bricht ab, wenn die Versionsnummer nicht zur API-Änderung passt. Das JSON-Protokoll prüft es nicht, dafür gibt
es die Golden-Files und die Protokollversion.

## Protokollversion

xiri-go und xiri-ng versionieren unabhängig. Ob sie zusammenpassen, entscheidet die **Protokollversion** des JSON-Formats:
`protocol.Version` in Go, `XIRI_PROTOCOL_VERSION` in xiri-ng. Sie steigt nur bei einem Breaking Change am JSON (Feld
entfernt oder umbenannt, Bedeutung geändert). Neue optionale Felder und neue Komponententypen erhöhen sie nicht.

Optional meldet das Backend seine Version über den Header `X-Xiri-Protocol`; xiri-ng warnt dann im Dev-Modus bei einer
Abweichung (`xiriProtocolInterceptor`):

```go
e.Use(protocol.Middleware())
```

Die Middleware gibt den Header per `Access-Control-Expose-Headers` frei, damit der Browser ihn auch bei einem Backend
auf anderer Origin lesen darf. Wer in Echos CORS-Middleware eigene `ExposeHeaders` setzt, nimmt `protocol.Header` dort
auf; sonst sieht xiri-ng den Header nicht und bleibt still.

| Protokoll | xiri-go | xiri-ng |
|---|---|---|
| 1 | ab dem ersten Release mit Paket `protocol` (nach v0.10.1) | ab dem ersten Release mit `XIRI_PROTOCOL_VERSION` (nach 0.10.8) |

## JSON Schema

`schema/xiri.schema.json` beschreibt das JSON jedes Komponententyps (`{type, data}`), abgeleitet aus den
`<Name>Data`-Structs der Komponentenpakete. `schema.Validate(json)` prüft eine Komponente dagegen. Die Tests prüfen
jede Golden-Datei (`golden/testdata`) gegen das Schema, und xiri-ng erzeugt aus derselben Datei seine Datentypen.

## MCP: die App für Agenten öffnen

Das Paket `mcp` stellt jede Xiri-App als [MCP](https://modelcontextprotocol.io)-Server bereit,
ohne dass Handler oder JSON geändert werden. Ein Agent liest Seiten und führt API-Aktionen aus:

```go
import xirimcp "github.com/xiriframework/xiri-go/mcp"

// Hinter derselben Auth-Middleware wie /api mounten; Cookie und Authorization werden weitergereicht.
e.Any("/mcp", echo.WrapHandler(xirimcp.Handler(e, xirimcp.Options{Name: "devices", Version: "1.0"})))
```

Tools: `read_page(route)` → Seiten-JSON, `act(url, method, data)` → Xiri-Response
(`done`/`goto`/`refresh`/`message`, bei 400 `error` + `fields`). Client-Konfiguration z. B. für
Claude Code: `claude mcp add --transport http devices https://host/mcp`.

**Vollständige Dokumentation: [MCP.md](MCP.md)** — Funktionsweise, `Options`, Agenten-Ablauf,
Sicherheit, Grenzen, Testen, Troubleshooting.

**Umfang:** Aufrufe laufen intern durch dasselbe Echo, der Agent handelt also unter der
weitergereichten Session — und erreicht jeden Endpunkt unter `/api/`, nicht nur die Aktionen der
zuletzt gelesenen Seite. Das entspricht den Rechten des Browsers, solange der Host jeden Endpunkt
anhand dieser Credentials im selben Echo autorisiert; Prüfungen am Reverse-Proxy oder an
Request-Metadaten (Host, TLS, RemoteAddr) greifen hier nicht. Wer weniger freigeben will, mountet
einen Echo mit weniger Routen. Nicht unterstützt: Downloads und andere Binärantworten, Streaming,
Host-basiertes Routing und `HTTPSRedirect`-Middleware am selben Echo; Antwort-Header inklusive
`Set-Cookie` gehen verloren (Details im Doc-Kommentar des Pakets).

## Claude Code Integration — `xiri-go-expert` Skill

Dieses Repo enthält einen bundled [Claude Code](https://claude.com/claude-code) Skill unter `skills/xiri-go-expert/`, der Claude beim Schreiben von xiri-go-Code unterstützt. Der Skill wird **mit jedem Library-Release mit-versioniert**, sodass die Skill-Inhalte (API-Signaturen, Patterns, Konventionen) zum Code deiner Library-Version passen.

### Was der Skill kann

Sobald aktiviert, triggert der Skill automatisch, wenn du Go-Code schreibst oder Fragen stellst zu:

- **Komponenten**: Page-Layout, Tabellen, Dialoge, Formulare, Cards, Stepper, Tabs, Timeline, Chat, Stats, …
- **Tabellen**: Spalten-Typen, Top/Row/Bulk-Buttons, Inline-Edit, Server-Side-Pagination, CSV/Excel-Export
- **Formulare**: 20+ Feldtypen, `SetShowWhen`-Conditional-Visibility, `FormBuilder` für Add/Edit
- **Filter-Parsing**: Single- vs. Multi-Value aus `LoadFilterData`, GORM-Integration
- **Dialoge**: Question, Form, Table, Waiting (inkl. Polling), MassDelete/MassEdit, Delete-Handler (`HandleDelRequest`, `HandleDelRequestWithDialog`)
- **URL-Routing**: `*xurl.Url` mit Prefix-Pattern für Sidebar + API-Endpoints
- **Patterns**: Vollständiges CRUD, Inline-Edit-Flow, Bulk-Actions, Dashboard
- **UiContext, Formatter, Responses, Enums** — alles was die Library exportiert

Der Skill ist modular aufgebaut: **SKILL.md** als schlanke Navigation, plus 16 fokussierte Reference-Dateien, die nur bei Bedarf geladen werden (Progressive Disclosure) — sparsam mit Context-Tokens.

### Installation — Variante A: via `skills-lock.json`

Wenn dein Projekt den standardisierten `skills-lock.json`-Mechanismus nutzt (z.B. über `claude-granit` oder ähnliches Tooling), trage einen Eintrag ein, der auf einen Release-Tag verweist:

```json
{
  "version": 1,
  "skills": {
    "xiri-go-expert": {
      "source": "xiriframework/xiri-go",
      "sourceType": "github",
      "ref": "v1.2.3"
    }
  }
}
```

Der Loader materialisiert den Skill nach `.claude/skills/xiri-go-expert/` in deinem Projekt. Ersetze `v1.2.3` durch den Tag, der zu deiner installierten `xiri-go`-Version passt (`go list -m github.com/xiriframework/xiri-go`).

### Installation — Variante B: Direkt aus dem Modul-Cache

Weil der Skill bereits im geklonten/herunter­geladenen Modul liegt, kannst du ihn ohne zusätzliches Tooling als Projekt-Skill verlinken oder kopieren:

```bash
# Pfad zum gedownloadeten Modul ermitteln
XIRIGO_DIR=$(go list -m -f '{{.Dir}}' github.com/xiriframework/xiri-go)

# Als Symlink in dein Projekt (empfohlen — folgt Updates via go get)
mkdir -p .claude/skills
ln -s "$XIRIGO_DIR/skills/xiri-go-expert" .claude/skills/xiri-go-expert

# ODER: Kopieren (statisch — wird bei go get -u nicht aktualisiert)
cp -r "$XIRIGO_DIR/skills/xiri-go-expert" .claude/skills/
```

### Installation — Variante C: Global als User-Skill

Wenn du xiri-go in mehreren Projekten nutzt, lohnt sich eine globale Installation. Der Skill ist dann in jeder Claude-Code-Session verfügbar:

```bash
# Claude-Code-Plugin-Verzeichnis (Pfad je nach Installation: ~/.claude/skills/ oder ~/.claude-granit/skills/)
XIRIGO_DIR=$(go list -m -f '{{.Dir}}' github.com/xiriframework/xiri-go)
cp -r "$XIRIGO_DIR/skills/xiri-go-expert" ~/.claude/skills/
```

Aktualisieren nach einem `go get -u`: den globalen Skill-Ordner ersetzen.

### Skill-Struktur

```
skills/xiri-go-expert/
├── SKILL.md                      # Navigation + Minimal-Anker (always-loaded)
├── references/                    # On-demand (nur wenn Claude liest)
│   ├── pages.md                   # Page-Aufbau, 12-Spalten-Grid, PageHeader, Section, Farben
│   ├── tables.md                  # Alle Spalten-Typen, Top/Row/Bulk-Buttons, Inline-Edit
│   ├── table-builder.md           # FieldBuilder-Chaining Deep-Dive
│   ├── table-filtering.md         # Filter-FormGroup, Single/Multi-Parse, Pagination
│   ├── dialogs.md                 # Delete, Form, Table, Waiting + MassDelete/MassEdit
│   ├── form-fields.md             # Alle Feldtypen + SetShowWhen
│   ├── form-builder.md            # BuildAdd/BuildEdit, OnEditValueCheck, BindAndValidate
│   ├── responses.md               # Return-Types, DataResult, DataResponse
│   ├── patterns.md                # End-to-End: CRUD, Inline-Edit, Dashboard, Stepper, …
│   ├── url-routing.md             # *xurl.Url, Sidebar-Prefix-Pattern
│   ├── formatter.md               # Datum/Zahlen/Distanz/Pressure-Formatter
│   ├── uicontext.md               # UiContext, TranslateFunc, Enum-Werte
│   ├── components.md              # Nicht-Tabellen-Komponenten (Tabs, Timeline, …)
│   ├── tachotime.md               # TachoTime (Fahrtenschreiber)
│   ├── enums.md                   # Alle Enum-Werte
│   └── mcp.md                     # MCP-Server: App für Agenten öffnen (read_page/act)
└── evals/
    └── evals.json                 # Test-Prompts + Assertions (für skill-creator)
```

### Kompatibilität

Der Skill ist an den Source-Code **dieses Tags** gekoppelt. Ein `xiri-go-expert` von Tag `v1.2.0` kennt keine APIs, die erst in `v1.3.0` hinzugefügt wurden — immer die Tags synchron halten.

### Feedback / Verbesserungen

Der Skill lebt im selben Repo wie die Library: Wenn du Lücken findest, kann ein PR sowohl Code als auch Skill in einem Commit ergänzen. Siehe [CONTRIBUTING](CONTRIBUTING.md) (falls vorhanden) für Details.

## License

Apache-2.0
