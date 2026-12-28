package page

type Tone string

const (
	ToneOK        Tone = "ok"
	ToneAttention Tone = "attention"
	ToneProblem   Tone = "problem"
	ToneNeutral   Tone = "neutral"
	ToneIdle      Tone = "idle"
)

type Page struct {
	Status   Status    `json:"status"`
	Sections []Section `json:"sections"`
}

type Status struct {
	Text string `json:"text"`
	Tone Tone   `json:"tone"`
}

type Section struct {
	Title  string  `json:"title"`
	Blocks []Block `json:"blocks"`
}

const (
	BlockText    = "text"
	BlockAlert   = "alert"
	BlockRow     = "row"
	BlockDetails = "details"
	BlockChart   = "chart"
	BlockList    = "list"
	BlockForm    = "form"
	BlockAddress = "address"
	BlockFolded  = "folded"
	BlockLinks   = "links"
)

type Block struct {
	Type    string   `json:"type"`
	Title   string   `json:"title,omitempty"`
	Text    string   `json:"text,omitempty"`
	Tone    Tone     `json:"tone,omitempty"`
	Badge   *Badge   `json:"badge,omitempty"`
	Signal  *int     `json:"signal,omitempty"`
	Details []Detail `json:"details,omitempty"`
	Chart   *Chart   `json:"chart,omitempty"`
	Items   []Item   `json:"items,omitempty"`
	Form    *Form    `json:"form,omitempty"`
	Path    string   `json:"path,omitempty"`
	URL     string   `json:"url,omitempty"`
	Links   []Link   `json:"links,omitempty"`
	Blocks  []Block  `json:"blocks,omitempty"`
}

type Link struct {
	Label string `json:"label"`
	Path  string `json:"path,omitempty"`
}

type Badge struct {
	Text string `json:"text"`
	Tone Tone   `json:"tone,omitempty"`
}

type Detail struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Chart struct {
	Values      []float64 `json:"values"`
	Max         float64   `json:"max"`
	StepSeconds int       `json:"stepSeconds"`
	Unit        string    `json:"unit,omitempty"`
}

type Item struct {
	Title   string   `json:"title"`
	When    string   `json:"when,omitempty"`
	Lines   []string `json:"lines,omitempty"`
	Badges  []Badge  `json:"badges,omitempty"`
	Actions []Form   `json:"actions,omitempty"`
}

type Form struct {
	Label   string            `json:"label"`
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Success string            `json:"success,omitempty"`
	Confirm string            `json:"confirm,omitempty"`
	Danger  bool              `json:"danger,omitempty"`
	Values  map[string]string `json:"values,omitempty"`
	Fields  []Field           `json:"fields,omitempty"`
	Note    string            `json:"note,omitempty"`
}

const (
	FieldPassword = "password"
	FieldNumber   = "number"
	FieldSelect   = "select"
	FieldFile     = "file"
	FieldCheckbox = "checkbox"
)

type Field struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Type        string   `json:"type,omitempty"`
	Value       string   `json:"value,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Hint        string   `json:"hint,omitempty"`
	Options     []Option `json:"options,omitempty"`
	Accept      string   `json:"accept,omitempty"`
	Required    bool     `json:"required,omitempty"`
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}
