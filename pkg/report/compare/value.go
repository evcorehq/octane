// SPDX-License-Identifier: MIT

package compare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// diffValues returns the first difference between two decoded JSON values,
// or "" when they are equal. path names the value in the difference, for
// example "payload.idTagInfo.status". Object fields are visited in sorted
// order, so the result does not depend on map order.
func diffValues(path string, base, other any) string {
	switch typedBase := base.(type) {
	case map[string]any:
		typedOther, ok := other.(map[string]any)
		if !ok {
			return mismatch(path, base, other)
		}

		return diffObjects(path, typedBase, typedOther)
	case []any:
		typedOther, ok := other.([]any)
		if !ok {
			return mismatch(path, base, other)
		}

		return diffArrays(path, typedBase, typedOther)
	default:
		if render(base) != render(other) {
			return mismatch(path, base, other)
		}

		return ""
	}
}

// diffObjects returns the first difference between two JSON objects.
func diffObjects(path string, base, other map[string]any) string {
	names := make([]string, 0, len(base)+len(other))

	for name := range base {
		names = append(names, name)
	}

	for name := range other {
		if _, ok := base[name]; !ok {
			names = append(names, name)
		}
	}

	slices.Sort(names)

	for _, name := range names {
		fieldPath := path + "." + name

		baseField, inBase := base[name]
		otherField, inOther := other[name]

		switch {
		case !inOther:
			return fieldPath + " is only in base"
		case !inBase:
			return fieldPath + " is only in other"
		}

		if diff := diffValues(fieldPath, baseField, otherField); diff != "" {
			return diff
		}
	}

	return ""
}

// diffArrays returns the first difference between two JSON arrays.
func diffArrays(path string, base, other []any) string {
	if len(base) != len(other) {
		return fmt.Sprintf(
			"%s has %d items in base, %d in other",
			path,
			len(base),
			len(other),
		)
	}

	for idx := range base {
		itemPath := path + "[" + strconv.Itoa(idx) + "]"

		if diff := diffValues(itemPath, base[idx], other[idx]); diff != "" {
			return diff
		}
	}

	return ""
}

// mismatch describes two different values at the same path.
func mismatch(path string, base, other any) string {
	return fmt.Sprintf("%s is %s in base, %s in other", path, render(base), render(other))
}

// render writes a decoded JSON value as compact JSON, without escaping
// <, > and &, so placeholders such as "<date-time>" read as written.
func render(value any) string {
	var buf bytes.Buffer

	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)

	err := encoder.Encode(value)
	if err != nil {
		return fmt.Sprint(value)
	}

	return strings.TrimSuffix(buf.String(), "\n")
}
