package bulletchart

import "github.com/xiriframework/xiri-go/component/chart"

// BulletChartData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type BulletChartData struct {
	chart.BaseData
	Color  string  `json:"color,omitempty"`
	Value  float64 `json:"value"`
	Target float64 `json:"target,omitempty"`
	Max    float64 `json:"max,omitempty"`
	Label  string  `json:"label,omitempty"`
}
