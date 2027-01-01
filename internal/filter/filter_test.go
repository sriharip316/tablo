package filter

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/sriharip316/tablo/internal/flatten"
)

func TestParseCondition(t *testing.T) {
	tests := []struct {
		name        string
		expr        string
		want        Condition
		wantErr     bool
		errContains string
	}{
		{
			name: "simple equality",
			expr: "name=John",
			want: Condition{Path: "name", Operator: OpEqual, Value: "John"},
		},
		{
			name: "not equal",
			expr: "status!=active",
			want: Condition{Path: "status", Operator: OpNotEqual, Value: "active"},
		},
		{
			name: "greater than",
			expr: "age>25",
			want: Condition{Path: "age", Operator: OpGreaterThan, Value: "25"},
		},
		{
			name: "greater than equal",
			expr: "score>=90",
			want: Condition{Path: "score", Operator: OpGreaterThanEqual, Value: "90"},
		},
		{
			name: "less than",
			expr: "price<100",
			want: Condition{Path: "price", Operator: OpLessThan, Value: "100"},
		},
		{
			name: "less than equal",
			expr: "count<=5",
			want: Condition{Path: "count", Operator: OpLessThanEqual, Value: "5"},
		},
		{
			name: "contains",
			expr: "description~error",
			want: Condition{Path: "description", Operator: OpContains, Value: "error"},
		},
		{
			name: "not contains",
			expr: "message!~warning",
			want: Condition{Path: "message", Operator: OpNotContains, Value: "warning"},
		},
		{
			name: "regex match",
			expr: "email=~.*@example\\.com",
			want: Condition{Path: "email", Operator: OpMatch, Value: ".*@example\\.com"},
		},
		{
			name: "regex not match",
			expr: "phone!=~\\d{3}-\\d{3}-\\d{4}",
			want: Condition{Path: "phone", Operator: OpNotMatch, Value: "\\d{3}-\\d{3}-\\d{4}"},
		},
		{
			name: "dotted path",
			expr: "user.profile.age>18",
			want: Condition{Path: "user.profile.age", Operator: OpGreaterThan, Value: "18"},
		},
		{
			name: "whitespace handling",
			expr: " name = John Doe ",
			want: Condition{Path: "name", Operator: OpEqual, Value: "John Doe"},
		},
		{
			name: "operator inside value",
			expr: "title=hello!=world",
			want: Condition{Path: "title", Operator: OpEqual, Value: "hello!=world"},
		},
		{
			name: "operator inside value with url",
			expr: "url=http://example.com?a>=b",
			want: Condition{Path: "url", Operator: OpEqual, Value: "http://example.com?a>=b"},
		},
		{
			name:        "empty expression",
			expr:        "",
			wantErr:     true,
			errContains: "empty filter expression",
		},
		{
			name:        "no operator",
			expr:        "nameJohn",
			wantErr:     true,
			errContains: "no valid operator found",
		},
		{
			name:        "invalid regex",
			expr:        "name=~[invalid",
			wantErr:     true,
			errContains: "invalid regex pattern",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCondition(tt.expr)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseCondition() expected error but got none")
					return
				}
				if tt.errContains != "" && !containsString(err.Error(), tt.errContains) {
					t.Errorf("ParseCondition() error = %v, want error containing %q", err, tt.errContains)
				}
				return
			}
			if err != nil {
				t.Errorf("ParseCondition() error = %v, want nil", err)
				return
			}
			if got.Path != tt.want.Path {
				t.Errorf("ParseCondition() Path = %v, want %v", got.Path, tt.want.Path)
			}
			if got.Operator != tt.want.Operator {
				t.Errorf("ParseCondition() Operator = %v, want %v", got.Operator, tt.want.Operator)
			}
			if got.Value != tt.want.Value {
				t.Errorf("ParseCondition() Value = %v, want %v", got.Value, tt.want.Value)
			}
			// Check regex compilation for match operators
			if (tt.want.Operator == OpMatch || tt.want.Operator == OpNotMatch) && got.regex == nil {
				t.Errorf("ParseCondition() regex should be compiled for match operators")
			}
		})
	}
}

