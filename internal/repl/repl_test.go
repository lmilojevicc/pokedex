package repl

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "bye    world",
			expected: []string{"bye", "world"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		assert.Equal(t, c.expected, actual, "slices should be equal")
	}
}
