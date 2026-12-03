package main

import (
	"testing"
)

func TestPart1Examples(t *testing.T) {
	var cases = []struct {
		in  string
		out int
	}{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range cases {
		t.Run(tt.in, func(t *testing.T) {
			got := computeDist(tt.in)
			if tt.out != got {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}

func TestPart2Examples(t *testing.T) {
	var cases = []struct {
		in  string
		out int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range cases {
		t.Run(tt.in, func(t *testing.T) {
			got := computeMaxDist(tt.in)
			if tt.out != got {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}
