package main

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
)

// Создает несколько переменных различных типов данных
func createVariables() []any {
	return []any{42, 052, 0x2A, float64(3.14), "Golang", true, complex64(1 + 2i)}
}

// Определяет тип каждой переменной и выводит его на экран.
func printTypesAny(variables []any) string {
	var sb strings.Builder
	for _, variable := range variables {
		fmt.Fprintf(&sb, "%T\n", variable)
	}
	res := sb.String()
	fmt.Print(res)
	return res
}

// Преобразует все переменные в строковый тип и объединяет их в одну строку.
func convertTypesAnyToStr(variables []any) string {
	var sb strings.Builder
	for _, variable := range variables {
		fmt.Fprint(&sb, variable)
	}
	return sb.String()
}

// Преобразовать эту строку в срез рун.
func convertStringToRune(convertedStr string) []rune {
	return []rune(convertedStr)
}

// Захэшировать этот срез рун SHA256, добавив в середину соль "go-2024" и вывести результат.
func hashSaltRuneSlice(runes []rune) string {
	salt := []rune("go-2024")
	saltedRunes := slices.Insert(runes, len(runes)/2, salt...)

	return fmt.Sprintf("%x", sha256.Sum256([]byte(string(saltedRunes))))
}

func main() {
	variables := createVariables()
	printTypesAny(variables)
	fmt.Print(hashSaltRuneSlice(convertStringToRune(convertTypesAnyToStr(variables))))
}
