package main

import "testing"

func TestGetOctal(t *testing.T) {
	cases := []struct {
		name string
		in   int
		out  int
	}{
		{"156", 156, 234},
		{"123", 123, 173},
		{"173", 173, 255},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := oct(tt.in)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	cases := []struct {
		name string
		a    int
		b    int
		out  int
	}{
		{"10/5", 10, 5, 2},
		{"9/2", 9, 2, 4},
		{"1/1", 1, 1, 1},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := divide(tt.a, tt.b)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	cases := []struct {
		name string
		a    int
		b    int
		out  int
	}{
		{"10*2", 10, 2, 20},
		{"0*1", 0, 1, 0},
		{"100*69", 100, 69, 6900},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := multiply(tt.a, tt.b)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}

func TestBksp(t *testing.T) {
	cases := []struct {
		name string
		in   string
		out  string
	}{
		{"156", "156", "15"},
		{"15", "15", "1"},
		{"1", "1", "0"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := bksp(tt.in)
			if got != tt.out {
				t.Errorf("got %s, want %s", got, tt.out)
			}
		})
	}
}
