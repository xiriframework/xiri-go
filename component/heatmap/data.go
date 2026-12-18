package heatmap

import "github.com/xiriframework/xiri-go/component/chart"

// HeatmapData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
// xLabels/yLabels sind null, solange XLabels/YLabels nicht aufgerufen wurden.
type HeatmapData struct {
	chart.BaseData
	XLabelRotate int        `json:"xLabelRotate,omitempty"`
	XLabels      *[]string  `json:"xLabels"`
	YLabels      *[]string  `json:"yLabels"`
	Cells        []CellData `json:"cells"`
	Min          float64    `json:"min,omitempty"`
	Max          float64    `json:"max,omitempty"`
	ColorRange   []string   `json:"colorRange,omitempty" jsonschema:"[low, high] als CSS-Farben"`
	ShowValues   bool       `json:"showValues,omitempty"`
}

// CellData beschreibt eine Zelle (x/y sind Indizes in xLabels/yLabels).
type CellData struct {
	X     int     `json:"x"`
	Y     int     `json:"y"`
	Value float64 `json:"value"`
}
