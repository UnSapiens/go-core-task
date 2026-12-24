package main

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"time"
)

func readAndPower3(ch <-chan uint8) <-chan float64 {
	res := make(chan float64)
	go func() {
		defer close(res)
		for val := range ch {
			res <- math.Pow(float64(val), 3)
		}
	}()
	return res
}

func generateUint8(ctx context.Context) <-chan uint8 {
	chUint8 := make(chan uint8)
	go func() {
		defer close(chUint8)
		for {
			select {
			case <-ctx.Done():
				return
			case chUint8 <- uint8(rand.UintN(256)):
			}
		}
	}()
	return chUint8
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	chUint8 := generateUint8(ctx)
	chFloat64 := readAndPower3(chUint8)
	for val := range chFloat64 {
		fmt.Printf("%.0f ", val)
		time.Sleep(500 * time.Millisecond)
	}
}
