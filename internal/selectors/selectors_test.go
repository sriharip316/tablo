package selectors

import (
	"testing"

	"github.com/sriharip316/tablo/internal/flatten"
)

func TestCompileAndMatch(t *testing.T) {
	exprs, err := CompileMany([]string{"a.*.c", "x"})
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{"a.1.c", "a.2.d", "x"}
	res := ApplyToKeys(keys, exprs, nil)
	if len(res) != 2 || res[0] != "a.1.c" || res[1] != "x" {
		t.Fatalf("unexpected %v", res)
	}
}

func TestApplyToKeys_IncludeExcludeOrder(t *testing.T) {
	keys := []string{"a", "b.c", "b.d", "x"}
	inc, _ := CompileMany([]string{"b.*", "x"})
	exc, _ := CompileMany([]string{"b.d"})
	out := ApplyToKeys(keys, inc, exc)
	if len(out) != 2 || out[0] != "b.c" || out[1] != "x" {
		t.Fatalf("unexpected: %v", out)
	}
}

func TestMissingExpressions(t *testing.T) {
	keys := []string{"a.b", "c.d"}
	inc, _ := CompileMany([]string{"a.*", "x"})
	miss := MissingExpressions(keys, inc)
	if len(miss) != 1 || miss[0] != "x" {
		t.Fatalf("missing: %v", miss)
	}
}

func TestGlobToRegex(t *testing.T) {
	re := globToRegex("a.*.c")
	if re != "a\\..*\\.c" {
		t.Fatalf("got %q", re)
	}
}

func TestCompileMany_GlobWithMetachars(t *testing.T) {
	cases := []string{"[abc]*", "a?b", "plain", "items[0*", "val+*", "count(total)*"}
	exprs, err := CompileMany(cases)
	if err != nil {
		t.Fatalf("expected all glob patterns to compile safely, got err=%v", err)
	}

	keys := []string{"items[01", "val+1", "count(total)2", "other"}
	out := ApplyToKeys(keys, exprs, nil)
	if len(out) != 3 {
		t.Fatalf("expected 3 matched keys, got %v", out)
	}
}

func TestHeadersUnionOrder(t *testing.T) {
	rows := []flatten.FlatKV{
		{"a": 1, "b": 2},
		{"b": 3, "c": 4},
		{"a": 5, "d": 6, "c": 7},
	}
	got := HeadersUnion(rows)
	// expected order: a (from row1), b (row1), c (row2), d (row3)
	exp := []string{"a", "b", "c", "d"}
	if len(got) != len(exp) {
		t.Fatalf("len mismatch got=%v exp=%v", got, exp)
	}
	for i, k := range exp {
		if got[i] != k {
			t.Fatalf("order mismatch got=%v exp=%v", got, exp)
		}
	}
}

func TestHeadersUnionEmpty(t *testing.T) {
	if got := HeadersUnion([]flatten.FlatKV{}); len(got) != 0 {
		t.Fatalf("expected empty got=%v", got)
	}
}

func TestApplyToKeys_ExcludeOnly(t *testing.T) {
	keys := []string{"a", "b.c", "b.d", "c.e"}
	exc, err := CompileMany([]string{"b.*"})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	out := ApplyToKeys(keys, nil, exc)
	// expect a, c.e (order preserved)
	if len(out) != 2 || out[0] != "a" || out[1] != "c.e" {
		t.Fatalf("unexpected exclude-only result: %v", out)
	}
}

func TestApplyToKeys_NoFilters(t *testing.T) {
	keys := []string{"x", "y"}
	out := ApplyToKeys(keys, nil, nil)
	if len(out) != 2 || out[0] != "x" || out[1] != "y" {
		t.Fatalf("unexpected passthrough: %v", out)
	}
}

// Regression: empty segments from stray dots ("a..b", ".a", "a.") must match
// only empty key segments, not act as wildcards.
func TestApplyToKeys_EmptySegmentsNotWildcard(t *testing.T) {
	expr, err := CompileMany([]string{"a..b"})
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	if got := ApplyToKeys([]string{"a.secret.b", "a.b"}, expr, nil); len(got) != 0 {
		t.Fatalf("a..b must not match a.secret.b or a.b, got %v", got)
	}
	if got := ApplyToKeys([]string{"a..b"}, expr, nil); len(got) != 1 {
		t.Fatalf("a..b must match the literal key a..b, got %v", got)
	}

	exprDot, err := CompileMany([]string{".a"})
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	if got := ApplyToKeys([]string{"secret.a", "a"}, exprDot, nil); len(got) != 0 {
		t.Fatalf(".a must not match secret.a or bare a, got %v", got)
	}
	if got := ApplyToKeys([]string{".a"}, exprDot, nil); len(got) != 1 {
		t.Fatalf(".a must match the literal key .a, got %v", got)
	}
}

// Regression: ApplyToKeys honors the literal-empty fix end to end.
func TestApplyToKeys_StrayDotNotWildcard(t *testing.T) {
	inc, err := CompileMany([]string{"a..b"})
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	got := ApplyToKeys([]string{"a.secret.b", "a.b", "x"}, inc, nil)
	if len(got) != 0 {
		t.Fatalf("expected no matches for a..b, got %v", got)
	}
}

// Regression: include-expr ordering must survive the split-once optimization,
// and exclude still wins over include.
func TestApplyToKeys_ExprOrderAndExclude(t *testing.T) {
	inc, err := CompileMany([]string{"b.*", "a"})
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	exc, err := CompileMany([]string{"b.secret"})
	if err != nil {
		t.Fatalf("unexpected compile error: %v", err)
	}
	keys := []string{"a", "b.name", "b.secret", "c"}
	got := ApplyToKeys(keys, inc, exc)
	want := []string{"b.name", "a"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
