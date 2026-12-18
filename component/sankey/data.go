package sankey

import "github.com/xiriframework/xiri-go/component/chart"

// SankeyData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type SankeyData struct {
	chart.BaseData
	Nodes  []NodeData `json:"nodes"`
	Links  []LinkData `json:"links"`
	Orient string     `json:"orient,omitempty"`
}

// NodeData beschreibt einen Knoten.
type NodeData struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// LinkData beschreibt einen Fluss zwischen zwei Knoten (über deren Namen).
type LinkData struct {
	Source string  `json:"source"`
	Target string  `json:"target"`
	Value  float64 `json:"value"`
}
