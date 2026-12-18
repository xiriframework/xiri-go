// Package expansion provides accordion/expansion panel components for the Angular frontend.
package expansion

import (
	"github.com/xiriframework/xiri-go/component/button"
	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/component/url"
	"github.com/xiriframework/xiri-go/response"
)

// Panel represents an individual panel within an Expansion component
// Angular: XiriExpansionPanelSettings interface
type Panel struct {
	title       string
	description *string
	icon        *string
	disabled    *bool
	expanded    *bool
	lazy        *bool
	unload      *bool
	buttons     *button.ButtonLine
	data        []core.Component
	url         *url.Url
}

// NewPanel creates a new Panel with the given title
func NewPanel(title string) *Panel {
	return &Panel{
		title: title,
		data:  []core.Component{},
	}
}

// WithDescription sets the description text shown next to the title
func (p *Panel) WithDescription(description string) *Panel {
	p.description = &description
	return p
}

// WithIcon sets the Material icon for the panel header
func (p *Panel) WithIcon(icon string) *Panel {
	p.icon = &icon
	return p
}

// WithDisabled sets whether the panel is disabled
func (p *Panel) WithDisabled(disabled bool) *Panel {
	p.disabled = &disabled
	return p
}

// WithExpanded sets whether the panel is initially expanded
func (p *Panel) WithExpanded(expanded bool) *Panel {
	p.expanded = &expanded
	return p
}

// WithLazy sets whether the panel content should be lazy-loaded
// This can override the global lazy setting on the Expansion container
func (p *Panel) WithLazy(lazy bool) *Panel {
	p.lazy = &lazy
	return p
}

// WithUnload sets whether the panel content should be destroyed when closed
// When true, content is re-rendered every time the panel is opened
// This can override the global unload setting on the Expansion container
func (p *Panel) WithUnload(unload bool) *Panel {
	p.unload = &unload
	return p
}

// Buttons sets action buttons rendered in the panel header (right-aligned).
// Clicks on them do not toggle the panel.
func (p *Panel) Buttons(b *button.ButtonLine) *Panel {
	p.buttons = b
	return p
}

// AddContent adds a component to be rendered in the panel content
func (p *Panel) AddContent(component core.Component) *Panel {
	p.data = append(p.data, component)
	return p
}

// Print serializes the Panel to a map for JSON output
// SetURL sets the AJAX URL of the panel. When set, Print emits only the header (title, description,
// icon, buttons, …) plus "url" and an empty "data" array; the frontend loads the panel from this URL
// (POST, body null). Return DataResponse(ctx) of a fully built panel from that endpoint: the frontend
// then replaces title, description, icon, buttons and content, so a response.NewReturnRefreshPanel()
// from a header button, a button in the content or a table action inside the panel re-renders exactly
// this panel. Static content added via AddContent is not printed in URL mode.
func (p *Panel) SetURL(u *url.Url) *Panel {
	p.url = u
	return p
}

// Print returns the JSON representation of the panel. In URL mode (SetURL) it is the shell:
// header fields, "url" and an empty "data" array.
func (p *Panel) Print(ctx *core.UiContext) map[string]any {
	if p.url != nil {
		result := p.printHeader(ctx)
		result["url"] = p.url.PrintPrefix()
		result["data"] = []map[string]any{}
		return result
	}
	return p.printData(ctx)
}

// PrintData returns the complete panel (header + content), regardless of SetURL. Use it for the
// panel endpoint, usually via DataResponse.
func (p *Panel) PrintData(ctx *core.UiContext) map[string]any {
	return p.printData(ctx)
}

// DataResponse returns the complete panel in the {"panel": ...} envelope. Use it as the handler for
// the URL passed to SetURL (return wc.Data(panel)). The envelope differs from NewJSONDataResult's
// {"data": ...} and from Card's {"card": ...} on purpose, so the frontend knows what it received.
func (p *Panel) DataResponse(ctx *core.UiContext) response.DataResult {
	return response.DataResult{Type: response.ResponseJSON, Body: map[string]any{"panel": p.PrintData(ctx)}}
}

// printHeader builds title, description, icon, flags and buttons — shared by Print and PrintData.
func (p *Panel) printHeader(ctx *core.UiContext) map[string]any {
	result := map[string]any{
		"title": core.Translate(ctx, p.title),
	}

	if p.description != nil {
		result["description"] = core.Translate(ctx, *p.description)
	}
	if p.icon != nil {
		result["icon"] = *p.icon
	}
	if p.disabled != nil {
		result["disabled"] = *p.disabled
	}
	if p.expanded != nil {
		result["expanded"] = *p.expanded
	}
	if p.lazy != nil {
		result["lazy"] = *p.lazy
	}
	if p.unload != nil {
		result["unload"] = *p.unload
	}
	if p.buttons != nil {
		result["buttons"] = p.buttons.PrintData(ctx)
	}

	return result
}

