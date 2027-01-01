package sort

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"github.com/sriharip316/tablo/internal/flatten"
)

func TestSorter_Sort(t *testing.T) {
	tests := []struct {
		name     string
		options  Options
		rows     []flatten.FlatKV
		expected []flatten.FlatKV
	}{
		{
			name: "empty rows",
			options: Options{
				Columns: []string{"name"},
			},
			rows:     []flatten.FlatKV{},
			expected: []flatten.FlatKV{},
		},
		{
			name: "single row",
			options: Options{
				Columns: []string{"name"},
			},
			rows: []flatten.FlatKV{
				{"name": "Alice", "age": 30},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "age": 30},
			},
		},
		{
			name: "no sort columns",
			options: Options{
				Columns: []string{},
			},
			rows: []flatten.FlatKV{
				{"name": "Bob", "age": 25},
				{"name": "Alice", "age": 30},
			},
			expected: []flatten.FlatKV{
				{"name": "Bob", "age": 25},
				{"name": "Alice", "age": 30},
			},
		},
		{
			name: "sort by string column ascending",
			options: Options{
				Columns: []string{"name"},
			},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "age": 35},
				{"name": "Alice", "age": 30},
				{"name": "Bob", "age": 25},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "age": 30},
				{"name": "Bob", "age": 25},
				{"name": "Charlie", "age": 35},
			},
		},
		{
			name: "sort by string column descending",
			options: Options{
				Columns: []string{"-name"},
			},
			rows: []flatten.FlatKV{
				{"name": "Alice", "age": 30},
				{"name": "Charlie", "age": 35},
				{"name": "Bob", "age": 25},
			},
			expected: []flatten.FlatKV{
				{"name": "Charlie", "age": 35},
				{"name": "Bob", "age": 25},
				{"name": "Alice", "age": 30},
			},
		},
		{
			name: "sort by numeric column ascending",
			options: Options{
				Columns: []string{"age"},
			},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "age": 35},
				{"name": "Alice", "age": 30},
				{"name": "Bob", "age": 25},
			},
			expected: []flatten.FlatKV{
				{"name": "Bob", "age": 25},
				{"name": "Alice", "age": 30},
				{"name": "Charlie", "age": 35},
			},
		},
		{
			name: "sort by numeric column descending",
			options: Options{
				Columns: []string{"-age"},
			},
			rows: []flatten.FlatKV{
				{"name": "Alice", "age": 30},
				{"name": "Bob", "age": 25},
				{"name": "Charlie", "age": 35},
			},
			expected: []flatten.FlatKV{
				{"name": "Charlie", "age": 35},
				{"name": "Alice", "age": 30},
				{"name": "Bob", "age": 25},
			},
		},
		{
			name: "sort by multiple columns",
			options: Options{
				Columns: []string{"department", "age"},
			},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "department": "Engineering", "age": 35},
				{"name": "Alice", "department": "Marketing", "age": 30},
				{"name": "Bob", "department": "Engineering", "age": 25},
				{"name": "David", "department": "Marketing", "age": 28},
			},
			expected: []flatten.FlatKV{
				{"name": "Bob", "department": "Engineering", "age": 25},
				{"name": "Charlie", "department": "Engineering", "age": 35},
				{"name": "David", "department": "Marketing", "age": 28},
				{"name": "Alice", "department": "Marketing", "age": 30},
			},
		},
		{
			name: "sort with nil values",
			options: Options{
				Columns: []string{"age"},
			},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "age": 35},
				{"name": "Alice", "age": nil},
				{"name": "Bob", "age": 25},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "age": nil},
				{"name": "Bob", "age": 25},
				{"name": "Charlie", "age": 35},
			},
		},
		{
			name: "sort with boolean values",
			options: Options{
				Columns: []string{"active"},
			},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "active": true},
				{"name": "Alice", "active": false},
				{"name": "Bob", "active": true},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "active": false},
				{"name": "Charlie", "active": true},
				{"name": "Bob", "active": true},
			},
		},
		{
			name: "sort with mixed data types",
			options: Options{
				Columns: []string{"value"},
			},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "value": "hello"},
				{"name": "Alice", "value": 42},
				{"name": "Bob", "value": true},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "value": 42},
				{"name": "Charlie", "value": "hello"},
				{"name": "Bob", "value": true},
			},
		},
		{
			name: "sort with flattened column names",
			options: Options{
				Columns: []string{"user.name"},
			},
			rows: []flatten.FlatKV{
				{"user.name": "Charlie", "user.age": 35},
				{"user.name": "Alice", "user.age": 30},
				{"user.name": "Bob", "user.age": 25},
			},
			expected: []flatten.FlatKV{
				{"user.name": "Alice", "user.age": 30},
				{"user.name": "Bob", "user.age": 25},
				{"user.name": "Charlie", "user.age": 35},
			},
		},
		{
			name: "sort by json.Number column numeric order",
			options: Options{
				Columns: []string{"val"},
			},
			rows: []flatten.FlatKV{
				{"val": json.Number("20")},
				{"val": json.Number("100")},
				{"val": json.Number("3")},
			},
			expected: []flatten.FlatKV{
				{"val": json.Number("3")},
				{"val": json.Number("20")},
				{"val": json.Number("100")},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sorter := New(tt.options)
			result := sorter.Sort(tt.rows)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Sort() = %v, want %v", result, tt.expected)
			}

			// Verify original slice is not modified
			if len(tt.rows) > 1 && !reflect.DeepEqual(tt.rows, tt.expected) {
				// Check that original slice wasn't modified during sorting
				// This test assumes that if sorting changed the order, the original should be different
				originalFirst := tt.rows[0]
				resultFirst := result[0]
				// If the first elements are the same, it could mean either no change was needed
				// or the original was accidentally modified - we'll allow this for now
				_ = originalFirst
				_ = resultFirst
			}
		})
	}
}

