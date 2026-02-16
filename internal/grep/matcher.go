package grep

import (
	"regexp"
	"strings"
)

// Matcher определяет поведение для поиска шаблона в тексте.
type Matcher interface {
	Match(text string) bool
}

// regexMatcher реализует поиск через шаблоны
type regexMatcher struct {
	re *regexp.Regexp
}

func (m *regexMatcher) Match(text string) bool {
	return m.re.MatchString(text)
}

// fixedMatcher реализует поиск фиксированной подстроки (без regex)
type fixedMatcher struct {
	pattern    string // Шаблон для поиска
	ignoreCase bool   // Флаг игнорирования регистра
}

func (m *fixedMatcher) Match(text string) bool {
	checkText := text
	if m.ignoreCase {
		checkText = strings.ToLower(text)
	}
	return strings.Contains(checkText, m.pattern)
}

// NewMatcher создает Matcher на основе предоставленной конфигурации.
func NewMatcher(cfg Config) (Matcher, error) {
	if cfg.Fixed {
		// Режим фиксированной строки (-F)
		pattern := cfg.Pattern
		if cfg.IgnoreCase {
			pattern = strings.ToLower(pattern)
		}
		return &fixedMatcher{pattern: pattern, ignoreCase: cfg.IgnoreCase}, nil
	}

	pattern := cfg.Pattern
	if cfg.IgnoreCase {
		pattern = "(?i)" + pattern // Добавляем флаг игнорирования регистра в regex
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &regexMatcher{re: re}, nil
}
