// Package textutil holds small text helpers shared by the router and chat
// orchestration packages.
package textutil

import "unicode/utf8"

// TruncateRunes shortens value to at most limit runes, appending an ellipsis
// when text was removed.
func TruncateRunes(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit]) + "…"
}