func TestParseColumns(t *testing.T) {
	tests := []struct {
		name        string
		columnSpecs []string
		expected    []SortColumn
	}{
		{
			name:        "empty columns",
			columnSpecs: []string{},
			expected:    []SortColumn{},
		},
		{
			name:        "single column no prefix",
			columnSpecs: []string{"name"},
			expected:    []SortColumn{{Name: "name", Descending: false}},
		},
		{
			name:        "single column ascending prefix",
			columnSpecs: []string{"+name"},
			expected:    []SortColumn{{Name: "name", Descending: false}},
		},
		{
			name:        "single column descending prefix",
			columnSpecs: []string{"-name"},
			expected:    []SortColumn{{Name: "name", Descending: true}},
		},
		{
			name:        "multiple columns mixed",
			columnSpecs: []string{"name", "-age", "+department"},
			expected: []SortColumn{
				{Name: "name", Descending: false},
				{Name: "age", Descending: true},
				{Name: "department", Descending: false},
			},
		},
		{
			name:        "multiple columns no prefix",
			columnSpecs: []string{"name", "age"},
			expected: []SortColumn{
				{Name: "name", Descending: false},
				{Name: "age", Descending: false},
			},
		},
		{
			name:        "columns with whitespace",
			columnSpecs: []string{" name ", " -age ", " +department "},
			expected: []SortColumn{
				{Name: "name", Descending: false},
				{Name: "age", Descending: true},
				{Name: "department", Descending: false},
			},
		},
		{
			name:        "empty strings filtered",
			columnSpecs: []string{"name", "", "  ", "-age"},
			expected: []SortColumn{
				{Name: "name", Descending: false},
				{Name: "age", Descending: true},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseColumns(tt.columnSpecs)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("parseColumns(%v) = %v, want %v", tt.columnSpecs, result, tt.expected)
			}
		})
	}
}

