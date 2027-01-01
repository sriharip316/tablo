package sort

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"

	"github.com/sriharip316/tablo/internal/flatten"
	"github.com/sriharip316/tablo/internal/num"
)

// Options contains configuration for sorting rows
type Options struct {
	Columns []string // Column names to sort by (with optional +/- prefix)
}

// SortColumn represents a column with its sort direction
type SortColumn struct {
	Name       string
	Descending bool
}

// Sorter handles sorting of flattened rows
type Sorter struct {
	columns []SortColumn
}

// New creates a new Sorter with the given options
func New(opts Options) *Sorter {
	columns := parseColumns(opts.Columns)
	return &Sorter{
		columns: columns,
	}
}

// parseColumns parses column specifications with optional +/- prefixes
func parseColumns(columnSpecs []string) []SortColumn {
	if len(columnSpecs) == 0 {
		return []SortColumn{}
	}

	var columns []SortColumn

	for _, spec := range columnSpecs {
		spec = strings.TrimSpace(spec)
		if spec == "" {
			continue
		}

		var column SortColumn

		// Check for explicit direction prefix
		if strings.HasPrefix(spec, "+") {
			column.Descending = false
			column.Name = spec[1:]
		} else if strings.HasPrefix(spec, "-") {
			column.Descending = true
			column.Name = spec[1:]
		} else {
			// No prefix defaults to ascending
			column.Descending = false
			column.Name = spec
		}

		columns = append(columns, column)
	}

	return columns
}

// Sort sorts the given rows by the configured columns
func (s *Sorter) Sort(rows []flatten.FlatKV) []flatten.FlatKV {
	if len(s.columns) == 0 || len(rows) <= 1 {
		return rows
	}

	// Create a copy to avoid modifying the original slice
	sorted := make([]flatten.FlatKV, len(rows))
	copy(sorted, rows)

	// Sort using Go's stable sort
	sort.SliceStable(sorted, func(i, j int) bool {
		return s.compare(sorted[i], sorted[j])
	})

	return sorted
}

// compare compares two rows based on the configured sort columns
func (s *Sorter) compare(a, b flatten.FlatKV) bool {
	for _, col := range s.columns {
		valA := a[col.Name]
		valB := b[col.Name]

		cmp := compareValues(valA, valB)
		if cmp != 0 {
			if col.Descending {
				return cmp > 0
			}
			return cmp < 0
		}
		// Values are equal, continue to next column
	}
	// All columns are equal
	return false
}

// Value kinds ranked so mixed-type columns sort deterministically:
// nil < number < string < bool.
const (
	kindNumber = iota + 1
	kindString
	kindBool
)

// valueKind classifies a non-nil value into its sort kind.
func valueKind(v any) int {
	switch v.(type) {
	case bool:
		return kindBool
	case float64, float32, int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64, json.Number:
		return kindNumber
	default:
		return kindString
	}
}

// compareValues compares two values and returns:
// -1 if a < b
//
//	0 if a == b
//	1 if a > b
func compareValues(a, b any) int {
	// Handle nil values - nil sorts before any other value
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}

	// Different kinds order by their kind rank; strings are never
	// re-interpreted as numbers or booleans here, which keeps the
	// comparator transitive under sort.SliceStable.
	kindA, kindB := valueKind(a), valueKind(b)
	if kindA != kindB {
		if kindA < kindB {
			return -1
		}
		return 1
	}

	// Same kind: compare within the kind
	switch kindA {
	case kindNumber:
		// Exact integer comparison avoids 64-bit precision loss
		if c, ok := compareIntegers(a, b); ok {
			return c
		}
		// Exact integer-vs-float comparison: float64 rounding would tie
		// integers above 2^53 that are actually distinct
		if c, ok := compareIntegerFloatExact(a, b); ok {
			return c
		}
		numA, okA := toNumber(a)
		numB, okB := toNumber(b)
		if okA && okB {
			if numA < numB {
				return -1
			} else if numA > numB {
				return 1
			}
			return 0
		}
	case kindBool:
		boolA, okA := toBool(a)
		boolB, okB := toBool(b)
		if okA && okB {
			if !boolA && boolB {
				return -1
			} else if boolA && !boolB {
				return 1
			}
			return 0
		}
	}

	// Strings, and non-convertible values within a kind
	strA := toString(a)
	strB := toString(b)

	if strA < strB {
		return -1
	} else if strA > strB {
		return 1
	}
	return 0
}

