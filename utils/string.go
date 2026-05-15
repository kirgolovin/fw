package utils

import (
	"strings"
	"unicode"
)

func CamelToSnake(s string) string {
	var result strings.Builder
	var prevUpper bool

	for i, r := range s {
		if unicode.IsUpper(r) {
			// Добавляем подчеркивание, если:
			// - это не первый символ И
			// - предыдущий символ был строчной буквой ИЛИ
			// - следующий символ существует и является строчной буквой (для аббревиатур в середине слова)
			if i > 0 && (!prevUpper || (i < len(s)-1 && unicode.IsLower(rune(s[i+1])))) {
				result.WriteRune('_')
			}
			result.WriteRune(unicode.ToLower(r))
			prevUpper = true
		} else {
			result.WriteRune(r)
			prevUpper = false
		}
	}

	return result.String()
}