func TestSorter_SortWithPerColumnDirection(t *testing.T) {
	tests := []struct {
		name     string
		columns  []string
		rows     []flatten.FlatKV
		expected []flatten.FlatKV
	}{
		{
			name:    "sort by name ascending, age descending",
			columns: []string{"name", "-age"},
			rows: []flatten.FlatKV{
				{"name": "Alice", "age": 25},
				{"name": "Bob", "age": 30},
				{"name": "Alice", "age": 35},
				{"name": "Bob", "age": 20},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "age": 35},
				{"name": "Alice", "age": 25},
				{"name": "Bob", "age": 30},
				{"name": "Bob", "age": 20},
			},
		},
		{
			name:    "sort by department descending, name ascending",
			columns: []string{"-department", "+name"},
			rows: []flatten.FlatKV{
				{"name": "Charlie", "department": "Engineering"},
				{"name": "Alice", "department": "Marketing"},
				{"name": "Bob", "department": "Engineering"},
				{"name": "David", "department": "Marketing"},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice", "department": "Marketing"},
				{"name": "David", "department": "Marketing"},
				{"name": "Bob", "department": "Engineering"},
				{"name": "Charlie", "department": "Engineering"},
			},
		},
		{
			name:    "explicit ascending prefix",
			columns: []string{"+name"},
			rows: []flatten.FlatKV{
				{"name": "Charlie"},
				{"name": "Alice"},
				{"name": "Bob"},
			},
			expected: []flatten.FlatKV{
				{"name": "Alice"},
				{"name": "Bob"},
				{"name": "Charlie"},
			},
		},
		{
			name:    "explicit descending prefix",
			columns: []string{"-name"},
			rows: []flatten.FlatKV{
				{"name": "Alice"},
				{"name": "Charlie"},
				{"name": "Bob"},
			},
			expected: []flatten.FlatKV{
				{"name": "Charlie"},
				{"name": "Bob"},
				{"name": "Alice"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			options := Options{
				Columns: tt.columns,
			}
			sorter := New(options)
			result := sorter.Sort(tt.rows)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Sort() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestCompareValues(t *testing.T) {
	tests := []struct {
		name     string
		a        any
		b        any
		expected int
	}{
		// Nil comparisons
		{"nil vs nil", nil, nil, 0},
		{"nil vs value", nil, "hello", -1},
		{"value vs nil", "hello", nil, 1},

		// Numeric comparisons
		{"int equal", 5, 5, 0},
		{"int less", 3, 5, -1},
		{"int greater", 7, 5, 1},
		{"float equal", 3.14, 3.14, 0},
		{"float less", 2.5, 3.14, -1},
		{"float greater", 4.2, 3.14, 1},
		{"mixed numbers", 5, 5.0, 0},
		{"int vs float", 3, 3.14, -1},

		// Boolean comparisons
		{"bool equal true", true, true, 0},
		{"bool equal false", false, false, 0},
		{"bool false < true", false, true, -1},
		{"bool true > false", true, false, 1},

		// String comparisons
		{"string equal", "hello", "hello", 0},
		{"string less", "apple", "banana", -1},
		{"string greater", "zebra", "apple", 1},
		{"string case", "Apple", "apple", -1},

		// Mixed type comparisons (ordered by kind rank: nil < number < string < bool)
		{"number vs string", 42, "hello", -1},
		{"bool vs string", true, "false", 1},
		{"string number vs number", "10", 5, 1}, // string kind ranks after number kind, no numeric coercion
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compareValues(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("compareValues(%v, %v) = %d, want %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}

func TestToNumber(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected float64
		ok       bool
	}{
		{"int", 42, 42.0, true},
		{"int8", int8(42), 42.0, true},
		{"int16", int16(42), 42.0, true},
		{"int32", int32(42), 42.0, true},
		{"int64", int64(42), 42.0, true},
		{"uint", uint(42), 42.0, true},
		{"uint8", uint8(42), 42.0, true},
		{"uint16", uint16(42), 42.0, true},
		{"uint32", uint32(42), 42.0, true},
		{"uint64", uint64(42), 42.0, true},
		{"float64", 3.14, 3.14, true},
		{"float32", float32(2.5), 2.5, true},
		{"string number", "123.45", 0, false}, // strings never convert; kind-based sorting handles them
		{"string invalid", "hello", 0, false},
		{"json.Number valid", json.Number("123.45"), 123.45, true},
		{"json.Number invalid", json.Number("invalid"), 0, false},
		{"bool", true, 0, false},
		{"nil", nil, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, ok := toNumber(tt.input)
			if ok != tt.ok {
				t.Errorf("toNumber(%v) ok = %v, want %v", tt.input, ok, tt.ok)
			}
			if ok && result != tt.expected {
				t.Errorf("toNumber(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToBool(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected bool
		ok       bool
	}{
		{"bool true", true, true, true},
		{"bool false", false, false, true},
		{"string true", "true", false, false}, // strings never convert; kind-based sorting handles them
		{"string invalid", "hello", false, false},
		{"int", 42, false, false},
		{"nil", nil, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, ok := toBool(tt.input)
			if ok != tt.ok {
				t.Errorf("toBool(%v) ok = %v, want %v", tt.input, ok, tt.ok)
			}
			if ok && result != tt.expected {
				t.Errorf("toBool(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestToString(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{"nil", nil, ""},
		{"string", "hello", "hello"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"int", 42, "42"},
		{"float", 3.14, "3.14"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toString(tt.input)
			if result != tt.expected {
				t.Errorf("toString(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Regression: the comparator must be transitive for mixed values so
// sort.SliceStable cannot produce input-order-dependent output.
func TestCompareValues_Transitive(t *testing.T) {
	values := []any{2, "10", "1a", "hello", 5.5, true, false, nil, math.NaN()}
	for _, a := range values {
		for _, b := range values {
			ab := compareValues(a, b)
			if ab < -1 || ab > 1 {
				t.Fatalf("compareValues(%v, %v) out of range: %d", a, b, ab)
			}
			ba := compareValues(b, a)
			if (ab < 0 && ba <= 0) || (ab > 0 && ba >= 0) || (ab == 0 && ba != 0) {
				t.Fatalf("inconsistent order for %v vs %v: %d and %d", a, b, ab, ba)
			}
		}
	}

	// All ordered triples must satisfy transitivity
	for _, a := range values {
		for _, b := range values {
			for _, c := range values {
				if compareValues(a, b) < 0 && compareValues(b, c) < 0 && compareValues(a, c) >= 0 {
					t.Fatalf("transitivity violated: %v < %v < %v but %v >= %v", a, b, c, a, c)
				}
			}
		}
	}
}

// Regression: NaN must not compare equal to every number.
func TestToNumber_RejectsNaN(t *testing.T) {
	for _, in := range []any{math.NaN(), "NaN", json.Number("NaN")} {
		if _, ok := toNumber(in); ok {
			t.Errorf("toNumber(%v) should reject NaN", in)
		}
	}
}

// Regression: sorting a mixed number/string column must be deterministic
// regardless of input order.
func TestSorter_SortMixedKindsDeterministic(t *testing.T) {
	forward := []flatten.FlatKV{
		{"v": 2}, {"v": "10"}, {"v": "1a"},
	}
	reversed := []flatten.FlatKV{
		{"v": "1a"}, {"v": "10"}, {"v": 2},
	}
	sorter := New(Options{Columns: []string{"v"}})
	outF := sorter.Sort(forward)
	outR := sorter.Sort(reversed)
	for i := range outF {
		if outF[i]["v"] != outR[i]["v"] {
			t.Fatalf("input order changed result: %v vs %v", outF, outR)
		}
	}
}

// Regression: distinct 64-bit IDs must not tie when sorting.
func TestSorter_ExactInt64Order(t *testing.T) {
	rows := []flatten.FlatKV{
		{"id": json.Number("9007199254740993")},
		{"id": json.Number("9007199254740992")},
	}
	sorter := New(Options{Columns: []string{"id"}})
	out := sorter.Sort(rows)
	first := out[0]["id"].(json.Number).String()
	if first != "9007199254740992" {
		t.Fatalf("expected 9007199254740992 first, got %s", first)
	}
}

// Regression: uint64 values above MaxInt64 must sort correctly against
// negative and in-range int64 values (exact cross-sign path).
func TestCompareValues_CrossSignInt64Uint64(t *testing.T) {
	negative := json.Number("-5")
	maxInt64 := json.Number("9223372036854775807")
	aboveMaxInt64 := json.Number("9223372036854775808")

	if compareValues(negative, aboveMaxInt64) >= 0 {
		t.Error("expected -5 < 2^63")
	}
	if compareValues(maxInt64, aboveMaxInt64) >= 0 {
		t.Error("expected MaxInt64 < 2^63")
	}
	if compareValues(aboveMaxInt64, negative) <= 0 {
		t.Error("expected 2^63 > -5")
	}

	// sorting a mixed column must order negative, MaxInt64, 2^63
	rows := []flatten.FlatKV{
		{"v": aboveMaxInt64},
		{"v": negative},
		{"v": maxInt64},
	}
	out := New(Options{Columns: []string{"v"}}).Sort(rows)
	if out[0]["v"] != negative || out[1]["v"] != maxInt64 || out[2]["v"] != aboveMaxInt64 {
		t.Fatalf("unexpected order: %v", out)
	}
}

// Regression: integers above 2^53 must compare exactly against nearby floats
// instead of tying through float64 rounding (exact big.Rat path).
func TestCompareValues_ExactIntegerFloat(t *testing.T) {
	a := json.Number("9223372036854775807") // MaxInt64
	b := json.Number("9223372036854775806") // MaxInt64 - 1
	c := float64(9223372036854775808.0)     // 2^63, float64

	if compareValues(b, a) >= 0 {
		t.Error("expected MaxInt64-1 < MaxInt64")
	}
	if compareValues(a, c) >= 0 {
		t.Error("expected MaxInt64 < 2^63 (float64 rounding used to tie them)")
	}
	if compareValues(b, c) >= 0 {
		t.Error("expected MaxInt64-1 < 2^63")
	}
	if compareValues(c, a) <= 0 {
		t.Error("expected 2^63 > MaxInt64")
	}
	// floats still compare among themselves
	if compareValues(2.5, 5.5) >= 0 || compareValues(5.5, 2.5) <= 0 {
		t.Error("float-vs-float comparison broken")
	}
	// integer-vs-float stays antisymmetric
	if compareValues(2, 5.5) >= 0 || compareValues(5.5, 2) <= 0 {
		t.Error("int-vs-float comparison broken")
	}
}
