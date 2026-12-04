package lib

import "fmt"

func PrintSlice[S ~[]E, E any](slice S) {
	for _, s := range slice {
		fmt.Printf("%v\n", s)
	}
}
