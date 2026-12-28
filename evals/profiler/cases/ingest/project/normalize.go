package main

import (
	"regexp"
	"strings"
)

// Normalize lowercases a record and reduces every run of unwanted
// characters to a single space.
func Normalize(record string) string {
	separators := regexp.MustCompile(`[^\p{L}\p{N}@._+-]+`)
	s := strings.ToLower(strings.TrimSpace(record))
	s = separators.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
