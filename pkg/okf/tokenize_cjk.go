package okf

import (
	"strings"
	"unicode"
)

// isCJK reports whether r belongs to a script written without spaces between
// words. Hangul is excluded because Korean separates words with spaces. The
// prolonged sound mark is listed explicitly because Unicode assigns it to the
// Common script.
func isCJK(r rune) bool {
	// Skip the table lookups for alphabetic scripts, which all sort below the
	// first CJK block.
	if r < 0x2E80 {
		return false
	}
	return r == 'ー' || unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

// appendWordTokens appends the search tokens of a single word to dst.
//
// Words without CJK characters are appended unchanged. Other words are split at
// script boundaries, and every CJK run becomes overlapping bigrams, so that a
// phrase can be found inside a longer sentence without a dictionary. With
// unigrams set, the single characters of each run are added as well: documents
// need them to match one-character queries, while longer queries leave them out
// to avoid matching on a shared character.
func appendWordTokens(dst []string, word string, unigrams bool) []string {
	if !strings.ContainsFunc(word, isCJK) {
		return append(dst, word)
	}

	runes := []rune(word)
	for start := 0; start < len(runes); {
		cjk := isCJK(runes[start])
		end := start + 1
		for end < len(runes) && isCJK(runes[end]) == cjk {
			end++
		}
		run := runes[start:end]
		start = end

		if !cjk || len(run) == 1 {
			dst = append(dst, string(run))
			continue
		}
		if unigrams {
			for _, r := range run {
				dst = append(dst, string(r))
			}
		}
		for i := 0; i+1 < len(run); i++ {
			dst = append(dst, string(run[i:i+2]))
		}
	}
	return dst
}
