package main

import (
	"slices"
	"testing"
)

func TestConcatToString(t *testing.T) {

	var numDecimal int = 42           // Десятичная система
	var numOctal int = 052            // Восьмеричная система
	var numHexadecimal int = 0x2A     // Шестнадцатиричная система
	var pi float64 = 3.14             // Тип float64
	var name string = "Golang"        // Тип string
	var isActive bool = true          // Тип bool
	var complexNum complex64 = 1 + 2i // Тип complex64

	got := concatToString(numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum)
	want := "4242423.14Golangtrue(1+2i)"

	if got != want {
		t.Errorf("Expected %s, got %s", want, got)
	}
}

func TestAddSaltToRunes(t *testing.T) {
	input := []rune("test")
	got := addSaltToRunes(input)
	want := []rune("tego-2024st")

	if !slices.Equal(got, want) {
		t.Errorf("Expected %v, got %v", want, got)
	}
}

func TestHashSha256(t *testing.T) {
	input := "TestSha256"
	got := hashSha256(input)
	want := "f2a2e3a8f52eccf22084cf440466ca4d00b2203df70fd57b11a408567e5a03ff"

	if got != want {
		t.Errorf("Expected %s, got %s", want, got)
	}
}
