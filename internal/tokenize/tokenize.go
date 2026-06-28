// Package tokenize turns raw text into lowercase word tokens for indexing and
// querying. Keeping tokenization in one place guarantees the index and the
// query are processed identically.
package tokenize

import (
	"strings"
	"unicode"
)

// Tokenize splits text on any non-alphanumeric rune and lowercases the result.
func Tokenize(text string) []string {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	tokens := make([]string, 0, len(fields))
	for _, f := range fields {
		tokens = append(tokens, strings.ToLower(f))
	}
	return tokens
}
