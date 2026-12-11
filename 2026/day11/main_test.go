package main

import "testing"

func TestCalc(t *testing.T) {
	cases := []struct {
		line string
		acc  int
		out  int
	}{
		{"acc = acc + 48 if acc < 460", 10, 58},
		{"acc = acc + 48 if acc < 460", 460, 460},
		{"acc = acc + -50 if acc > 15", 75, 25},
		{"acc = 1500 - acc", 20, 1480},
	}

	for _, tt := range cases {
		t.Run(tt.line, func(t *testing.T) {
			got := calc(tt.line, tt.acc)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}
