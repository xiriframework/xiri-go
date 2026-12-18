package piechart

import "github.com/xiriframework/xiri-go/component/chart"

// PieChartData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type PieChartData struct {
	chart.BaseData
	Donut           bool        `json:"donut,omitempty"`
	Nightingale     bool        `json:"nightingale,omitempty"`
	NightingaleType string      `json:"nightingaleType,omitempty"`
	Slices          []SliceData `json:"slices"`
}

// SliceData beschreibt ein Tortenstück.
type SliceData struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Color string  `json:"color,omitempty"`
}
