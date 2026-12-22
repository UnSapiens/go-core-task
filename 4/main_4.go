package main

import (
	"fmt"
	"slices"
)

func diffSlices(slice1 []string, slice2 []string) []string {
	return slices.DeleteFunc(slices.Clone(slice1), func(val string) bool {
		return slices.Contains(slice2, val)
	})
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}
	resultSlice := diffSlices(slice1, slice2)
	fmt.Printf(
		"слайс после вычитания %v", resultSlice,
	)
}
