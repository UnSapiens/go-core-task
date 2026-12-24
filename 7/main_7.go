package main

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

func sendSomethingIntoChans(ctx context.Context, chs ...chan any) {
	for _, val := range chs {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case val <- rand.IntN(50):
				case val <- rand.Float32() * 30:
				case val <- fmt.Sprintf("msg-%d", rand.IntN(100)):
				}
			}
		}()
	}
}

func generateManyChan(chanCount int) []chan any {
	chSl := make([]chan any, chanCount)
	for i := 0; i < chanCount; i++ {
		ch := make(chan any)
		chSl[i] = ch
	}
	return chSl
}

func compactChans(ctx context.Context, chs ...chan any) <-chan any {
	res := make(chan any)
	var wg sync.WaitGroup
	for _, ch := range chs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-ch:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case res <- val:
					}
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(res)
	}()
	return res
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	chSl := generateManyChan(10)
	sendSomethingIntoChans(ctx, chSl...)
	resChan := compactChans(ctx, chSl...)
	for {
		select {
		case <-ctx.Done():
			return
		case val, ok := <-resChan:
			if !ok {
				fmt.Println("\nКанал закрыт, все данные прочитаны")
				return
			}
			time.Sleep(1000 * time.Millisecond)
			fmt.Print("|", val)
		}
	}
}
