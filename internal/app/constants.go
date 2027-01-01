package app

// Style constants
const (
	StyleHeavy      = "heavy"
	StyleLight      = "light"
	StyleDouble     = "double"
	StyleASCII      = "ascii"
	StyleMarkdown   = "markdown"
	StyleCompact    = "compact"
	StyleBorderless = "borderless"
	StyleHTML       = "html"
	StyleCSV        = "csv"
)

// Format constants
const (
	FormatAuto  = "auto"
	FormatJSON  = "json"
	FormatYAML  = "yaml"
	FormatYML   = "yml"
	FormatCSV   = "csv"
	FormatJSONL = "jsonl"
)

// Header case constants
const (
	HeaderCaseOriginal = "original"
	HeaderCaseUpper    = "upper"
	HeaderCaseLower    = "lower"
	HeaderCaseTitle    = "title"
)

// Wrap mode constants
const (
	WrapModeOff  = "off"
	WrapModeWord = "word"
	WrapModeChar = "char"
)

// Separators and delimiters
const (
	ColonSeparator = ":"
)

// Validation limits
const (
	MaxInputSizeMB    = 50
	MaxInputSizeBytes = MaxInputSizeMB * 1024 * 1024
	MaxColumnWidth    = 1000
	MaxPrecision      = 20
	MaxDepthLimit     = 100
)

// Messages
const (
	MsgConflictingInputs = "conflicting inputs: --input and --file cannot be used together"
)
