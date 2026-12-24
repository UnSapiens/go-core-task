package main

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestCustomWaitGroup(t *testing.T) {
	var cWg customWaitGroup
	var completed atomic.Int64

	goroutinesCount := 20
	cWg.Add(goroutinesCount)

	for i := 0; i < goroutinesCount; i++ {
		go func() {
			defer cWg.Done()
			time.Sleep(10 * time.Millisecond)
			completed.Add(1)
		}()
	}

	done := make(chan struct{})
	go func() {
		cWg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Wait() не завершился после окончания всех горутин")
	}

	if got := completed.Load(); got != int64(goroutinesCount) {
		t.Errorf("ожидали завершение %v горутин, но завершилось %v", goroutinesCount, got)
	}
}

func TestCustomWaitGroupEmpty(t *testing.T) {
	var cWg customWaitGroup

	done := make(chan struct{})
	go func() {
		cWg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("таймаут: Wait() на пустой группе должен завершаться мгновенно")
	}
}

func TestCustomWaitGroupPanicOnNegativeCounter(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("ожидали панику при вызове Done() с нулевым счётчиком, но паники не было")
		}
	}()

	var cWg customWaitGroup
	cWg.Done()
}
