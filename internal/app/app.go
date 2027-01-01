package app

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sriharip316/tablo/internal/filter"
	"github.com/sriharip316/tablo/internal/flatten"
	"github.com/sriharip316/tablo/internal/input"
	"github.com/sriharip316/tablo/internal/parse"
	"github.com/sriharip316/tablo/internal/render"
	"github.com/sriharip316/tablo/internal/selectors"
	"github.com/sriharip316/tablo/internal/sort"
)

// Config groups application configuration into logical sections
type Config struct {
	Input     InputConfig
	Flatten   FlattenConfig
	Selection SelectionConfig
	Filter    FilterConfig
	Sort      SortConfig
	Output    OutputConfig
	General   GeneralConfig
}

type InputConfig struct {
	File        string
	String      string
	Format      string
	CSVNoHeader bool
}

type FlattenConfig struct {
	Enabled            bool
	Paths              []string
	MaxDepth           int
	FlattenSimpleArray bool
}

type SelectionConfig struct {
	SelectExpr   string
	SelectFile   string
	ExcludeExpr  string
	StrictSelect bool
}

type FilterConfig struct {
	WhereExprs []string
}

type SortConfig struct {
	Columns []string
}

type OutputConfig struct {
	Style          string
	ASCIIOnly      bool
	NoHeader       bool
	HeaderCase     string
	MaxColWidth    int
	WrapMode       string
	TruncateSuffix string
	NullStr        string
	BoolStr        string
	Precision      int
	FilePath       string
	IndexColumn    bool
	Limit          int
}

type GeneralConfig struct {
	Quiet bool
}

// Application encapsulates the core application logic
type Application struct {
	config Config
	stdin  io.Reader
}

// New creates a new Application instance
func New(config Config, stdin io.Reader) *Application {
	return &Application{
		config: config,
		stdin:  stdin,
	}
}

// Run executes the main application logic
func (app *Application) Run() error {
	// Validate configuration
	if err := app.validateConfig(); err != nil {
		return err
	}

	// Read input
	data, err := app.readInput()
	if err != nil {
		return NewError(ErrCodeInput, "failed to read input", err)
	}

	// Parse data
	parsed, err := app.parseData(data)
	if err != nil {
		return NewError(ErrCodeParse, "failed to parse input", err)
	}

	// Process data (flatten, select, etc.)
	model, err := app.processData(parsed)
	if err != nil {
		return NewError(ErrCodeProcessing, "failed to process data", err)
	}

	// Render output
	output, err := app.renderOutput(model)
	if err != nil {
		return NewError(ErrCodeRender, "failed to render output", err)
	}

	// Write output
	if err := app.writeOutput(output); err != nil {
		return NewError(ErrCodeOutput, "failed to write output", err)
	}

	return nil
}

