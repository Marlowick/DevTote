package editor

// Capability is something a language mode's text is or can do. Modes declare
// what they have; tools declare what they need, so that a new mode takes the
// tools that fit it without a switch being taught about it.
type Capability uint8

const (
	// CapabilityText is a document of text: anything that reads text can
	// read it.
	CapabilityText Capability = 1 << iota
	// CapabilityJSON is text that parses as one JSON value, which jq and
	// the JSON actions read.
	CapabilityJSON
	// CapabilityStructured is text whose shape matters: JSON today, and
	// whatever comes next that a formatter or a validator can hold.
	CapabilityStructured
	// CapabilityMarkdown is Markdown, which previews and splits.
	CapabilityMarkdown
	// CapabilityPreview is text with a rendered form beside its source.
	CapabilityPreview
	// CapabilityDiagrams is text that can hold diagram fences, which the
	// Mermaid and PlantUML tools draw.
	CapabilityDiagrams
	// CapabilityCalculation is a sheet of expressions, each line worth a
	// result.
	CapabilityCalculation
)

// Capabilities returns what the mode's text is, as the tools ask for it.
//
// It replaces the switches on the mode name that used to live in every
// panel: a mode that adds a capability takes the tools that fit it, and one
// that lacks it leaves them out, without either side knowing the other's
// name.
func (m Mode) Capabilities() Capability {
	switch m {
	case JSON:
		return CapabilityText | CapabilityJSON | CapabilityStructured
	case Markdown:
		return CapabilityText | CapabilityMarkdown | CapabilityPreview | CapabilityDiagrams
	case Calc:
		return CapabilityText | CapabilityCalculation
	default:
		return CapabilityText | CapabilityDiagrams
	}
}

// Has reports whether the mode has every capability in want. A mode of
// calculation has no document for a tool to read, so it is left out of every
// text tool even though it is text.

func (m Mode) Has(want Capability) bool {
	return m.Capabilities()&want == want
}

// Needs is what a tool asks of a document before it can read it.
type Needs = Capability
