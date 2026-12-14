package importdoc

import (
	"strings"
	"unicode"
)

func RecordNameOfCode(code, fallback string) string {
	if KeepableCode.MatchString(code) {
		return fallback
	}
	words := []rune(strings.ReplaceAll(code, "_", " "))
	words[0] = unicode.ToUpper(words[0])
	return string(words)
}

func ReadableCodeOf(code string) string {
	if KeepableCode.MatchString(code) {
		return ""
	}
	return code
}