func (app *Application) validateConfig() error {
	if app.config.Input.String != "" && app.config.Input.File != "" {
		return NewError(ErrCodeUsage, MsgConflictingInputs, nil)
	}
	if app.config.Output.Precision > MaxPrecision {
		return NewError(ErrCodeUsage, fmt.Sprintf("precision exceeds maximum limit of %d", MaxPrecision), nil)
	}
	if app.config.Output.MaxColWidth > MaxColumnWidth {
		return NewError(ErrCodeUsage, fmt.Sprintf("max column width exceeds maximum limit of %d", MaxColumnWidth), nil)
	}
	if app.config.Flatten.MaxDepth > MaxDepthLimit {
		return NewError(ErrCodeUsage, fmt.Sprintf("max depth exceeds maximum limit of %d", MaxDepthLimit), nil)
	}

	// Reject invalid negatives instead of silently falling back to defaults
	if app.config.Output.Limit < 0 {
		return NewError(ErrCodeUsage, "limit must be >= 0 (0 = no limit)", nil)
	}
	if app.config.Output.MaxColWidth < 0 {
		return NewError(ErrCodeUsage, "max column width must be >= 0 (0 = no limit)", nil)
	}
	if app.config.Output.Precision < -1 {
		return NewError(ErrCodeUsage, "precision must be >= -1 (-1 = no change)", nil)
	}
	if app.config.Flatten.MaxDepth < -1 {
		return NewError(ErrCodeUsage, "max depth must be >= -1 (-1 = unlimited)", nil)
	}

	// Validate enum choices; empty means unset and the default applies
	if err := validateEnumChoice("style", app.config.Output.Style, []string{
		StyleHeavy, StyleLight, StyleDouble, StyleASCII, StyleMarkdown,
		StyleCompact, StyleBorderless, StyleHTML, StyleCSV,
	}); err != nil {
		return err
	}
	if err := validateEnumChoice("header-case", app.config.Output.HeaderCase, []string{
		HeaderCaseOriginal, HeaderCaseUpper, HeaderCaseLower, HeaderCaseTitle,
	}); err != nil {
		return err
	}
	if err := validateEnumChoice("wrap", app.config.Output.WrapMode, []string{
		WrapModeOff, WrapModeWord, WrapModeChar,
	}); err != nil {
		return err
	}
	if err := validateEnumChoice("format", app.config.Input.Format, []string{
		FormatAuto, FormatJSON, FormatJSONL, FormatYAML, FormatYML, FormatCSV,
	}); err != nil {
		return err
	}
	if app.config.Output.BoolStr != "" && !strings.Contains(app.config.Output.BoolStr, ColonSeparator) {
		return NewError(ErrCodeUsage, fmt.Sprintf("invalid --bool-str value %q: expected true:false format", app.config.Output.BoolStr), nil)
	}
	return nil
}

// validateEnumChoice errors when value is non-empty and not one of allowed
// (case-insensitive), so typos fail loudly instead of falling back silently.
func validateEnumChoice(flag, value string, allowed []string) error {
	if value == "" {
		return nil
	}
	for _, a := range allowed {
		if strings.EqualFold(value, a) {
			return nil
		}
	}
	return NewError(ErrCodeUsage, fmt.Sprintf("invalid --%s value %q: allowed values are %s", flag, value, strings.Join(allowed, ", ")), nil)
}

func (app *Application) readInput() ([]byte, error) {
	reader := input.NewReader(app.config.Input.String, app.config.Input.File, app.stdin, MaxInputSizeBytes)
	return reader.Read()
}

func (app *Application) parseData(data []byte) (any, error) {
	detector := parse.Detector{
		Explicit: app.config.Input.Format,
		FilePath: app.config.Input.File,
	}
	format := detector.Detect(data)
	opts := parse.ParseOptions{
		CSVNoHeader: app.config.Input.CSVNoHeader,
	}
	return parse.Parse(data, format, opts)
}

func (app *Application) processData(parsed any) (render.Model, error) {
	// Normalize data structure
	normalized := app.normalizeData(parsed)

	// Apply flattening
	flattenOpts := flatten.Options{
		Enabled:            app.config.Flatten.Enabled || len(app.config.Flatten.Paths) > 0,
		MaxDepth:           app.config.Flatten.MaxDepth,
		DivePaths:          app.config.Flatten.Paths,
		FlattenSimpleArray: app.config.Flatten.FlattenSimpleArray,
	}

	// Determine processing mode based on data structure
	switch data := normalized.(type) {
	case map[string]any:
		return app.processObject(data, flattenOpts)
	case []any:
		return app.processArray(data, flattenOpts)
	default:
		// Single primitive value, through the same pipeline as primitive
		// arrays so filter/sort/limit/selection still apply
		return app.processPrimitiveArray([]any{data})
	}
}

func (app *Application) normalizeData(parsed any) any {
	switch v := parsed.(type) {
	case []any:
		for i, item := range v {
			v[i] = app.normalizeData(item)
		}
		return v
	case map[string]any:
		for key, val := range v {
			v[key] = app.normalizeData(val)
		}
		return v
	case map[any]any:
		// ToStringKeyMap already runs parse.normalize recursively over the
		// values, so no second walk is needed here
		return parse.ToStringKeyMap(v)
	case []map[string]any:
		// Convert []map[string]any to []any for CSV support
		result := make([]any, len(v))
		for i, m := range v {
			result[i] = app.normalizeData(m)
		}
		return result
	default:
		return v
	}
}

