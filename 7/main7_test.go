package main

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestCompactChans(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch1 := make(chan any)
	ch2 := make(chan any)
	ch3 := make(chan any)

	go func() {
		defer close(ch1)
		ch1 <- 1
		ch1 <- 2
	}()

	go func() {
		defer close(ch2)
		ch2 <- "hello"
		ch2 <- "world"
	}()

	go func() {
		defer close(ch3)
		ch3 <- true
	}()

	out := compactChans(ctx, ch1, ch2, ch3)

	var got []any
	done := make(chan struct{})

	go func() {
		defer close(done)
		for val := range out {
			got = append(got, val)
		}
	}()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("выходной канал не закрылся после закрытия всех входных каналов")
	}

	want := []any{1, 2, "hello", "world", true}
	if len(got) != len(want) {
		t.Fatalf("ожидали %v элементов, получили %v", len(want), len(got))
	}

	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("в итоговом потоке отсутствует элемент %v (получено: %v)", w, got)
		}
	}
}

func TestCompactChansCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	chs := generateManyChan(5)
	out := compactChans(ctx, chs...)

	cancel()

	select {
	case _, ok := <-out:
		if ok {
			t.Error("ожидали закрытый канал после cancel(), но получили значение")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatal("выходной канал не закрылся после отмены контекста")
	}
}
