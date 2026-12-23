package main

import (
	"fmt"
	"slices"
)

func crossSlices(slice1 []int, slice2 []int) (bool, []int) {
	include := make(map[int]struct{}, len(slice2))
	for _, item := range slice2 {
		include[item] = struct{}{}
	}

	res := slices.DeleteFunc(slices.Clone(slice1), func(val int) bool {
		_, found := include[val]
		delete(include, val)
		return !found
	})

	return len(res) > 0, res
}

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}
	if havingCross, crossSlice := crossSlices(a, b); havingCross {
		fmt.Printf("crossSlice - %v", crossSlice)
	} else {
		fmt.Print("no cross in slices")
	}
}
