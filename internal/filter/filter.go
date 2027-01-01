package filter

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/sriharip316/tablo/internal/flatten"
)

var (
	regexCache sync.Map // map[string]*regexp.Regexp
)

// Operator represents comparison operators for filtering
type Operator int

const (
	OpEqual Operator = iota
	OpNotEqual
	OpGreaterThan
	OpGreaterThanEqual
	OpLessThan
	OpLessThanEqual
	OpContains
	OpNotContains
	OpMatch
	OpNotMatch
)

// String returns the string representation of the operator
func (op Operator) String() string {
	switch op {
	case OpEqual:
		return "="
	case OpNotEqual:
		return "!="
	case OpGreaterThan:
		return ">"
	case OpGreaterThanEqual:
		return ">="
	case OpLessThan:
		return "<"
	case OpLessThanEqual:
		return "<="
	case OpContains:
		return "~"
	case OpNotContains:
		return "!~"
	case OpMatch:
		return "=~"
	case OpNotMatch:
		return "!=~"
	default:
		return "unknown"
	}
}

// Condition represents a single filter condition
type Condition struct {
	Path     string
	Operator Operator
	Value    string
	regex    *regexp.Regexp // compiled regex for match operators
}

// Filter represents a collection of filter conditions
type Filter struct {
	Conditions []Condition
}

// ParseCondition parses a filter condition string like "name=John" or "age>25"
func ParseCondition(expr string) (Condition, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return Condition{}, fmt.Errorf("empty filter expression")
	}

	// Try different operators in order of longest first to avoid conflicts
	operators := []struct {
		op  Operator
		str string
	}{
		{OpNotMatch, "!=~"},
		{OpGreaterThanEqual, ">="},
		{OpLessThanEqual, "<="},
		{OpNotEqual, "!="},
		{OpNotContains, "!~"},
		{OpMatch, "=~"},
		{OpEqual, "="},
		{OpGreaterThan, ">"},
		{OpLessThan, "<"},
		{OpContains, "~"},
	}

	// Find the earliest matching operator in the expression
	earliestIdx := -1
	var matchedOp Operator
	var matchedOpStr string

	for _, opDef := range operators {
		idx := strings.Index(expr, opDef.str)
		if idx > 0 {
			if earliestIdx == -1 || idx < earliestIdx || (idx == earliestIdx && len(opDef.str) > len(matchedOpStr)) {
				earliestIdx = idx
				matchedOp = opDef.op
				matchedOpStr = opDef.str
			}
		}
	}

	if earliestIdx == -1 {
		return Condition{}, fmt.Errorf("invalid filter expression %q: no valid operator found", expr)
	}

	path := strings.TrimSpace(expr[:earliestIdx])
	value := strings.TrimSpace(expr[earliestIdx+len(matchedOpStr):])

	condition := Condition{
		Path:     path,
		Operator: matchedOp,
		Value:    value,
	}

	// Compile regex for match operators
	if matchedOp == OpMatch || matchedOp == OpNotMatch {
		if cached, ok := regexCache.Load(value); ok {
			condition.regex = cached.(*regexp.Regexp)
		} else {
			regex, err := regexp.Compile(value)
			if err != nil {
				return Condition{}, fmt.Errorf("invalid regex pattern %q: %w", value, err)
			}
			regexCache.Store(value, regex)
			condition.regex = regex
		}
	}

	return condition, nil
}

// ParseConditions parses multiple filter condition strings
func ParseConditions(exprs []string) ([]Condition, error) {
	conditions := make([]Condition, 0, len(exprs))
	for _, expr := range exprs {
		expr = strings.TrimSpace(expr)
		if expr == "" {
			continue
		}
		condition, err := ParseCondition(expr)
		if err != nil {
			return nil, err
		}
		conditions = append(conditions, condition)
	}
	return conditions, nil
}

// NewFilter creates a new filter with the given conditions
func NewFilter(conditions []Condition) *Filter {
	return &Filter{Conditions: conditions}
}