// compareIntegers compares two integer values exactly (64-bit safe), so
// distinct large IDs don't tie through float64 rounding. ok is false when
// either side is not an integer.
func compareIntegers(a, b any) (int, bool) {
	ai, aIsInt := num.AsInt64(a)
	au, aIsUint := num.AsUint64(a)
	bi, bIsInt := num.AsInt64(b)
	bu, bIsUint := num.AsUint64(b)
	if (!aIsInt && !aIsUint) || (!bIsInt && !bIsUint) {
		return 0, false
	}
	switch {
	case aIsInt && bIsInt:
		return cmp.Compare[int64](ai, bi), true
	case aIsUint && bIsUint:
		return cmp.Compare[uint64](au, bu), true
	case aIsInt && bIsUint:
		if bu > math.MaxInt64 {
			return -1, true
		}
		return cmp.Compare[int64](ai, int64(bu)), true
	default: // aIsUint && bIsInt
		if au > math.MaxInt64 {
			return 1, true
		}
		return cmp.Compare[int64](int64(au), bi), true
	}
}

// compareIntegerFloatExact compares an integer value against a float value
// exactly via big.Rat, so integers above 2^53 don't tie with nearby floats
// through float64 rounding. ok is false when the pair is not
// integer-vs-float or a side has no exact rational form (NaN, ±Inf,
// unrepresentable literals); those fall back to float comparison.
func compareIntegerFloatExact(a, b any) (int, bool) {
	rA, aIsInt := ratFromIntValue(a)
	rB, bIsInt := ratFromIntValue(b)
	if aIsInt == bIsInt {
		return 0, false // both integers (handled above) or both floats
	}
	var ratInt, ratFloat *big.Rat
	if aIsInt {
		ratInt, ratFloat = rA, ratFromFloatValue(b)
	} else {
		ratInt, ratFloat = rB, ratFromFloatValue(a)
	}
	if ratFloat == nil {
		return 0, false
	}
	c := ratInt.Cmp(ratFloat)
	if !aIsInt {
		c = -c // a is the float side; the comparison was int-vs-float
	}
	return c, true
}

// ratFromIntValue converts an integer-typed value to an exact big.Rat.
func ratFromIntValue(v any) (*big.Rat, bool) {
	if i, ok := num.AsInt64(v); ok {
		return new(big.Rat).SetInt64(i), true
	}
	if u, ok := num.AsUint64(v); ok {
		return new(big.Rat).SetUint64(u), true
	}
	return nil, false
}

// ratFromFloatValue converts a finite float value to its exact big.Rat, or
// nil when the value is not a float or has no rational form.
func ratFromFloatValue(v any) *big.Rat {
	var f float64
	switch n := v.(type) {
	case float64:
		f = n
	case float32:
		f = float64(n)
	case json.Number:
		parsed, err := n.Float64()
		if err != nil {
			return nil
		}
		f = parsed
	default:
		return nil
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return new(big.Rat).SetFloat64(f)
}

// toNumber attempts to convert a value to a float64. NaN is rejected because
// it compares unequal to every number, which would break sort transitivity.
func toNumber(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		if math.IsNaN(val) {
			return 0, false
		}
		return val, true
	case float32:
		f := float64(val)
		if math.IsNaN(f) {
			return 0, false
		}
		return f, true
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	case json.Number:
		if f, err := val.Float64(); err == nil && !math.IsNaN(f) {
			return f, true
		}
	}
	return 0, false
}

// toBool converts a boolean value; ok is false for anything else. Strings are
// never re-interpreted as booleans here, which keeps sorting transitive.
func toBool(v any) (bool, bool) {
	if b, ok := v.(bool); ok {
		return b, true
	}
	return false, false
}

// toString converts a value to a string for comparison
func toString(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case bool:
		if val {
			return "true"
		}
		return "false"
	default:
		return strings.ToLower(fmt.Sprintf("%v", val))
	}
}
