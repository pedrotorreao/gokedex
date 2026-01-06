package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct{
		input string
		expected []string
	}{
		{
			input: "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input: " ",
			expected: []string{},
		},
		{
			input: " hi,  my name  IS  Joe  ",
			expected: []string{"hi,", "my", "name", "is", "joe"},
		}, 
		{
			input: "it                        is   aWEsoMe ",
			expected: []string{"it", "is", "awesome"},
		},
	}
	

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Result length does not match expected result.")
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("Result string '%s' differs from expected string '%s'.", word, expectedWord)
			}
		}
	}
}
