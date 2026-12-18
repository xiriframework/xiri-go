// Package toolbar provides a toolbar component with title, icon, search, and action buttons.
package toolbar

import (
	"github.com/xiriframework/xiri-go/component/button"
	"github.com/xiriframework/xiri-go/component/core"
)

// SearchConfig holds configuration for the toolbar search field.
type SearchConfig struct {
	Placeholder *string
}

// Toolbar represents a toolbar with optional title, icon, search, and buttons.
type Toolbar struct {
	title   *string
	icon    *string
	search  *SearchConfig
	buttons *button.ButtonLine
	display *string
}

// New creates a new Toolbar.
func New() *Toolbar {
	return &Toolbar{}
}

// Title sets the toolbar title.
func (t *Toolbar) Title(title string) *Toolbar {
	t.title = &title
	return t
}

// Icon sets the toolbar icon.
func (t *Toolbar) Icon(icon string) *Toolbar {
	t.icon = &icon
	return t
}

// Search enables the search field with an optional placeholder.
func (t *Toolbar) Search(placeholder *string) *Toolbar {
	t.search = &SearchConfig{Placeholder: placeholder}
	return t
}

// Buttons sets the action buttons.
func (t *Toolbar) Buttons(b *button.ButtonLine) *Toolbar {
	t.buttons = b
	return t
}

// WithDisplay sets the display/layout class.
func (t *Toolbar) WithDisplay(display string) *Toolbar {
	t.display = &display
	return t
}

// Print returns the JSON representation of the toolbar component.
func (t *Toolbar) Print(ctx *core.UiContext) map[string]any {
	data := make(map[string]any)

	if t.title != nil {
		data["title"] = core.Translate(ctx, *t.title)
	}
	if t.icon != nil {
		data["icon"] = *t.icon
	}
	if t.search != nil {
		if t.search.Placeholder != nil {
			data["search"] = map[string]any{
				"placeholder": core.Translate(ctx, *t.search.Placeholder),
			}
		} else {
			data["search"] = true
		}
	}
	if t.buttons != nil {
		data["buttons"] = t.buttons.PrintData(ctx)
	}

	result := map[string]any{
		"type": "toolbar",
		"data": data,
	}

	if t.display != nil {
		result["display"] = *t.display
	}

	return result
}

// ToolbarData beschreibt das data-JSON, das Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das
// JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type ToolbarData struct {
	Title   string                `json:"title,omitempty"`
	Icon    string                `json:"icon,omitempty"`
	Search  any                   `json:"search,omitempty" jsonschema:"true oder {placeholder}"`
	Buttons button.ButtonLineData `json:"buttons,omitempty"`
}
