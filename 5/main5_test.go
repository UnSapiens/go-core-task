package main

import (
	"slices"
	"testing"
)

func TestCrossSlices(t *testing.T) {
	slice1 := []int{65, 3, 58, 678, 64}
	slice2 := []int{64, 2, 3, 43}
	slice3 := []int{2, 43}
	foundCross, got := crossSlices(slice1, slice2)
	want := []int{3, 64}

	if !foundCross {
		t.Error("функция вернула False, хотя пересечения слайсов есть\n")
	}
	if !slices.Equal(got, want) {
		t.Errorf("несоответсвие слайсов требуется %v, получено %v\n", want, got)
	}
	foundCross, got = crossSlices(slice1, slice3)
	want = []int{}
	if foundCross {
		t.Error("функция вернула True, хотя пересечения слайсов нет\n")
	}
	if !slices.Equal(got, want) {
		t.Error("несоответсвие слайсов должен был вернуться пустой слайс\n")
	}
}