// printData builds the complete panel: header plus content components under "data".
func (p *Panel) printData(ctx *core.UiContext) map[string]any {
	result := p.printHeader(ctx)

	// Convert content components to data array
	if len(p.data) > 0 {
		data := make([]map[string]any, len(p.data))
		for i, comp := range p.data {
			data[i] = comp.Print(ctx)
		}
		result["data"] = data
	} else {
		result["data"] = []map[string]any{}
	}

	return result
}

// Expansion represents an accordion/expansion panel container component
// Angular: XiriExpansionSettings interface
type Expansion struct {
	panels         []*Panel
	multi          *bool
	displayMode    *core.ExpansionDisplayMode
	togglePosition *core.ExpansionTogglePosition
	hideToggle     *bool
	lazy           *bool
	unload         *bool
	display        *string
}

// NewExpansion creates a new Expansion container
func NewExpansion() *Expansion {
	return &Expansion{
		panels: []*Panel{},
	}
}

// AddPanel adds a panel to the container
func (e *Expansion) AddPanel(panel *Panel) *Expansion {
	e.panels = append(e.panels, panel)
	return e
}

// WithMulti sets whether multiple panels can be expanded at the same time
func (e *Expansion) WithMulti(multi bool) *Expansion {
	e.multi = &multi
	return e
}

// WithDisplayMode sets the display mode of the accordion
func (e *Expansion) WithDisplayMode(mode core.ExpansionDisplayMode) *Expansion {
	e.displayMode = &mode
	return e
}

// WithTogglePosition sets where the expand/collapse toggle icon is positioned
func (e *Expansion) WithTogglePosition(position core.ExpansionTogglePosition) *Expansion {
	e.togglePosition = &position
	return e
}

// WithHideToggle sets whether the expand/collapse toggle icon is hidden
func (e *Expansion) WithHideToggle(hide bool) *Expansion {
	e.hideToggle = &hide
	return e
}

// WithLazy sets the global lazy-loading setting for all panels
// Individual panels can override this with Panel.WithLazy()
func (e *Expansion) WithLazy(lazy bool) *Expansion {
	e.lazy = &lazy
	return e
}

// WithUnload sets the global unload setting for all panels
// When true, panel content is destroyed when closed and re-rendered when opened
// Individual panels can override this with Panel.WithUnload()
func (e *Expansion) WithUnload(unload bool) *Expansion {
	e.unload = &unload
	return e
}

// WithDisplay sets the CSS display class
func (e *Expansion) WithDisplay(display string) *Expansion {
	e.display = &display
	return e
}

// Print serializes the Expansion to a map for JSON output
func (e *Expansion) Print(ctx *core.UiContext) map[string]any {
	data := map[string]any{}

	// Convert panels
	panelsData := make([]map[string]any, len(e.panels))
	for i, panel := range e.panels {
		panelsData[i] = panel.Print(ctx)
	}
	data["panels"] = panelsData

	// Optional fields - only include if set
	if e.multi != nil {
		data["multi"] = *e.multi
	}
	if e.displayMode != nil {
		data["displayMode"] = string(*e.displayMode)
	}
	if e.togglePosition != nil {
		data["togglePosition"] = string(*e.togglePosition)
	}
	if e.hideToggle != nil {
		data["hideToggle"] = *e.hideToggle
	}
	if e.lazy != nil {
		data["lazy"] = *e.lazy
	}
	if e.unload != nil {
		data["unload"] = *e.unload
	}

	return map[string]any{
		"type":    "expansion",
		"display": e.display,
		"data":    data,
	}
}

// ExpansionData beschreibt das data-JSON, das Expansion.Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für
// das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type ExpansionData struct {
	Panels         []PanelData `json:"panels"`
	Multi          bool        `json:"multi,omitempty"`
	DisplayMode    string      `json:"displayMode,omitempty"`
	TogglePosition string      `json:"togglePosition,omitempty"`
	HideToggle     bool        `json:"hideToggle,omitempty"`
	Lazy           bool        `json:"lazy,omitempty"`
	Unload         bool        `json:"unload,omitempty"`
}

// PanelData beschreibt ein Panel, wie Panel.Print es ausgibt; mit SetURL ist data leer und url gesetzt.
type PanelData struct {
	Title       string                `json:"title"`
	Description string                `json:"description,omitempty"`
	Icon        string                `json:"icon,omitempty"`
	Disabled    bool                  `json:"disabled,omitempty"`
	Expanded    bool                  `json:"expanded,omitempty"`
	Lazy        bool                  `json:"lazy,omitempty"`
	Unload      bool                  `json:"unload,omitempty"`
	Buttons     button.ButtonLineData `json:"buttons,omitempty"`
	URL         string                `json:"url,omitempty"`
	Data        []core.ComponentJSON  `json:"data"`
}
