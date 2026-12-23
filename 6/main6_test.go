package main

import (
	"context"
	"testing"
	"time"
)

func TestRandGeneratorCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := randGenerator(ctx, 100)

	for i := 0; i < 3; i++ {
		val, ok := <-ch
		if !ok {
			t.Fatal("канал закрылся раньше отмены контекста")
		}
		if val < 0 || val >= 100 {
			t.Errorf("получили %v, ожидали число в диапазоне [0, %v])", val, 100)
		}
	}

	cancel()

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("ожидали закрытый канал после cancel(), но получили ещё одно значение")
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("канал не закрылся после отмены контекста")
	}
}

func TestGetRandomSlice(t *testing.T) {
	got := getRandomSlice(1000)
	if len(got) != 1000 {
		t.Error("сгенерирован слайс не той длины")
	}
	for _, val := range got {
		if val < 0 || val >= 1000 {
			t.Errorf("получили %v, ожидали число в диапазоне [0, %v])", val, 1000)
			break
		}
	}
}
