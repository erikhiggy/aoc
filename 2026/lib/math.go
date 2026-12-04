package lib

import "strconv"

func MustInt(s string) int {
	res, err := strconv.Atoi(s)
	if err != nil {
		panic("Could not convert string to int")
	}
	return res
}
