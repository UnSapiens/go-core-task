package main

import (
	"slices"
	"testing"
)

func TestCreateVariables(t *testing.T) {
	got := createVariables()
	want := []any{42, 052, 0x2A, float64(3.14), "Golang", true, complex64(1 + 2i)}

	if !slices.Equal(got, want) {
		t.Errorf("получили %v, необходимо %v", got, want)
	}
}

func TestPrintTypesAny(t *testing.T) {
	got := printTypesAny([]any{42, 052, 0x2A, 3.14, "Golang", true, complex64(1 + 2i)})
	want := "int\nint\nint\nfloat64\nstring\nbool\ncomplex64\n"
	if got != want {
		t.Errorf("получили %q, необходимо %q", got, want)
	}
}

func TestConvertTypesAnyToStr(t *testing.T) {
	got := convertTypesAnyToStr([]any{42, 052, 0x2A, 3.14, "Golang", true, complex64(1 + 2i)})
	want := "4242423.14Golangtrue(1+2i)"
	if got != want {
		t.Errorf("получили %q, необходимо %q", got, want)
	}
}

func TestConvertStringToRune(t *testing.T) {
	got := convertStringToRune("42ПР.!(1+2i)")
	want := []rune{'4', '2', 'П', 'Р', '.', '!', '(', '1', '+', '2', 'i', ')'}
	if !slices.Equal(got, want) {
		t.Errorf("получили %q, необходимо %q", got, want)
	}
}

func TestHashSaltRuneSlice(t *testing.T) {
	got := hashSaltRuneSlice([]rune{'4', '2', 'П', 'Р', '.', '!', '(', '1', '+', '2', 'i', ')'})
	want := "48cf88ded960ceddb0ac1fb7b1960f0b293ac945396616dbe657cde8f304f757"
	if got != want {
		t.Errorf("получили %q, необходимо %q", got, want)
	}
}
