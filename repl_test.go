package main

import "testing"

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
			input:    "Friendship",
			expected: []string{"friendship"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "To be or not to be",
			expected: []string{"to", "be", "or", "not", "to", "be"},
		},
		// add more cases here
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		// Check the length of the actual slice
		// if they don't match, use t.Errorf and continue to the next case
		if len(actual) != len(c.expected) {
			t.Errorf("%s - Wrong length - should be %v, is %v", c.input, len(c.expected), len(actual))
			continue // error and continue here
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Fatalf("Wrong word - should be %s, is %s", expectedWord, word)
			}
		}
	}
}
