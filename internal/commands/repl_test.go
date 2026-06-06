package commands

import (
	"strings"
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "   Hello    World   ",
			expected: []string{"Hello", "World"},
		},
		{
			input:    "Hello World",
			expected: []string{"Hello", "World"},
		},
		{
			input:    "  This    is    working    fine  ",
			expected: []string{"This", "is", "working", "fine"},
		},
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("expected length = %d, actual length = %d", len(c.expected), len(actual))
		}

		for i := range actual {
			word := actual[i]
			if strings.TrimSpace(word) == "" {
				continue
			}
			if word != c.expected[i] {
				t.Errorf("got %q, expected %q", word, c.expected[i])
			}
		}
	}
}
