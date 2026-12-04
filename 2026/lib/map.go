package lib

import "fmt"

func PrintMap[K comparable, V comparable](m map[K]V) {
	for k, v := range m {
		fmt.Printf("%v: %v\n", k, v)
	}
}
