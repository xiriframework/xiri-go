// Package form provides form UI components for the Angular frontend.
package form

import (
	"github.com/xiriframework/xiri-go/component/button"
	"github.com/xiriframework/xiri-go/component/core"
	"github.com/xiriframework/xiri-go/component/url"
)

// Form represents a form component with fields and action buttons
type Form struct {
	fields     []map[string]any
	url        *url.Url
	buttons    []*button.Button
	header     *string
	display    *string
	hookFields func([]map[string]any)
	ctx        *core.UiContext
}

// NewForm creates a new form component with default Back and Save buttons
func NewForm(
	fields []map[string]any,
	u *url.Url,
	header *string,
	buttons []*button.Button,
	display *string,
	ctx *core.UiContext,
) *Form {
	// If no buttons provided, create default Back + Save buttons
	if buttons == nil {
		buttons = []*button.Button{
			button.NewBackButton(
				core.Translate(ctx, "Back"),
				core.ColorPrimary,
				core.ButtonTypeStroked,
				"",
				false,
				nil,
				false,
				nil,
			),
			button.NewFormButton(
				core.Translate(ctx, "Save"),
				u,
				core.ColorPrimary,
				core.ButtonTypeRaised,
				"",
				false,
				nil,
				true,
				nil,
			),
		}
	}

	return &Form{
		fields:     fields,
		url:        u,
		buttons:    buttons,
		header:     header,
		display:    display,
		hookFields: nil,
		ctx:        ctx,
	}
}

// HookFields sets a hook function to modify fields before printing
func (f *Form) HookFields(hook func([]map[string]any)) *Form {
	f.hookFields = hook
	return f
}

// WithHeader sets the form header (optional)
func (f *Form) WithHeader(header string) *Form {
	f.header = &header
	return f
}

// WithDisplay sets the display/layout class (optional)
func (f *Form) WithDisplay(display string) *Form {
	f.display = &display
	return f
}

// Print returns the JSON representation of the form
func (f *Form) Print(ctx *core.UiContext) map[string]any {
	// Use parameter ctx, fall back to stored ctx
	if ctx == nil {
		ctx = f.ctx
	}

	// Prepare buttons
	buttonData := make([]map[string]any, len(f.buttons))
	for i, btn := range f.buttons {
		buttonData[i] = btn.Print(ctx)
	}

	// Apply hook if set
	fields := f.fields
	if f.hookFields != nil {
		f.hookFields(fields)
	}

	return map[string]any{
		"type":    "form",
		"display": f.display,
		"data": map[string]any{
			"header":  f.header,
			"url":     f.url.PrintPrefix(),
			"fields":  fields,
			"buttons": buttonData,
		},
	}
}

// FormData beschreibt das data-JSON, das Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das
// JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type FormData struct {
	Header *string `json:"header"`
	URL    string  `json:"url"`
	// ponytail: Feld-Schema je Feldtyp ist ein eigener Schritt (Plan schema-vertrag, Folgeschritt)
	Fields  *[]map[string]any   `json:"fields"`
	Buttons []button.ButtonData `json:"buttons"`
}
