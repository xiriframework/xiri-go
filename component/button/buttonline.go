package button

import (
	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/response"
)

// ButtonLine represents a container for multiple buttons with layout options
type ButtonLine struct {
	class   string
	display *string
	buttons []*Button
}

// NewButtonLine creates a new button line container
// If class is empty string, defaults to "right"
func NewButtonLine(class string, display *string) *ButtonLine {
	if class == "" {
		class = "right"
	}
	return &ButtonLine{
		class:   class,
		display: display,
		buttons: make([]*Button, 0),
	}
}

// Add adds a button to the button line
func (bl *ButtonLine) Add(button *Button) *ButtonLine {
	bl.buttons = append(bl.buttons, button)
	return bl
}

// Builder methods for optional button line properties

// WithDisplay sets the display/layout class (optional)
// Returns the ButtonLine for method chaining
func (bl *ButtonLine) WithDisplay(display string) *ButtonLine {
	bl.display = &display
	return bl
}

// Print returns the full component JSON representation
func (bl *ButtonLine) Print(ctx *core.UiContext) map[string]any {
	// Serialize buttons
	buttonData := make([]map[string]any, len(bl.buttons))
	for i, button := range bl.buttons {
		buttonData[i] = button.Print(ctx)
	}

	return map[string]any{
		"type":    "buttonline",
		"display": bl.display,
		"data": map[string]any{
			"class":   bl.class,
			"buttons": buttonData,
		},
	}
}

// PrintData returns just the data portion (without type wrapper)
func (bl *ButtonLine) PrintData(ctx *core.UiContext) map[string]any {
	// Serialize buttons
	buttonData := make([]map[string]any, len(bl.buttons))
	for i, button := range bl.buttons {
		buttonData[i] = button.Print(ctx)
	}

	return map[string]any{
		"class":   bl.class,
		"buttons": buttonData,
	}
}

// DataResponse returns a DataResult wrapping the button line data in {"data": ...} envelope.
func (bl *ButtonLine) DataResponse(ctx *core.UiContext) response.DataResult {
	return response.NewJSONDataResult(bl.PrintData(ctx))
}

// PrintButtons returns just the buttons array
func (bl *ButtonLine) PrintButtons(ctx *core.UiContext) []map[string]any {
	// Serialize buttons
	buttonData := make([]map[string]any, len(bl.buttons))
	for i, button := range bl.buttons {
		buttonData[i] = button.Print(ctx)
	}
	return buttonData
}

// ButtonLineData beschreibt das data-JSON, das Print und PrintData ausgeben (auch als buttons in page-header,
// section, toolbar und expansion). Er erzeugt es nicht, ist aber die Quelle für das JSON Schema (Paket schema) und
// die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der
// Golden-Files fehl.
type ButtonLineData struct {
	Class   string       `json:"class"`
	Buttons []ButtonData `json:"buttons"`
}

// ButtonData beschreibt das JSON, das Button.Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das JSON
// Schema (Paket schema). Ein Feld, das Print neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung fehl.
type ButtonData struct {
	Action   string         `json:"action"`
	URL      string         `json:"url"`
	Type     string         `json:"type"`
	Color    string         `json:"color"`
	Disabled bool           `json:"disabled"`
	Default  bool           `json:"default"`
	Hint     string         `json:"hint"`
	Target   string         `json:"target"`
	TabIndex *int           `json:"tabIndex,omitempty"`
	Icon     string         `json:"icon,omitempty"`
	Text     string         `json:"text,omitempty"`
	Filename string         `json:"filename,omitempty"`
	Data     map[string]any `json:"data,omitempty" jsonschema:"Nutzdaten aus WithData"`
	Hide     bool           `json:"hide,omitempty"`
	AutoLoad bool           `json:"autoLoad,omitempty"`
	// Aus TableButton.WithSelectCount (über WithOption).
	SelectMin *int `json:"selectMin,omitempty"`
	SelectMax *int `json:"selectMax,omitempty"`
}
