package linechart

import "github.com/xiriframework/xiri-go/component/chart"

// LineChartData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type LineChartData struct {
	chart.BaseData
	Color        string     `json:"color,omitempty"`
	XLabelRotate int        `json:"xLabelRotate,omitempty"`
	YMin         float64    `json:"yMin,omitempty"`
	YMax         float64    `json:"yMax,omitempty"`
	Smooth       bool       `json:"smooth,omitempty"`
	XLabels      []string   `json:"xLabels,omitempty"`
	Lines        []LineData `json:"lines"`
}

// LineData beschreibt eine Linie; values ist null, wenn Line mit nil aufgerufen wurde.
type LineData struct {
	Name   string     `json:"name"`
	Values *[]float64 `json:"values"`
	Color  string     `json:"color,omitempty"`
	Dashed bool       `json:"dashed,omitempty"`
	Area   bool       `json:"area,omitempty"`
}
