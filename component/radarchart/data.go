package radarchart

import "github.com/xiriframework/xiri-go/component/chart"

// RadarChartData beschreibt das data-JSON, das Print ausgibt. Er erzeugt es nicht, ist aber die Quelle für das
// JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu;
// sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type RadarChartData struct {
	chart.BaseData
	Area       bool            `json:"area,omitempty"`
	Indicators []IndicatorData `json:"indicators"`
	Series     []SeriesData    `json:"series"`
}

// IndicatorData beschreibt eine Achse; ohne max skaliert das Frontend selbst.
type IndicatorData struct {
	Name string  `json:"name"`
	Max  float64 `json:"max,omitempty"`
}

// SeriesData beschreibt eine Serie mit einem Wert je Indikator.
type SeriesData struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
	Color  string    `json:"color,omitempty"`
}
