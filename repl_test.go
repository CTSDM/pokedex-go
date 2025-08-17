package main

import (
	"testing"
	"time"
)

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

func TestCache(t *testing.T) {
	t.Run("For map URLs that are not cached, it should call the API and thus take some time", func(t *testing.T) {
		thresholdTime := 1 * time.Millisecond
		cases := []struct {
			input    []string
			expected []bool
		}{
			{
				input:    []string{"map", "map"},
				expected: []bool{true, true},
			},
			{
				input:    []string{"map", "map", "mapb"},
				expected: []bool{true, true, false},
			},
		}

		for _, c := range cases {
			cfg := loadData()
			for index, command := range c.input {
				start := time.Now()
				err := replMain(cfg, command)
				assertError(t, err, nil)
				got := time.Since(start) > thresholdTime
				assertBool(t, got, c.expected[index])
			}
		}
	})

	t.Run("For explore URLs that are not cached, it should call the API and thus take some time", func(t *testing.T) {
		thresholdTime := 1 * time.Millisecond
		cases := []struct {
			input    []string
			expected []bool
		}{
			{
				input:    []string{"explore mt-coronet-exterior-blizzard", "explore mt-coronet-exterior-blizzard"},
				expected: []bool{true, false},
			},
			{
				input:    []string{"explore mt-coronet-exterior-blizzard", "explore oreburgh-mine-1f"},
				expected: []bool{true, true},
			},
		}

		for _, c := range cases {
			cfg := loadData()
			for index, command := range c.input {
				start := time.Now()
				err := replMain(cfg, command)
				assertError(t, err, nil)
				got := time.Since(start) > thresholdTime
				assertBool(t, got, c.expected[index])
			}
		}
	})
}

func assertError(t testing.TB, got, want error) {
	t.Helper()

	if got != want {
		t.Errorf("err: %q, want %q", got, want)
	}
}

func assertBool(t testing.TB, got, want bool) {
	t.Helper()

	if got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