// Apply applies the filter to a slice of flattened rows
func (f *Filter) Apply(rows []flatten.FlatKV) []flatten.FlatKV {
	if len(f.Conditions) == 0 {
		return rows
	}

	filtered := make([]flatten.FlatKV, 0, len(rows))
	for _, row := range rows {
		if f.matchesRow(row) {
			filtered = append(filtered, row)
		}
	}
	return filtered
}

// matchesRow checks if a row matches all filter conditions (AND logic)
func (f *Filter) matchesRow(row flatten.FlatKV) bool {
	for _, condition := range f.Conditions {
		if !f.matchesCondition(row, condition) {
			return false
		}
	}
	return true
}

// matchesCondition checks if a row matches a single condition
func (f *Filter) matchesCondition(row flatten.FlatKV, condition Condition) bool {
	value, exists := row[condition.Path]

	// Handle missing values - only equal to empty string or null
	if !exists {
		switch condition.Operator {
		case OpEqual:
			return condition.Value == "" || condition.Value == "null"
		case OpNotEqual:
			return condition.Value != "" && condition.Value != "null"
		case OpNotContains, OpNotMatch:
			return true
		default:
			return false
		}
	}

	// Treat an explicit null like a missing key for regex match operators, so
	// "email": null and an absent email agree under =~ / !=~
	if value == nil && (condition.Operator == OpMatch || condition.Operator == OpNotMatch) {
		return condition.Operator == OpNotMatch
	}

	return f.compareValues(value, condition)
}

// compareValues compares a row value against a condition
func (f *Filter) compareValues(rowValue any, condition Condition) bool {
	// Convert row value to string for comparison
	rowStr := f.valueToString(rowValue)
	condStr := condition.Value

	switch condition.Operator {
	case OpEqual:
		return f.equalComparison(rowValue, condStr)
	case OpNotEqual:
		return !f.equalComparison(rowValue, condStr)
	case OpGreaterThan, OpGreaterThanEqual, OpLessThan, OpLessThanEqual:
		c, ok := f.numericComparison(rowValue, condStr)
		if !ok {
			// Non-numeric or NaN values never satisfy a numeric range check.
			return false
		}
		switch condition.Operator {
		case OpGreaterThan:
			return c > 0
		case OpGreaterThanEqual:
			return c >= 0
		case OpLessThan:
			return c < 0
		default:
			return c <= 0
		}
	case OpContains:
		return strings.Contains(rowStr, condStr)
	case OpNotContains:
		return !strings.Contains(rowStr, condStr)
	case OpMatch:
		return condition.regex != nil && condition.regex.MatchString(rowStr)
	case OpNotMatch:
		return condition.regex != nil && !condition.regex.MatchString(rowStr)
	default:
		return false
	}
}

// equalComparison performs type-aware equality comparison
func (f *Filter) equalComparison(rowValue any, condStr string) bool {
	// Handle null/nil values
	if rowValue == nil {
		return condStr == "null" || condStr == ""
	}

	// Handle boolean values
	if b, ok := rowValue.(bool); ok {
		if condBool, err := strconv.ParseBool(condStr); err == nil {
			return b == condBool
		}
		// Also allow string representation
		return (b && condStr == "true") || (!b && condStr == "false")
	}

	// Handle numeric values
	if f.isNumeric(rowValue) && f.isNumericString(condStr) {
		if c, ok := f.numericComparison(rowValue, condStr); ok {
			return c == 0
		}
		return false
	}

	// Default to string comparison
	return f.valueToString(rowValue) == condStr
}

