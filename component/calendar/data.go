package calendar

import "github.com/xiriframework/xiri-go/component/chart"

// CalendarData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type CalendarData struct {
	chart.BaseData
	Range      any        `json:"range,omitempty" jsonschema:"Jahr 'YYYY' oder ['YYYY-MM-DD', 'YYYY-MM-DD']"`
	Cells      []CellData `json:"cells"`
	Min        float64    `json:"min,omitempty"`
	Max        float64    `json:"max,omitempty"`
	ColorRange []string   `json:"colorRange,omitempty" jsonschema:"[low, high] als CSS-Farben"`
	CellSize   int        `json:"cellSize,omitempty"`
}

// CellData beschreibt einen Kalendertag (date als 'YYYY-MM-DD').
type CellData struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}
