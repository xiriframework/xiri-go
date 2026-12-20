// Package icon provides icon components for the Angular frontend.
package icon

import "github.com/xiriframework/xiri-go/component/core"

// Icon represents an icon component with color and hint
type Icon struct {
	icon    string
	hint    string
	color   core.Color
	options map[string]any
	data    map[string]any
}

// NewIcon creates a new icon component with required parameters
// Optional parameters can be set using builder methods: WithHint(), WithData()
//
// Order: icon, hint, color. Siblings order these differently (e.g. NewTableButton: icon, u, hint,
// color; FieldBuilder.AddButton: icon, color, hint), and core.Color accepts any string literal.
func NewIcon(icon string, hint string, color core.Color, options map[string]any) *Icon {
	return &Icon{
		icon:    icon,
		hint:    hint,
		color:   color,
		options: options,
	}
}

// WithHint sets the tooltip/hint text (optional)
// Returns the Icon for method chaining
func (i *Icon) WithHint(hint string) *Icon {
	i.hint = hint
	return i
}

// WithData sets the custom payload rendered under the explicit top-level
// "data" key. A non-empty payload overrides a "data" key from the options
// passed to NewIcon; a nil or empty payload leaves that key as it is.
func (i *Icon) WithData(payload map[string]any) *Icon {
	i.data = payload
	return i
}

// Print returns the JSON representation of the icon
func (i *Icon) Print(ctx *core.UiContext) map[string]any {
	data := map[string]any{
		"icon":  i.icon,
		"color": string(i.color),
		"hint":  core.Translate(ctx, i.hint),
	}

	// Merge options into data (legacy / structural top-level fields)
	for key, value := range i.options {
		data[key] = value
	}

	// Add custom payload under the explicit "data" key (only if non-empty);
	// overrides any options["data"] passed to NewIcon.
	if len(i.data) > 0 {
		data["data"] = i.data
	}

	return data
}