func TestParseConditions(t *testing.T) {
	tests := []struct {
		name        string
		exprs       []string
		wantCount   int
		wantErr     bool
		errContains string
	}{
		{
			name:      "multiple conditions",
			exprs:     []string{"name=John", "age>25", "status!=inactive"},
			wantCount: 3,
		},
		{
			name:      "with empty strings",
			exprs:     []string{"name=John", "", "age>25", "   "},
			wantCount: 2,
		},
		{
			name:      "empty input",
			exprs:     []string{},
			wantCount: 0,
		},
		{
			name:        "invalid condition",
			exprs:       []string{"name=John", "invalid"},
			wantErr:     true,
			errContains: "no valid operator found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseConditions(tt.exprs)
			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseConditions() expected error but got none")
					return
				}
				if tt.errContains != "" && !containsString(err.Error(), tt.errContains) {
					t.Errorf("ParseConditions() error = %v, want error containing %q", err, tt.errContains)
				}
				return
			}
			if err != nil {
				t.Errorf("ParseConditions() error = %v, want nil", err)
				return
			}
			if len(got) != tt.wantCount {
				t.Errorf("ParseConditions() count = %v, want %v", len(got), tt.wantCount)
			}
		})
	}
}

func TestFilter_Apply(t *testing.T) {
	// Create test data
	rows := []flatten.FlatKV{
		{
			"name":   "John",
			"age":    30,
			"active": true,
			"score":  85.5,
		},
		{
			"name":   "Jane",
			"age":    25,
			"active": false,
			"score":  92.0,
		},
		{
			"name":   "Bob",
			"age":    35,
			"active": true,
			"score":  78.0,
		},
		{
			"name":   "Alice",
			"age":    28,
			"active": true,
			"score":  95.5,
		},
	}

	tests := []struct {
		name       string
		conditions []string
		wantCount  int
		wantNames  []string
	}{
		{
			name:       "no conditions",
			conditions: []string{},
			wantCount:  4,
			wantNames:  []string{"John", "Jane", "Bob", "Alice"},
		},
		{
			name:       "equality filter",
			conditions: []string{"name=John"},
			wantCount:  1,
			wantNames:  []string{"John"},
		},
		{
			name:       "numeric greater than",
			conditions: []string{"age>30"},
			wantCount:  1,
			wantNames:  []string{"Bob"},
		},
		{
			name:       "numeric greater than equal",
			conditions: []string{"age>=30"},
			wantCount:  2,
			wantNames:  []string{"John", "Bob"},
		},
		{
			name:       "boolean filter",
			conditions: []string{"active=true"},
			wantCount:  3,
			wantNames:  []string{"John", "Bob", "Alice"},
		},
		{
			name:       "multiple conditions (AND)",
			conditions: []string{"active=true", "age>=30"},
			wantCount:  2,
			wantNames:  []string{"John", "Bob"},
		},
		{
			name:       "float comparison",
			conditions: []string{"score>90"},
			wantCount:  2,
			wantNames:  []string{"Jane", "Alice"},
		},
		{
			name:       "not equal",
			conditions: []string{"name!=John"},
			wantCount:  3,
			wantNames:  []string{"Jane", "Bob", "Alice"},
		},
		{
			name:       "contains",
			conditions: []string{"name~o"},
			wantCount:  2,
			wantNames:  []string{"John", "Bob"},
		},
		{
			name:       "less than",
			conditions: []string{"age<30"},
			wantCount:  2,
			wantNames:  []string{"Jane", "Alice"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions, err := ParseConditions(tt.conditions)
			if err != nil {
				t.Fatalf("ParseConditions() error = %v", err)
			}

			filter := NewFilter(conditions)
			result := filter.Apply(rows)

			if len(result) != tt.wantCount {
				t.Errorf("Filter.Apply() count = %v, want %v", len(result), tt.wantCount)
			}

			// Check that the right rows are returned
			gotNames := make([]string, len(result))
			for i, row := range result {
				gotNames[i] = row["name"].(string)
			}

			if !slicesEqual(gotNames, tt.wantNames) {
				t.Errorf("Filter.Apply() names = %v, want %v", gotNames, tt.wantNames)
			}
		})
	}
}

