package main

import (
	"context"
	"fmt"
	"sync"
)

func createAndRunGoroutines(ctx context.Context, ch chan int, maxRand int) {
	start := make(chan struct{})
	for i := 0; i < maxRand; i++ {
		go func() {
			<-start
			for {
				select {
				case <-ctx.Done():
					return
				case ch <- i:
				}
			}
		}()
	}
	close(start)
}

func getRandomSlice(ln int) []int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	res := make([]int, ln)
	var wg sync.WaitGroup
	ch := make(chan int)
	go createAndRunGoroutines(ctx, ch, 1000)
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < ln; i++ {
			res[i] = <-ch
		}
		cancel()
	}()
	wg.Wait()
	return res
}

func main() {
	fmt.Print(getRandomSlice(5))
}
