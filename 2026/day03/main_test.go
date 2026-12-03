package main

import (
	"testing"
)

func TestCountSquares(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		out  int
	}{
		{
			"1 square",
			[]string{"#...#",
				".....",
				".....",
				".....",
				"#...#"}, 1},
		{
			"2 squares",
			[]string{".##..",
				".##.#",
				".....",
				"#.##.",
				"..##."}, 2},
		{
			"5 squares",
			[]string{
				"#.#.#",
				".....",
				"#.#.#",
				".....",
				"#.#.#"}, 5},
		{
			"30 squares",
			[]string{
				"#####",
				"#####",
				"#####",
				"#####",
				"#####"}, 30},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := countSquares(tt.in)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}

func TestCountRotatedSquares(t *testing.T) {
	cases := []struct {
		name string
		in   []string
		out  int
	}{
		{
			"5 squares",
			[]string{
				"#.###",
				".##.#",
				"##.##",
				".#.#.",
				".##.#"}, 5},
		{
			"196 squares",
			[]string{
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######",
				"#######"}, 196},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, got := countSquares(tt.in)
			if got != tt.out {
				t.Errorf("got %d, want %d", got, tt.out)
			}
		})
	}
}
