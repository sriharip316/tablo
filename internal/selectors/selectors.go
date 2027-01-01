package selectors

import (
	"regexp"
	"strings"
	"sync"

	"github.com/sriharip316/tablo/internal/flatten"
)

type Expr struct {
	Raw   string
	parts []segment
}

var (
	regexCache sync.Map // map[string]*regexp.Regexp
)

type segment struct {
	pattern *regexp.Regexp // supports * and ? translated
	literal string         // fast-path for exact
}

func CompileMany(exprs []string) ([]Expr, error) {
	out := make([]Expr, 0, len(exprs))
	for _, e := range exprs {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		ex, err := compileOne(e)
		if err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	return out, nil
}

func compileOne(e string) (Expr, error) {
	segs := strings.Split(e, ".")
	parts := make([]segment, len(segs))
	for i, s := range segs {
		// translate globs to regex
		if strings.ContainsAny(s, "*?") {
			if val, ok := regexCache.Load(s); ok {
				parts[i] = segment{pattern: val.(*regexp.Regexp)}
				continue
			}

			re := globToRegex(s)
			rgx, err := regexp.Compile("^" + re + "$")
			if err != nil {
				return Expr{}, err
			}
			regexCache.Store(s, rgx)
			parts[i] = segment{pattern: rgx}
		} else {
			parts[i] = segment{literal: s}
		}
	}
	return Expr{Raw: e, parts: parts}, nil
}

func globToRegex(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '*':
			b.WriteString(".*")
		case '?':
			b.WriteString(".")
		case '.', '+', '(', ')', '[', ']', '{', '}', '^', '$', '|', '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// ApplyToKeys filters/sorts keys per include/exclude expressions. If include is nil, keep all.
func ApplyToKeys(keys []string, include []Expr, exclude []Expr) []string {
	// preserve input order; when include provided, order by include-expr then input order
	added := map[string]struct{}{}
	out := make([]string, 0, len(keys))
	// split every key once, reused against both include and exclude
	splitKeys := make([][]string, len(keys))
	for i, k := range keys {
		splitKeys[i] = strings.Split(k, ".")
	}
	if len(include) == 0 {
		for i, k := range keys {
			// apply exclude filters on the fly
			if len(exclude) > 0 && matchesExprs(splitKeys[i], exclude) {
				continue
			}
			if _, ok := added[k]; !ok {
				added[k] = struct{}{}
				out = append(out, k)
			}
		}
		return out
	}
	// include provided
	for _, inc := range include {
		for i, k := range keys {
			if _, ok := added[k]; ok {
				continue
			}
			if matchesExpr(splitKeys[i], inc) {
				if len(exclude) > 0 && matchesExprs(splitKeys[i], exclude) {
					continue
				}
				added[k] = struct{}{}
				out = append(out, k)
			}
		}
	}
	return out
}

// matchesExprs reports whether an already-split key matches any expression.
func matchesExprs(segs []string, exprs []Expr) bool {
	for _, ex := range exprs {
		if matchesExpr(segs, ex) {
			return true
		}
	}
	return false
}

// matchesExpr reports whether an already-split key matches a single
// expression, so callers can reuse one split across many expressions.
func matchesExpr(segs []string, ex Expr) bool {
	if len(ex.parts) != len(segs) {
		return false
	}
	for i := range segs {
		p := ex.parts[i]
		// A nil pattern means literal comparison; an empty literal (from
		// a stray dot like "a..b") must only match an empty segment, not
		// silently act as a wildcard.
		if p.pattern == nil {
			if p.literal != segs[i] {
				return false
			}
		} else if !p.pattern.MatchString(segs[i]) {
			return false
		}
	}
	return true
}

func matchesAny(key string, exprs []Expr) bool {
	segs := strings.Split(key, ".")
	for _, ex := range exprs {
		if matchesExpr(segs, ex) {
			return true
		}
	}
	return false
}

// HeadersUnion returns the union of keys across rows in natural order of first occurrence.
func HeadersUnion(rows []flatten.FlatKV) []string {
	order := []string{}
	seen := map[string]struct{}{}
	for _, r := range rows {
		// Get keys in sorted order to ensure deterministic iteration
		keys := r.Keys()
		for _, k := range keys {
			if _, ok := seen[k]; !ok {
				seen[k] = struct{}{}
				order = append(order, k)
			}
		}
	}
	return order
}

// MissingExpressions returns expressions with zero matches across provided keys.
func MissingExpressions(keys []string, include []Expr) []string {
	missing := []string{}
	// split every key once, reuse across expressions
	splitKeys := make([][]string, len(keys))
	for i, k := range keys {
		splitKeys[i] = strings.Split(k, ".")
	}
	for _, ex := range include {
		found := false
		for _, segs := range splitKeys {
			if matchesExpr(segs, ex) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, ex.Raw)
		}
	}
	return missing
}