func TestFilter_MissingFields(t *testing.T) {
	rows := []flatten.FlatKV{
		{
			"name": "John",
			"age":  30,
		},
		{
			"name": "Jane",
			// age missing
		},
	}

	tests := []struct {
		name      string
		condition string
		wantCount int
		wantNames []string
	}{
		{
			name:      "equal to missing field",
			condition: "age=",
			wantCount: 1,
			wantNames: []string{"Jane"},
		},
		{
			name:      "not equal to missing field",
			condition: "age!=",
			wantCount: 1,
			wantNames: []string{"John"},
		},
		{
			name:      "numeric comparison with missing field",
			condition: "age>25",
			wantCount: 1,
			wantNames: []string{"John"},
		},
		{
			name:      "not contains with missing field",
			condition: "age!~30",
			wantCount: 1,
			wantNames: []string{"Jane"},
		},
		{
			name:      "not match regex with missing field",
			condition: "age!=~\\d+",
			wantCount: 1,
			wantNames: []string{"Jane"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions, err := ParseConditions([]string{tt.condition})
			if err != nil {
				t.Fatalf("ParseConditions() error = %v", err)
			}

			filter := NewFilter(conditions)
			result := filter.Apply(rows)

			if len(result) != tt.wantCount {
				t.Errorf("Filter.Apply() count = %v, want %v", len(result), tt.wantCount)
			}

			gotNames := make([]string, len(result))
			for i, row := range result {
				gotNames[i] = row["name"].(string)
			}

			if !slicesEqual(gotNames, tt.wantNames) {
				t.Errorf("Filter.Apply() names = %v, want %v", gotNames, tt.wantNames)
			}
		})
	}
}

func TestFilter_RegexMatching(t *testing.T) {
	rows := []flatten.FlatKV{
		{
			"email": "john@example.com",
		},
		{
			"email": "jane@test.org",
		},
		{
			"email": "bob@example.net",
		},
	}

	tests := []struct {
		name      string
		condition string
		wantCount int
	}{
		{
			name:      "regex match",
			condition: "email=~.*@example\\.(com|net)",
			wantCount: 2,
		},
		{
			name:      "regex not match",
			condition: "email!=~.*@example\\.com",
			wantCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions, err := ParseConditions([]string{tt.condition})
			if err != nil {
				t.Fatalf("ParseConditions() error = %v", err)
			}

			filter := NewFilter(conditions)
			result := filter.Apply(rows)

			if len(result) != tt.wantCount {
				t.Errorf("Filter.Apply() count = %v, want %v", len(result), tt.wantCount)
			}
		})
	}
}

func TestOperator_String(t *testing.T) {
	tests := []struct {
		op   Operator
		want string
	}{
		{OpEqual, "="},
		{OpNotEqual, "!="},
		{OpGreaterThan, ">"},
		{OpGreaterThanEqual, ">="},
		{OpLessThan, "<"},
		{OpLessThanEqual, "<="},
		{OpContains, "~"},
		{OpNotContains, "!~"},
		{OpMatch, "=~"},
		{OpNotMatch, "!=~"},
		{Operator(999), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.op.String()
			if got != tt.want {
				t.Errorf("Operator.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFilter_Apply_Coverage(t *testing.T) {
	rows := []flatten.FlatKV{
		{
			"name":    "John",
			"age":     30,
			"score":   85.5,
			"active":  true,
			"data":    []any{1, "a"},
			"another": "a",
		},
		{
			"name":    "Jane",
			"age":     "25",
			"score":   "92.0",
			"active":  false,
			"data":    nil,
			"another": "b",
		},
		{
			"name":    "Bob",
			"age":     int8(35),
			"score":   float32(78.0),
			"active":  "true",
			"another": "c",
		},
		{
			"name":    "Alice",
			"age":     uint(28),
			"score":   int64(95),
			"active":  "false",
			"another": "d",
		},
		{
			"name":    "Zoe",
			"age":     uint(28),
			"score":   int64(95),
			"active":  true,
			"another": "d",
		},
	}

	tests := []struct {
		name       string
		conditions []string
		wantCount  int
	}{
		{
			name:       "less than with different types",
			conditions: []string{"age<30"},
			wantCount:  3,
		},
		{
			name:       "greater than with different types",
			conditions: []string{"score>90"},
			wantCount:  3,
		},
		{
			name:       "equal with different types",
			conditions: []string{"active=true"},
			wantCount:  3,
		},
		{
			name:       "not equal with different types",
			conditions: []string{"active!=true"},
			wantCount:  2,
		},
		{
			name:       "less than or equal",
			conditions: []string{"age<=30"},
			wantCount:  4,
		},
		{
			name:       "greater than or equal",
			conditions: []string{"score>=92"},
			wantCount:  3,
		},
		{
			name:       "not contains",
			conditions: []string{"name!~o"},
			wantCount:  2,
		},
		{
			name:       "unsupported operator",
			conditions: []string{"name%1"},
			wantCount:  0,
		},
		{
			name:       "numeric comparison with non-numeric string",
			conditions: []string{"age>a"},
			wantCount:  0,
		},
		{
			name:       "equal with nil",
			conditions: []string{"data="},
			wantCount:  4,
		},
		{
			name:       "not equal with nil",
			conditions: []string{"data!="},
			wantCount:  1,
		},
		{
			name:       "equal with non-string",
			conditions: []string{"data=[]"},
			wantCount:  0,
		},
		{
			name:       "numeric comparison with string",
			conditions: []string{"another>a"},
			wantCount:  4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conditions, err := ParseConditions(tt.conditions)
			if err != nil {
				// For unsupported operator test, we expect an error
				if tt.name == "unsupported operator" {
					return
				}
				t.Fatalf("ParseConditions() error = %v", err)
			}

			filter := NewFilter(conditions)
			result := filter.Apply(rows)

			if len(result) != tt.wantCount {
				t.Errorf("Filter.Apply() count = %v, want %v", len(result), tt.wantCount)
			}
		})
	}
}

func TestFilter_Apply_JSONNumber(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "Item1", "val": json.Number("42")},
		{"name": "Item2", "val": json.Number("100.5")},
		{"name": "Item3", "val": json.Number("3.14")},
	}

	tests := []struct {
		name      string
		condition string
		wantNames []string
	}{
		{
			name:      "equality with float representation",
			condition: "val=42.0",
			wantNames: []string{"Item1"},
		},
		{
			name:      "greater than comparison",
			condition: "val>40",
			wantNames: []string{"Item1", "Item2"},
		},
		{
			name:      "less than comparison",
			condition: "val<10",
			wantNames: []string{"Item3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conds, err := ParseConditions([]string{tt.condition})
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			flt := NewFilter(conds)
			res := flt.Apply(rows)
			var gotNames []string
			for _, r := range res {
				gotNames = append(gotNames, r["name"].(string))
			}
			if !slicesEqual(gotNames, tt.wantNames) {
				t.Errorf("got %v, want %v", gotNames, tt.wantNames)
			}
		})
	}
}

// Helper functions
func containsString(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr) >= 0
}

