package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "안녕하십니까, 김선생님",
			expected: []string{"안녕하십니까,", "김선생님"},
		},
		{
			input:    "Hi There, How Are You Doing?",
			expected: []string{"hi", "there,", "how", "are", "you", "doing?"},
		},
	}

	for _, c := range cases {
		got := cleanInput(c.input)

		if len(got) != len(c.expected) {
			t.Errorf("lenght of result doesnt' match with expected: len got %v, len want %v", len(got), len(c.expected))
		}

		for i := range got {
			word := got[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("got %q, want %q, words dont match", word, expectedWord)
			}
		}
	}
}
