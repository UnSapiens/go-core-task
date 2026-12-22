package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
)

func createOriginalSlice() []int {
	var origNums []int
	for i := 0; i < 10; i++ {
		trueRand, _ := rand.Int(rand.Reader, big.NewInt(math.MaxInt))
		origNums = append(origNums, int(trueRand.Int64()))
	}
	return origNums
}

func sliceExample(nums []int) []int {
	var evenNums []int
	for _, slElement := range nums {
		if slElement%2 == 0 {
			evenNums = append(evenNums, slElement)
		}
	}
	return evenNums
}

func addElements(nums []int, newNumber int) []int {
	return append(slices.Clone(nums), newNumber)
}

func copySlice(nums []int) []int {
	return slices.Clone(nums)
}

func removeElement(nums []int, idx int) ([]int, error) {
	if idx < 0 || idx >= len(nums) {
		return nil, errors.New("invalid index")
	}
	return slices.Delete(slices.Clone(nums), idx, idx+1), nil
}

func main() {
	OriginalS := createOriginalSlice()
	fmt.Println(OriginalS)
	EvenS := sliceExample(OriginalS)
	fmt.Println(EvenS)
	newElemS := addElements(EvenS, 55)
	fmt.Println(newElemS)
	copyS := copySlice(newElemS)
	newElemS[0] = -1
	fmt.Println("Before changes:", newElemS)
	fmt.Println("After changes:", copyS)
	removedS1, err := removeElement(copyS, 0)
	if err != nil {
		fmt.Printf("error on removeElement: %v\n", err)
	}
	fmt.Println(removedS1)

	_, err = removeElement(removedS1, -1)
	if err != nil {
		fmt.Printf("error on removeElement: %v\n", err)
	}
}