func findSubstring(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Regression: non-numeric row values and NaN must not match numeric filters.
func TestFilter_NonNumericAndNaNNotComparable(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "text", "score": "N/A"},
		{"name": "empty", "score": ""},
		{"name": "null", "score": nil},
		{"name": "nan", "score": math.NaN()},
		{"name": "zero", "score": 0.0},
	}

	tests := []struct {
		name      string
		condition string
		wantNames []string
	}{
		{
			name:      "less than excludes non-numeric and NaN",
			condition: "score<10",
			wantNames: []string{"zero"},
		},
		{
			name:      "NaN equality matches nothing",
			condition: "score=NaN",
			wantNames: []string{},
		},
		{
			name:      "NaN less-than-equal matches nothing",
			condition: "score<=NaN",
			wantNames: []string{},
		},
		{
			name:      "NaN greater-than-equal matches nothing",
			condition: "score>=NaN",
			wantNames: []string{},
		},
		{
			name:      "NaN greater-than matches nothing",
			condition: "score>NaN",
			wantNames: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conds, err := ParseConditions([]string{tt.condition})
			if err != nil {
				t.Fatalf("unexpected parse error: %v", err)
			}
			flt := NewFilter(conds)
			res := flt.Apply(rows)
			var gotNames []string
			for _, r := range res {
				gotNames = append(gotNames, r["name"].(string))
			}
			if !slicesEqual(gotNames, tt.wantNames) {
				t.Errorf("got %v, want %v", gotNames, tt.wantNames)
			}
		})
	}
}

