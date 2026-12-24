package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

type customWaitGroup struct {
	countGo atomic.Int64
	chGo    chan struct{}
}

func (cWG *customWaitGroup) Add(count int) {
	if cWG.chGo == nil {
		cWG.chGo = make(chan struct{}, 1000)
	}
	if cWG.countGo.Add(int64(count)) < 0 {
		panic("неверный счетсчик горутин")
	}
}

func (cWG *customWaitGroup) Done() {
	if cWG.chGo == nil || cWG.countGo.Load() <= 0 {
		panic("неверный счетчик горутин")
	}
	cWG.chGo <- struct{}{}
	if cWG.countGo.Add(int64(-1)) < 0 {
		panic("неверный счетсчик горутин")
	}
}

func (cWG *customWaitGroup) Wait() {
	if cWG.chGo == nil {
		return
	}

	for cWG.countGo.Load() > 0 {
		<-cWG.chGo
	}
}

func main() {
	var cWg customWaitGroup
	goRoutineCount := 5
	cWg.Add(goRoutineCount)
	for i := 0; i < goRoutineCount; i++ {
		go func() {
			defer cWg.Done()
			for j := 0; j < 10; j++ {
				fmt.Print(j)
				time.Sleep(100 * time.Millisecond)
			}
		}()
	}
	cWg.Wait()
	fmt.Println("\nВсе горутины завершили работу")
}
