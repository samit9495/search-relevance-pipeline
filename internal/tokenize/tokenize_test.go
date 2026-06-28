package tokenize

import (
	"reflect"
	"testing"
)

func TestTokenize(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"basic", "The Eiffel Tower", []string{"the", "eiffel", "tower"}},
		{"punctuation and numbers", "Completed in 1889, in Paris!", []string{"completed", "in", "1889", "in", "paris"}},
		{"empty", "   ", []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Tokenize(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Tokenize(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