// Regression: string values that parse as numbers still compare numerically.
func TestFilter_NumericStringRowValuesStillCompare(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "low", "score": "5"},
		{"name": "high", "score": "20"},
	}

	conds, err := ParseConditions([]string{"score<10"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res := NewFilter(conds).Apply(rows)
	var gotNames []string
	for _, r := range res {
		gotNames = append(gotNames, r["name"].(string))
	}
	if want := []string{"low"}; !slicesEqual(gotNames, want) {
		t.Errorf("got %v, want %v", gotNames, want)
	}
}

// Regression: 64-bit integers must compare exactly in numeric equality
// instead of tying through float64 rounding.
func TestFilter_ExactInt64Equality(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "a", "id": json.Number("9007199254740993")},
		{"name": "b", "id": json.Number("9007199254740992")},
	}

	conds, err := ParseConditions([]string{"id=9007199254740993"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res := NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "a" {
		t.Fatalf("expected only row a to match, got %d rows", len(res))
	}

	conds, err = ParseConditions([]string{"id=9007199254740992"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "b" {
		t.Fatalf("expected only row b to match, got %d rows", len(res))
	}
}

// Regression: explicit null and a missing key must agree under =~ / !=~.
func TestFilter_NullAndMissingAgreeOnRegexOps(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "absent", "other": 1},    // email missing entirely
		{"name": "present", "email": nil}, // email explicitly null
		{"name": "real", "email": "x@example.com"},
	}

	conds, err := ParseConditions([]string{"email!=~.*"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res := NewFilter(conds).Apply(rows)
	var names []string
	for _, r := range res {
		names = append(names, r["name"].(string))
	}
	if want := []string{"absent", "present"}; !slicesEqual(names, want) {
		t.Errorf("!=~ matched %v, want %v", names, want)
	}

	conds, err = ParseConditions([]string{"email=~.*"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(rows)
	names = nil
	for _, r := range res {
		names = append(names, r["name"].(string))
	}
	if want := []string{"real"}; !slicesEqual(names, want) {
		t.Errorf("=~ matched %v, want %v", names, want)
	}
}

// Regression: uint64 values above MaxInt64 must compare correctly against
// negative and in-range int64 values (exact cross-sign path).
func TestFilter_CrossSignInt64Uint64(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "negative", "v": json.Number("-5")},
		{"name": "maxint", "v": json.Number("9223372036854775807")},
		{"name": "above-maxint", "v": json.Number("9223372036854775808")},
	}

	// above-maxint is strictly greater than every int64 value
	conds, err := ParseConditions([]string{"v>9223372036854775807"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res := NewFilter(conds).Apply(rows)
	var names []string
	for _, r := range res {
		names = append(names, r["name"].(string))
	}
	if want := []string{"above-maxint"}; !slicesEqual(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}

	// negative matches nothing above 0
	conds, err = ParseConditions([]string{"v>0"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(rows)
	names = nil
	for _, r := range res {
		names = append(names, r["name"].(string))
	}
	if want := []string{"maxint", "above-maxint"}; !slicesEqual(names, want) {
		t.Errorf("got %v, want %v", names, want)
	}

	// equality distinguishes MaxInt64 from 2^63
	conds, err = ParseConditions([]string{"v=9223372036854775808"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "above-maxint" {
		t.Fatalf("expected only above-maxint to match, got %v", res)
	}
}

// Regression: filter values that overflow float64 (±Inf via ErrRange) must
// compare numerically instead of falling back to string order.
func TestFilter_OverflowThreshold(t *testing.T) {
	// Note: thresholds that overflow float64 parse to ±Inf, so row values
	// that also overflow (e.g. 1e400) equal them under IEEE semantics and
	// cannot strictly exceed the threshold; this test pins the audited bug.
	rows := []flatten.FlatKV{
		{"name": "five", "score": json.Number("5")},
	}

	// 5 > 1e309 is false numerically (was true via string order before)
	conds, err := ParseConditions([]string{"score>1e309"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if res := NewFilter(conds).Apply(rows); len(res) != 0 {
		t.Errorf("expected no matches for 5 > +Inf, got %v", res)
	}

	// 5 <= +Inf still matches numerically
	conds, err = ParseConditions([]string{"score<=1e309"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res := NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "five" {
		t.Errorf("expected five to match <= +Inf, got %v", res)
	}

	// 5 > -Inf matches
	conds, err = ParseConditions([]string{"score>-1e309"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "five" {
		t.Errorf("expected five to match > -Inf, got %v", res)
	}
}

func TestFilter_OverflowEquality(t *testing.T) {
	rows := []flatten.FlatKV{
		{"name": "big", "score": json.Number("1e309")},
		{"name": "five", "score": json.Number("5")},
	}

	// An overflowing row value and an overflowing threshold are both +Inf,
	// so "=" must agree with ">=" (the big row was missed via string
	// comparison before the fix).
	conds, err := ParseConditions([]string{"score=1e310"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res := NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "big" {
		t.Errorf("expected only big to match score=+Inf, got %v", res)
	}

	// != is the exact negation of =
	conds, err = ParseConditions([]string{"score!=1e310"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(rows)
	if len(res) != 1 || res[0]["name"] != "five" {
		t.Errorf("expected only five to match score!=+Inf, got %v", res)
	}

	// Underflowing literals (below the smallest subnormal) parse to 0 with
	// no error, so an underflow threshold equals zero on both sides.
	zeroRows := []flatten.FlatKV{{"name": "zero", "score": json.Number("0")}}
	conds, err = ParseConditions([]string{"score=1e-400"})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	res = NewFilter(conds).Apply(zeroRows)
	if len(res) != 1 || res[0]["name"] != "zero" {
		t.Errorf("expected zero to match underflowing threshold, got %v", res)
	}
}