func (app *Application) processObject(obj map[string]any, flattenOpts flatten.Options) (render.Model, error) {
	flattened := flatten.FlattenObject(obj, flattenOpts)

	// Apply selection
	keys, err := app.applySelection(flattened.Keys())
	if err != nil {
		return render.Model{}, err
	}

	return render.Model{
		Mode:    render.ModeObjectKV,
		KV:      flattened,
		KVOrder: keys,
	}, nil
}

// processPrimitiveArray handles arrays of non-object values (and single
// scalars) as a synthetic VALUE column, running the same filter, sort,
// limit, and selection pipeline as object rows so those flags never fail
// silently.
func (app *Application) processPrimitiveArray(arr []any) (render.Model, error) {
	rows := make([]flatten.FlatKV, 0, len(arr))
	for _, v := range arr {
		rows = append(rows, flatten.FlatKV{"VALUE": v})
	}

	filteredRows, err := app.applyRowFiltering(rows)
	if err != nil {
		return render.Model{}, err
	}

	sortedRows := app.applySorting(filteredRows)

	// Apply limit after filtering and sorting
	if app.config.Output.Limit > 0 && len(sortedRows) > app.config.Output.Limit {
		sortedRows = sortedRows[:app.config.Output.Limit]
	}

	// Same pre-filter fallback as processArray: an empty filter result must
	// not make --strict-select report input columns as missing.
	headerRows := sortedRows
	if len(headerRows) == 0 {
		headerRows = rows
	}
	headers := selectors.HeadersUnion(headerRows)
	filteredHeaders, err := app.applySelection(headers)
	if err != nil {
		return render.Model{}, err
	}

	return render.FromFlatRows(sortedRows, filteredHeaders, app.config.Output.IndexColumn), nil
}

func (app *Application) processArray(arr []any, flattenOpts flatten.Options) (render.Model, error) {
	// Check if array contains objects
	if !parse.ArrayIsObjects(arr) {
		return app.processPrimitiveArray(arr)
	}

	// Process array of objects
	flatRows := flatten.FlattenRows(arr, flattenOpts)

	// Apply row filtering
	filteredRows, err := app.applyRowFiltering(flatRows)
	if err != nil {
		return render.Model{}, err
	}

	// Apply sorting
	sortedRows := app.applySorting(filteredRows)

	// Apply limit after filtering and sorting
	if app.config.Output.Limit > 0 && len(sortedRows) > app.config.Output.Limit {
		sortedRows = sortedRows[:app.config.Output.Limit]
	}

	// Get union of headers from the rows that will actually be rendered, so
	// columns that only exist in later (hidden) rows do not leak into output.
	// When filtering matched nothing, fall back to the pre-filter rows so
	// --strict-select validates against columns that exist in the input.
	headerRows := sortedRows
	if len(headerRows) == 0 {
		headerRows = flatRows
	}
	headers := selectors.HeadersUnion(headerRows)

	// Apply selection
	filteredHeaders, err := app.applySelection(headers)
	if err != nil {
		return render.Model{}, err
	}

	// If no rows remain after filtering and sorting, return empty rows model
	if len(sortedRows) == 0 {
		return render.Model{
			Mode:        render.ModeRows,
			Headers:     filteredHeaders,
			Rows:        nil,
			IndexColumn: app.config.Output.IndexColumn,
		}, nil
	}

	// If limit is 1, treat it as a single object. Stay in row mode when an
	// index column was requested, since the vertical KEY|VALUE layout has no
	// place for it.
	if app.config.Output.Limit == 1 && !app.config.Output.IndexColumn {
		return render.Model{
			Mode:    render.ModeObjectKV,
			KV:      sortedRows[0],
			KVOrder: filteredHeaders,
		}, nil
	}

	return render.FromFlatRows(sortedRows, filteredHeaders, app.config.Output.IndexColumn), nil
}

