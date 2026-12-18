package chart

// BaseData beschreibt die Keys aus PrintBaseData, die jeder Chart setzen kann; die <Name>Data-Structs der
// Charts betten ihn ein. color und xLabelRotate stehen nur bei den Charts, die einen Builder dafür haben.
type BaseData struct {
	Title   string `json:"title,omitempty"`
	Compact bool   `json:"compact,omitempty"`
}