// numericComparison compares numeric values, returns -1, 0, or 1. ok is false
// when the values are not comparable as numbers: the row value is not numeric,
// or either side is NaN. When the condition itself is not numeric, falls back
// to a string comparison of the stringified row value.
func (f *Filter) numericComparison(rowValue any, condStr string) (int, bool) {
	condNum, err := strconv.ParseFloat(condStr, 64)
	if err != nil {
		// If condition is not numeric, fall back to string comparison
		rowStr := f.valueToString(rowValue)
		if rowStr < condStr {
			return -1, true
		} else if rowStr > condStr {
			return 1, true
		}
		return 0, true
	}
	if math.IsNaN(condNum) {
		// NaN never compares equal to, above, or below any value
		return 0, false
	}

	// Exact integer comparison when both sides are integers, so 64-bit IDs
	// don't lose precision through float64.
	if c, ok := compareExactIntegers(rowValue, condStr); ok {
		return c, true
	}

	rowNum, ok := f.toFloat64(rowValue)
	if !ok {
		return 0, false
	}

	if rowNum < condNum {
		return -1, true
	} else if rowNum > condNum {
		return 1, true
	}
	return 0, true
}

// valueToString converts any value to its string representation
func (f *Filter) valueToString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// isNumeric checks if a value is numeric
func (f *Filter) isNumeric(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64:
		return true
	case float32, float64, json.Number:
		return true
	default:
		return false
	}
}

// isNumericString checks if a string represents a numeric value
func (f *Filter) isNumericString(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// toFloat64 converts numeric values to float64. ok is false when the value is
// not numeric or is NaN (NaN is never comparable).
// compareExactIntegers compares rowValue against condStr exactly when both
// are integers, avoiding float64 precision loss on 64-bit IDs. ok is false
// when either side is not an integer.
func compareExactIntegers(rowValue any, condStr string) (int, bool) {
	ri, rowIsInt := asInt64(rowValue)
	ru, rowIsUint := asUint64(rowValue)
	if !rowIsInt && !rowIsUint {
		return 0, false
	}
	if ci, err := strconv.ParseInt(condStr, 10, 64); err == nil {
		if rowIsInt {
			return compareInt64(ri, ci), true
		}
		if ci < 0 {
			return 1, true // row is unsigned, condition negative
		}
		return compareUint64(ru, uint64(ci)), true
	}
	if cu, err := strconv.ParseUint(condStr, 10, 64); err == nil {
		if rowIsUint {
			return compareUint64(ru, cu), true
		}
		if cu > math.MaxInt64 {
			return -1, true // row is signed, condition above int64 range
		}
		return compareInt64(ri, int64(cu)), true
	}
	return 0, false
}

func compareInt64(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func compareUint64(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// asInt64 converts integer-typed values (including integer json.Number) to
// int64; ok is false for floats, strings and out-of-range numbers.
func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case json.Number:
		if i, err := n.Int64(); err == nil {
			return i, true
		}
	}
	return 0, false
}

// asUint64 converts unsigned integer-typed values (including json.Number) to
// uint64; ok is false for signed values, floats and strings.
func asUint64(v any) (uint64, bool) {
	switch n := v.(type) {
	case uint:
		return uint64(n), true
	case uint8:
		return uint64(n), true
	case uint16:
		return uint64(n), true
	case uint32:
		return uint64(n), true
	case uint64:
		return n, true
	case json.Number:
		// json.Number has no Uint64 method; parse the literal instead
		if u, err := strconv.ParseUint(n.String(), 10, 64); err == nil {
			return u, true
		}
	}
	return 0, false
}

// toFloat64 converts numeric values to float64. ok is false when the value is
// not numeric or is NaN (NaN is never comparable).
func (f *Filter) toFloat64(value any) (float64, bool) {
	var n float64
	switch v := value.(type) {
	case int:
		n = float64(v)
	case int8:
		n = float64(v)
	case int16:
		n = float64(v)
	case int32:
		n = float64(v)
	case int64:
		n = float64(v)
	case uint:
		n = float64(v)
	case uint8:
		n = float64(v)
	case uint16:
		n = float64(v)
	case uint32:
		n = float64(v)
	case uint64:
		n = float64(v)
	case float32:
		n = float64(v)
	case float64:
		n = v
	case json.Number:
		parsed, err := v.Float64()
		if err != nil {
			return 0, false
		}
		n = parsed
	default:
		// Try to parse as string
		s := f.valueToString(value)
		if s == "" {
			return 0, false
		}
		parsed, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, false
		}
		n = parsed
	}
	if math.IsNaN(n) {
		return 0, false
	}
	return n, true
}
