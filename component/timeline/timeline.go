package timeline

import (
	"github.com/xiriframework/xiri-go/component/core"
)

// Item represents a single timeline entry.
type Item struct {
	title       string
	description string
	datetime    string
	icon        string
	iconColor   string
}

// Timeline represents a timeline component for displaying chronological events.
type Timeline struct {
	items       []*Item
	display     string
	orientation core.TimelineOrientation
}

// New creates a new Timeline component.
func New() *Timeline {
	return &Timeline{
		items: make([]*Item, 0),
	}
}

// Add adds a timeline item with title.
func (t *Timeline) Add(title string) *Item {
	item := &Item{title: title}
	t.items = append(t.items, item)
	return item
}

// WithOrientation sets the layout orientation (horizontal or vertical).
// Default is vertical when unset.
func (t *Timeline) WithOrientation(o core.TimelineOrientation) *Timeline {
	t.orientation = o
	return t
}

// WithDisplay sets the display/layout class.
func (t *Timeline) WithDisplay(display string) *Timeline {
	t.display = display
	return t
}

// Description sets the description on the item.
func (i *Item) Description(description string) *Item {
	i.description = description
	return i
}

// Datetime sets the datetime string on the item.
func (i *Item) Datetime(datetime string) *Item {
	i.datetime = datetime
	return i
}

// Icon sets the Material icon on the item.
func (i *Item) Icon(icon string) *Item {
	i.icon = icon
	return i
}

// IconColor sets the icon color on the item.
func (i *Item) IconColor(color string) *Item {
	i.iconColor = color
	return i
}

// Print returns the JSON representation of the timeline component.
func (t *Timeline) Print(ctx *core.UiContext) map[string]any {
	items := make([]map[string]any, len(t.items))
	for idx, item := range t.items {
		entry := map[string]any{
			"title": core.Translate(ctx, item.title),
		}
		if item.description != "" {
			entry["description"] = core.Translate(ctx, item.description)
		}
		if item.datetime != "" {
			entry["datetime"] = item.datetime
		}
		if item.icon != "" {
			entry["icon"] = item.icon
		}
		if item.iconColor != "" {
			entry["iconColor"] = item.iconColor
		}
		items[idx] = entry
	}

	data := map[string]any{
		"items": items,
	}
	if t.orientation != "" {
		data["orientation"] = string(t.orientation)
	}

	result := map[string]any{
		"type": "timeline",
		"data": data,
	}
	if t.display != "" {
		result["display"] = t.display
	}

	return result
}

// TimelineData beschreibt das data-JSON, das Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das
// JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type TimelineData struct {
	Items       []ItemData `json:"items"`
	Orientation string     `json:"orientation,omitempty"`
}

// ItemData ist ein Eintrag in TimelineData.Items.
type ItemData struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Datetime    string `json:"datetime,omitempty"`
	Icon        string `json:"icon,omitempty"`
	IconColor   string `json:"iconColor,omitempty"`
}
