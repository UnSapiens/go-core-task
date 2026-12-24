package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestReadAndPower3(t *testing.T) {
	ch := make(chan uint8)
	go func() {
		defer close(ch)
		for i := 0; i < 4; i++ {
			ch <- uint8(i)
		}
	}()

	chOut := readAndPower3(ch)
	want := []float64{0, 1, 8, 27}
	got := []float64{}

	for val := range chOut {
		got = append(got, val)
	}
	if !slices.Equal(got, want) {
		t.Errorf("несоответсвие слайсов получили %v, ожидали %v)", got, want)
	}
}

func TestGenerateUint8Cancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	chUint8 := generateUint8(ctx)
	<-chUint8
	<-chUint8
	cancel()

	done := make(chan struct{})
	go func() {
		for range chUint8 {
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(100 * time.Millisecond):
		t.Fatal("канал генерации не закрылся после отмены контекста")
	}
}
