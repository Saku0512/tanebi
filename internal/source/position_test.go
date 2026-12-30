package source_test

import (
	"testing"

	"github.com/Saku0512/tanebi/internal/source"
)

func TestPositionAtUsesOneBasedUnicodeScalarColumns(t *testing.T) {
	input := []byte("a日b\r\nc\n")
	tests := []struct {
		name   string
		offset int
		want   source.Position
	}{
		{name: "start", offset: 0, want: source.Position{Offset: 0, Line: 1, Column: 1}},
		{name: "multibyte rune", offset: 1, want: source.Position{Offset: 1, Line: 1, Column: 2}},
		{name: "after multibyte rune", offset: 4, want: source.Position{Offset: 4, Line: 1, Column: 3}},
		{name: "before CRLF", offset: 5, want: source.Position{Offset: 5, Line: 1, Column: 4}},
		{name: "after CRLF", offset: 7, want: source.Position{Offset: 7, Line: 2, Column: 1}},
		{name: "before LF", offset: 8, want: source.Position{Offset: 8, Line: 2, Column: 2}},
		{name: "after LF", offset: 9, want: source.Position{Offset: 9, Line: 3, Column: 1}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := source.PositionAt(input, test.offset)
			if err != nil {
				t.Fatalf("PositionAt() error: %v", err)
			}
			if got != test.want {
				t.Fatalf("PositionAt(%d) = %+v, want %+v", test.offset, got, test.want)
			}
		})
	}
}

func TestPositionAtRejectsInvalidOffsets(t *testing.T) {
	tests := []struct {
		name   string
		input  []byte
		offset int
	}{
		{name: "negative", input: []byte("abc"), offset: -1},
		{name: "past end", input: []byte("abc"), offset: 4},
		{name: "inside UTF-8 encoding", input: []byte("日"), offset: 1},
		{name: "invalid UTF-8 prefix", input: []byte{0xff}, offset: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := source.PositionAt(test.input, test.offset); err == nil {
				t.Fatalf("PositionAt(%q, %d) error = nil, want error", test.input, test.offset)
			}
		})
	}
}
