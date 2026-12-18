package tree

import "github.com/xiriframework/xiri-go/component/chart"

// TreeData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
type TreeData struct {
	chart.BaseData
	Root   NodeData `json:"root,omitzero"`
	Orient string   `json:"orient,omitempty"`
	Layout string   `json:"layout,omitempty"`
}

// NodeData beschreibt einen Knoten (nodeToMap).
type NodeData struct {
	Name      string  `json:"name"`
	Value     float64 `json:"value,omitempty"`
	Collapsed bool    `json:"collapsed,omitempty"`
	// ponytail: jsonschema-go lehnt Zyklen ab, daher sind Kinder nur Objekte; rekursiv (NodeData) erst mit $ref-Nachbearbeitung im Schema.
	Children []map[string]any `json:"children,omitempty" jsonschema:"NodeData"`
}
