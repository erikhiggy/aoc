package lib

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func ParseInput(fileName string) []string {
	file, err := os.Open(fileName)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %s", err)
	}
	return lines
}

func PrintSlice[S ~[]E, E any](slice S) {
	for _, s := range slice {
		fmt.Printf("%v\n", s)
	}
}

func Get2DGrid(input []string) (grid [][]string) {
	for _, line := range input {
		grid = append(grid, strings.Split(line, ""))
	}
	return
}

func PrintGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(row)
	}
}

func MustInt(s string) int {
	res, err := strconv.Atoi(s)
	if err != nil {
		panic("Could not convert string to int")
	}
	return res
}

func PrintMap[K comparable, V comparable](m map[K]V) {
	for k, v := range m {
		fmt.Printf("%v: %v\n", k, v)
	}
}
