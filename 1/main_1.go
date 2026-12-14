package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

func main() {
	var numDecimal int = 42           // Десятичная система
	var numOctal int = 052            // Восьмеричная система
	var numHexadecimal int = 0x2A     // Шестнадцатиричная система
	var pi float64 = 3.14             // Тип float64
	var name string = "Golang"        // Тип string
	var isActive bool = true          // Тип bool
	var complexNum complex64 = 1 + 2i // Тип complex64

	fmt.Printf("Тип numDecimal %T\n", numDecimal)
	fmt.Printf("Тип numOctal %T\n", numOctal)
	fmt.Printf("Тип numHexadecimal %T\n", numHexadecimal)
	fmt.Printf("Тип pi %T\n", pi)
	fmt.Printf("Тип name %T\n", name)
	fmt.Printf("Тип xisActivex %T\n", isActive)
	fmt.Printf("Тип complexNum %T\n", complexNum)

	combiteStr := concatToString(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	fmt.Println(combiteStr)

	runes := []rune(combiteStr)
	fmt.Println(runes)

	saltedRunes := addSaltToRunes(runes)
	fmt.Println(string(saltedRunes))

	hash := hashSha256(string(saltedRunes))
	fmt.Println(hash)
}

func concatToString(values ...any) string {
	var result strings.Builder

	for _, v := range values {
		result.WriteString(fmt.Sprintf("%v", v))
	}
	return result.String()
}

func addSaltToRunes(runes []rune) []rune {
	salt := "go-2024"
	saltRunes := []rune(salt)
	mid := len(runes) / 2

	saltedRunes := make([]rune, 0, len(runes)+len(saltRunes))

	saltedRunes = append(saltedRunes, runes[:mid]...)
	saltedRunes = append(saltedRunes, saltRunes...)
	saltedRunes = append(saltedRunes, runes[mid:]...)

	return saltedRunes
}

func hashSha256(str string) string {
	hash := sha256.Sum256([]byte(str))
	return hex.EncodeToString(hash[:])
}