func (app *Application) applySelection(keys []string) ([]string, error) {
	include, exclude, err := app.compileSelectors()
	if err != nil {
		return nil, err
	}

	filtered := selectors.ApplyToKeys(keys, include, exclude)

	// Check strict selection requirements against the original keys, not the
	// filtered result: a path that exists but was removed by --exclude was
	// still found in the data.
	if app.config.Selection.StrictSelect && len(include) > 0 {
		missing := selectors.MissingExpressions(keys, include)
		if len(missing) > 0 {
			return nil, NewError(ErrCodeSelection, "missing selected paths: "+strings.Join(missing, ", "), nil)
		}
	}

	return filtered, nil
}

func (app *Application) compileSelectors() (include, exclude []selectors.Expr, err error) {
	// Compile include selectors
	var includePatterns []string
	if app.config.Selection.SelectExpr != "" {
		includePatterns = append(includePatterns, splitCommaString(app.config.Selection.SelectExpr)...)
	}
	if app.config.Selection.SelectFile != "" {
		filePatterns, err := app.readSelectFile()
		if err != nil {
			return nil, nil, err
		}
		includePatterns = append(includePatterns, filePatterns...)
	}

	include, err = selectors.CompileMany(includePatterns)
	if err != nil {
		return nil, nil, NewError(ErrCodeUsage, "invalid include selector", err)
	}

	// Compile exclude selectors
	var excludePatterns []string
	if app.config.Selection.ExcludeExpr != "" {
		excludePatterns = splitCommaString(app.config.Selection.ExcludeExpr)
	}

	exclude, err = selectors.CompileMany(excludePatterns)
	if err != nil {
		return nil, nil, NewError(ErrCodeUsage, "invalid exclude selector", err)
	}

	return include, exclude, nil
}

func (app *Application) readSelectFile() ([]string, error) {
	data, err := os.ReadFile(app.config.Selection.SelectFile)
	if err != nil {
		return nil, err
	}

	var patterns []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns, nil
}

func (app *Application) renderOutput(model render.Model) (string, error) {
	opts := render.Options{
		Style:          app.config.Output.Style,
		ASCIIOnly:      app.config.Output.ASCIIOnly,
		NoHeader:       app.config.Output.NoHeader,
		HeaderCase:     app.config.Output.HeaderCase,
		MaxColWidth:    app.config.Output.MaxColWidth,
		WrapMode:       app.config.Output.WrapMode,
		TruncateSuffix: app.config.Output.TruncateSuffix,
		NullStr:        app.config.Output.NullStr,
		BoolStr:        app.config.Output.BoolStr,
		Precision:      app.config.Output.Precision,
	}

	return render.Render(model, opts)
}

func (app *Application) applyRowFiltering(rows []flatten.FlatKV) ([]flatten.FlatKV, error) {
	if len(app.config.Filter.WhereExprs) == 0 {
		return rows, nil
	}

	conditions, err := filter.ParseConditions(app.config.Filter.WhereExprs)
	if err != nil {
		return nil, NewError(ErrCodeUsage, "invalid filter condition", err)
	}

	rowFilter := filter.NewFilter(conditions)
	return rowFilter.Apply(rows), nil
}

func (app *Application) applySorting(rows []flatten.FlatKV) []flatten.FlatKV {
	if len(app.config.Sort.Columns) == 0 {
		return rows
	}

	// Parse comma-separated column specifications
	var expandedColumns []string
	for _, col := range app.config.Sort.Columns {
		expandedColumns = append(expandedColumns, splitCommaString(col)...)
	}

	sortOpts := sort.Options{
		Columns: expandedColumns,
	}

	sorter := sort.New(sortOpts)
	return sorter.Sort(rows)
}

func (app *Application) writeOutput(output string) (err error) {
	var writer io.Writer = os.Stdout

	if app.config.Output.FilePath != "" {
		file, createErr := os.Create(app.config.Output.FilePath)
		if createErr != nil {
			return createErr
		}
		defer func() {
			if closeErr := file.Close(); closeErr != nil && err == nil {
				err = closeErr
			}
		}()
		writer = file
	}

	if _, err = io.WriteString(writer, output); err != nil {
		return err
	}

	if !strings.HasSuffix(output, "\n") {
		_, err = io.WriteString(writer, "\n")
		return err
	}

	return nil
}

// Helper functions
func splitCommaString(s string) []string {
	var result []string
	for part := range strings.SplitSeq(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
