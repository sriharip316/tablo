// Package num provides exact integer conversion helpers shared by the filter
// and sort packages.
package num

import (
	"encoding/json"
	"strconv"
)

// AsInt64 converts integer-typed values (including integer json.Number) to
// int64; ok is false for floats, strings and out-of-range numbers.
func AsInt64(v any) (int64, bool) {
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

// AsUint64 converts unsigned integer-typed values (including json.Number) to
// uint64; ok is false for signed values, floats and strings.
func AsUint64(v any) (uint64, bool) {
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
