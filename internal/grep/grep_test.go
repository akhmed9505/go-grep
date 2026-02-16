package grep

import (
	"bytes"
	"strings"
	"testing"
)

func TestGrep(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		pattern  string
		config   Config
		expected string
	}{
		{
			name:     "Basic match",
			input:    "hello\nworld\nhello world\n",
			pattern:  "hello",
			config:   Config{},
			expected: "hello\nhello world\n",
		},
		{
			name:     "Fixed string match",
			input:    "hello\nworld\nhello.world\n",
			pattern:  ".",
			config:   Config{Fixed: true},
			expected: "hello.world\n",
		},
		{
			name:     "Regex match",
			input:    "hello\nworld\nhello.world\n",
			pattern:  "h.llo",
			config:   Config{},
			expected: "hello\nhello.world\n",
		},
		{
			name:     "Case insensitive",
			input:    "Hello\nworld\nHELLO world\n",
			pattern:  "hello",
			config:   Config{IgnoreCase: true},
			expected: "Hello\nHELLO world\n",
		},
		{
			name:     "Invert match",
			input:    "apple\nbanana\ncherry\n",
			pattern:  "banana",
			config:   Config{Invert: true},
			expected: "apple\ncherry\n",
		},
		{
			name:     "Count only",
			input:    "apple\nbanana\ncherry\napple pie\n",
			pattern:  "apple",
			config:   Config{Count: true},
			expected: "2\n",
		},
		{
			name:     "Line numbers",
			input:    "one\ntwo\nthree\n",
			pattern:  "two",
			config:   Config{LineNum: true},
			expected: "2:two\n",
		},
		{
			name:     "Context After",
			input:    "1\n2\n3\n4\n5\n",
			pattern:  "2",
			config:   Config{After: 1},
			expected: "2\n3\n",
		},
		{
			name:     "Context Before",
			input:    "1\n2\n3\n4\n5\n",
			pattern:  "2",
			config:   Config{Before: 1},
			expected: "1\n2\n",
		},
		{
			name:     "Context Before and After",
			input:    "1\n2\n3\n4\n5\n",
			pattern:  "3",
			config:   Config{Before: 1, After: 1},
			expected: "2\n3\n4\n",
		},
		{
			name:     "Context Overlap",
			input:    "1\n2\n3\n4\n5\n",
			pattern:  "2|4",
			config:   Config{Context: 1},
			expected: "1\n2\n3\n4\n5\n",
		},
		{
			name:     "Context Contiguous",
			input:    "1\nmatch1\n2\n3\nmatch2\n4\n",
			pattern:  "match",
			config:   Config{Context: 1},
			expected: "1\nmatch1\n2\n3\nmatch2\n4\n",
		},
		{
			name:     "Context Disjoint",
			input:    "1\nmatch1\n2\ngap\n3\nmatch2\n4\n",
			pattern:  "match",
			config:   Config{Context: 1},
			expected: "1\nmatch1\n2\n--\n3\nmatch2\n4\n",
		},
		{
			name:     "Context with Line Numbers",
			input:    "top\nmatch\nbottom\n",
			pattern:  "match",
			config:   Config{Context: 1, LineNum: true},
			expected: "1-top\n2:match\n3-bottom\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Pattern == "" {
				tt.config.Pattern = tt.pattern
			}

			m, _ := NewMatcher(tt.config)
			var out bytes.Buffer
			p := NewPrinter(&out, tt.config.LineNum, false)

			in := strings.NewReader(tt.input)
			err := Process(in, "", tt.config, m, p)
			if err != nil {
				t.Fatalf("Process() error = %v", err)
			}

			if got := out.String(); got != tt.expected {
				t.Errorf("Process() = %q, want %q", got, tt.expected)
			}
		})
	}
}
