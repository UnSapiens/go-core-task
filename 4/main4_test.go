package main

import (
	"slices"
	"testing"
)

func TestDiffSlices(t *testing.T) {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}
	got := diffSlices(slice1, slice2)
	want := []string{"apple", "cherry", "43", "lead", "gno1"}
	if !slices.Equal(got, want) {
		t.Errorf("несоответсвие слайсов требуется %v, получено %v\n", want, got)
	}
}
