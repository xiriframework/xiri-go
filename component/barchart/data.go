package barchart

import "github.com/xiriframework/xiri-go/component/chart"

// BarChartData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
// mode steht nicht in data, sondern im Envelope.
type BarChartData struct {
	chart.BaseData
	Color         string      `json:"color,omitempty"`
	XLabelRotate  int         `json:"xLabelRotate,omitempty"`
	YMin          float64     `json:"yMin,omitempty"`
	YMax          float64     `json:"yMax,omitempty"`
	ShowValues    bool        `json:"showValues,omitempty"`
	LabelPosition string      `json:"labelPosition,omitempty"`
	Horizontal    bool        `json:"horizontal,omitempty"`
	Bars          []BarData   `json:"bars,omitempty" jsonschema:"ModeSimple und ModeStacked"`
	Points        []PointData `json:"points,omitempty" jsonschema:"ModeHeatmap"`
}

// BarData beschreibt einen Balken: value bei ModeSimple, segments bei ModeStacked.
type BarData struct {
	Label    string        `json:"label"`
	Name     string        `json:"name,omitempty"`
	Value    float64       `json:"value,omitempty"`
	Segments []SegmentData `json:"segments,omitempty"`
	URL      string        `json:"url,omitempty"`
	Text     string        `json:"text,omitempty"`
}

// SegmentData beschreibt ein Segment eines gestapelten Balkens.
type SegmentData struct {
	Value float64 `json:"value"`
	Color string  `json:"color"`
	Name  string  `json:"name,omitempty"`
}

// PointData beschreibt einen Punkt in ModeHeatmap (time in Unix-Millisekunden).
type PointData struct {
	Time  int64   `json:"time"`
	Value float64 `json:"value"`
	Name  string  `json:"name,omitempty"`
	URL   string  `json:"url,omitempty"`
}
