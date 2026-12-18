package gantt

import "github.com/xiriframework/xiri-go/component/chart"

// GanttData beschreibt das data-JSON, das Print und PrintData ausgeben (ohne URL). Er erzeugt es nicht,
// ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen in xiri-ng. Ein Feld, das
// printData neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der Golden-Files fehl.
// rows ist null, solange Rows nicht aufgerufen wurde.
type GanttData struct {
	chart.BaseData
	Rows       *[]string  `json:"rows"`
	Tasks      []TaskData `json:"tasks"`
	RangeStart int64      `json:"rangeStart,omitempty"`
	RangeEnd   int64      `json:"rangeEnd,omitempty"`
}

// TaskData beschreibt einen Balken (row ist der Index in rows, start/end in Unix-Millisekunden).
type TaskData struct {
	Row   int    `json:"row"`
	Name  string `json:"name"`
	Start int64  `json:"start"`
	End   int64  `json:"end"`
	Color string `json:"color,omitempty"`
}
