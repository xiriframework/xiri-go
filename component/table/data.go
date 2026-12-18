package table

import (
	"github.com/xiriframework/xiri-go/component/button"
	"github.com/xiriframework/xiri-go/component/emptystate"
)

// TableData beschreibt das data-JSON, das Print ausgibt (ohne Filter; mit SetFilter umhüllt Print die Tabelle
// mit einer query). Er erzeugt es nicht, ist aber die Quelle für das JSON Schema (Paket schema) und die TS-Typen
// in xiri-ng. Ein Feld, das Print neu ausgibt, gehört hier dazu; sonst schlägt die Schema-Prüfung der
// Golden-Files fehl. Table[T] ist generisch, das JSON nicht: Zeilen sind formatierte Maps (GetData).
type TableData struct {
	HasFilter  bool              `json:"hasFilter"`
	Fields     []TableFieldData  `json:"fields"`
	Options    TableOptionsData  `json:"options"`
	URL        *string           `json:"url"`
	Data       *[]map[string]any `json:"data" jsonschema:"Zeilen; null mit SetURL"`
	Components *[]map[string]any `json:"components" jsonschema:"immer null"`
}

// TableFieldData beschreibt eine Spalte (tableFieldJSON.print). hide fehlt: versteckte Spalten gibt
// exportFields gar nicht aus.
type TableFieldData struct {
	ID                    string                    `json:"id"`
	Name                  string                    `json:"name"`
	Format                string                    `json:"format"`
	Width                 string                    `json:"width,omitempty"`
	MinWidth              string                    `json:"minWidth,omitempty"`
	Hint                  string                    `json:"hint,omitempty"`
	Display               string                    `json:"display,omitempty"`
	Align                 string                    `json:"align,omitempty"`
	Header                string                    `json:"header,omitempty"`
	HeaderSpan            int                       `json:"headerSpan,omitempty"`
	Search                bool                      `json:"search,omitempty"`
	Sort                  bool                      `json:"sort,omitempty"`
	Sticky                bool                      `json:"sticky,omitempty"`
	Footer                string                    `json:"footer,omitempty"`
	Editable              bool                      `json:"editable,omitempty"`
	EditableOptions       []TableEditableOptionData `json:"editableOptions,omitempty"`
	EditableOptionsURL    string                    `json:"editableOptionsUrl,omitempty"`
	EditableOptionsSearch bool                      `json:"editableOptionsSearch,omitempty"`
	EditableSearchURL     string                    `json:"editableSearchUrl,omitempty"`
	CellObject            string                    `json:"cellObject,omitempty"`
	InputType             *string                   `json:"inputType,omitempty" jsonschema:"bei format input auch null"`
	InputRequired         *bool                     `json:"inputRequired,omitempty"`
	InputLang             *string                   `json:"inputLang,omitempty"`
	InputPaste            *bool                     `json:"inputPaste,omitempty"`
	TextPrefix            string                    `json:"textPrefix,omitempty"`
	TextSuffix            string                    `json:"textSuffix,omitempty"`
	Buttons               []*TableFieldButtonData   `json:"buttons,omitempty" jsonschema:"Index = Button-Key, Lücken sind null"`
	// ponytail: IconSet.AddWithOptions mischt beliebige Keys in das Icon, daher kein Struct.
	Icons map[string]map[string]any `json:"icons,omitempty" jsonschema:"Wert → {icon, color, hint, …Optionen}"`
}

// TableEditableOptionData ist eine Auswahl beim Inline-Edit.
type TableEditableOptionData struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Color string `json:"color,omitempty"`
}

// TableFieldButtonData ist ein Button einer buttons-Spalte.
type TableFieldButtonData struct {
	Icon      string              `json:"icon"`
	Color     string              `json:"color"`
	Hint      string              `json:"hint"`
	Action    string              `json:"action"`
	Target    string              `json:"target,omitempty"`
	MenuItems []TableMenuItemData `json:"menuItems,omitempty"`
}

// TableMenuItemData ist ein Eintrag eines menu-Buttons.
type TableMenuItemData struct {
	Action string `json:"action"`
	Icon   string `json:"icon"`
	Color  string `json:"color"`
	Text   string `json:"text"`
}

// TableOptionsData beschreibt options (exportOptions): jeder Key nur, wenn die Option gesetzt ist.
type TableOptionsData struct {
	Class            string                     `json:"class,omitempty"`
	Title            string                     `json:"title,omitempty"`
	TextNoData       string                     `json:"textNoData,omitempty"`
	EmptyState       *emptystate.EmptyStateData `json:"emptyState,omitempty"`
	ItemsPerPage     int                        `json:"itemsPerPage,omitempty"`
	PageSizes        []int                      `json:"pageSizes,omitempty"`
	Buttons          *TableButtonsData          `json:"buttons,omitempty" jsonschema:"ButtonsTop samt CSV-/Excel-Button"`
	Reload           bool                       `json:"reload,omitempty"`
	Dense            bool                       `json:"dense,omitempty"`
	Density          string                     `json:"density,omitempty"`
	Pagination       bool                       `json:"pagination,omitempty"`
	Search           bool                       `json:"search,omitempty"`
	MinWidth         string                     `json:"minWidth,omitempty"`
	Query            bool                       `json:"query,omitempty"`
	Csv              bool                       `json:"csv,omitempty"`
	SaveState        bool                       `json:"saveState,omitempty"`
	SaveStateID      string                     `json:"saveStateId,omitempty"`
	SaveInput        string                     `json:"saveInput,omitempty"`
	SaveInputURL     string                     `json:"saveInputUrl,omitempty"`
	Borders          bool                       `json:"borders,omitempty"`
	BordersHeader    bool                       `json:"bordersHeader,omitempty"`
	Flat             bool                       `json:"flat,omitempty"`
	Select           bool                       `json:"select,omitempty"`
	SelectButtons    []button.ButtonData        `json:"selectButtons,omitempty"`
	BulkActions      []button.ButtonData        `json:"bulkActions,omitempty"`
	SelectAllResults bool                       `json:"selectAllResults,omitempty"`
	StickyBulkBar    bool                       `json:"stickyBulkBar,omitempty"`
	Footer           bool                       `json:"footer,omitempty"`
	ServerSide       bool                       `json:"serverSide,omitempty"`
	ScrollHeight     string                     `json:"scrollHeight,omitempty"`
	EditURL          string                     `json:"editUrl,omitempty"`
	ReorderURL       string                     `json:"reorderUrl,omitempty"`
	Tree             *TableTreeData             `json:"tree,omitempty"`
}

// TableButtonsData umhüllt die Buttons über der Tabelle (ohne class, anders als buttonline).
type TableButtonsData struct {
	Buttons []button.ButtonData `json:"buttons"`
}

// TableTreeData beschreibt options.tree (TreeConfig).
type TableTreeData struct {
	IDField              string `json:"idField"`
	ParentIDField        string `json:"parentIdField"`
	CollapseAllByDefault bool   `json:"collapseAllByDefault"`
	ShowCounts           bool   `json:"showCounts"`
	TreeColumn           string `json:"treeColumn,omitempty"`
	PersistStateKey      string `json:"persistStateKey,omitempty"`
	AddSubURL            string `json:"addSubUrl,omitempty"`
	AddSubField          string `json:"addSubField,omitempty"`
}
