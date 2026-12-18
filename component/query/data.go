package query

import "github.com/xiriframework/xiri-go/component/core"

// QueryData beschreibt das data-JSON, das Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das
// JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type QueryData struct {
	// ponytail: Feld-Schema je Feldtyp ist ein eigener Schritt (Plan schema-vertrag, Folgeschritt)
	Fields            *[]map[string]any    `json:"fields"`
	Dyn               []core.ComponentJSON `json:"dyn"`
	URL               *string              `json:"url"`
	Buttonline        *core.ComponentJSON  `json:"buttonline"`
	SaveState         bool                 `json:"saveState"`
	SaveStateID       *string              `json:"saveStateId"`
	Extra             *map[string]any      `json:"extra"`
	Collapsed         bool                 `json:"collapsed,omitempty"`
	ShowActiveFilters bool                 `json:"showActiveFilters,omitempty"`
	ShowResultCount   bool                 `json:"showResultCount,omitempty"`
}
