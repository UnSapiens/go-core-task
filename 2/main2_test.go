package main

import (
	"slices"
	"testing"
)

func TestCreateOriginalSlice(t *testing.T) {
	gotLen := len(createOriginalSlice())
	wantLen := 10
	if gotLen != wantLen {
		t.Errorf("неверная длина генерируемого массива текущая %v, необходимая %v", gotLen, wantLen)
	}
}

func TestSliceExample(t *testing.T) {
	buffSl := []int{5, 14, 3, 2, 3}
	got := sliceExample(buffSl)
	want := []int{14, 2}
	if !slices.Equal(got, want) {
		t.Errorf("получили %v, необходимо %v", got, want)
	}
}

func TestAddElements(t *testing.T) {
	buffSl := []int{5, 14, 3, 2, 3}
	got := addElements(buffSl, 333)
	want := []int{5, 14, 3, 2, 3, 333}
	if !slices.Equal(got, want) {
		t.Errorf("получили %v, необходимо %v", got, want)
	}
}

func TestCopySlice(t *testing.T) {
	want := []int{5, 14, 3, 2, 3}
	got := copySlice(want)

	if !slices.Equal(got, want) {
		t.Errorf("получили %v, необходимо %v", got, want)
	}

	if &want[0] == &got[0] {
		t.Errorf("нет копирования слайса")
	}
}

func TestRemoveElement(t *testing.T) {
	buffSl := []int{5, 14, 3, 2, 3}
	got, err := removeElement(buffSl, 2)
	want := []int{5, 14, 2, 3}
	if !slices.Equal(got, want) || err == nil {
		t.Errorf("получили %v, необходимо %v", got, want)
	}

	if _, err = removeElement(buffSl, -1); err == nil {
		t.Errorf("не сгенерирована  ошибка ошибочного индекса")
	}
}
