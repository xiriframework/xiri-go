package scatterchart

import "github.com/xiriframework/xiri-go/component/chart"

// ScatterChartData beschreibt das data-JSON, das Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das
// JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type ScatterChartData struct {
	chart.BaseData
	XLabel string       `json:"xLabel,omitempty"`
	YLabel string       `json:"yLabel,omitempty"`
	Series []SeriesData `json:"series"`
}

// SeriesData beschreibt eine Punktgruppe.
type SeriesData struct {
	Name   string      `json:"name"`
	Points []PointData `json:"points"`
	Color  string      `json:"color,omitempty"`
}

// PointData beschreibt einen Punkt; name erscheint im Tooltip.
type PointData struct {
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Name string  `json:"name,omitempty"`
}
