package internal

import "testing"

func TestStatusCodeToString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "draft", input: "0", expected: "Draft"},
		{name: "published", input: "2", expected: "Published"},
		{name: "unknown numeric", input: "12", expected: "12"},
		{name: "already string", input: "Live", expected: "Live"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StatusCodeToString(tt.input); got != tt.expected {
				t.Fatalf("StatusCodeToString(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}
