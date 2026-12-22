package main

import (
	"fmt"
	"slices"
)

func diffSlices(slice1 []string, slice2 []string) []string {
	exclude := make(map[string]struct{}, len(slice2))
	for _, item := range slice2 {
		exclude[item] = struct{}{}
	}

	return slices.DeleteFunc(slices.Clone(slice1), func(val string) bool {
		_, found := exclude[val]
		return found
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
