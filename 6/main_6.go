package main

import (
	"context"
	"fmt"
	"math/rand/v2"
)

func randGenerator(ctx context.Context, max int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)

		for {
			num := rand.IntN(max)

			select {
			case <-ctx.Done():
				return
			case ch <- num:
			}
		}
	}()

	return ch
}

func getRandomSlice(ln int) []int {
	res := make([]int, ln)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := randGenerator(ctx, 1000)

	for i := 0; i < ln; i++ {
		res[i] = <-ch
	}

	return res
}

func main() {
	fmt.Print(getRandomSlice(50))
}
