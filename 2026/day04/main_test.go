package main

import "testing"

func TestFewestRepeatingInstr(t *testing.T) {
	cases := []struct {
		in  string
		out int
	}{
		{"???", 1},
		{"????oo??", 1},
		{"??b?????", 1},
		{"??bg?v??", 4},
		{"o??v???y", 5},
		{"?rv", 2},
		{"rgbrgbrgbr", 3},
	}

	for _, tt := range cases {
		t.Run(tt.in, func(t *testing.T) {
			got := fewestRepeatingInstr(tt.in)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}
