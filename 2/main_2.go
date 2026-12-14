package main

import (
	"fmt"
	"math/rand"
	"slices"
)

func main() {
	//Оригинальный слайс с рандомными числами
	originalSlice := rand.Perm(10)
	fmt.Printf("Оригинальный слайс: %v\n", originalSlice)

	//выводим слайс только с четными числами
	fmt.Printf("Слайс с четными числами: %v\n", sliceExample(originalSlice))

	//новый слайс с добавленными числом
	addNum := 99
	fmt.Printf("Добавляем число %v в копию оригинального слайса: %v\n", addNum, addElements(originalSlice, addNum))

	newSlice := copySlice(originalSlice)
	fmt.Printf("Копия основного слайса: %v\n", newSlice)

	newSlice[0]++
	fmt.Printf("Изменен первый элемент нового слайса: %v\n", newSlice)
	fmt.Printf("Оригинальный слайс: %v\n", originalSlice)

	indexRemove := 2
	fmt.Printf("Удаляем элемени с индексом %v из слайса: %v\n", indexRemove, removeElement(originalSlice, indexRemove))
	fmt.Printf("Оригинальный слайс: %v\n", originalSlice)
}

func sliceExample(slice []int) []int {
	res := make([]int, 0, len(slice))
	for _, n := range slice {
		if n%2 == 0 {
			res = append(res, n)
		}
	}
	return res
}

func addElements(slice []int, num int) []int {
	return append(copySlice(slice), num)
}

func copySlice(slice []int) []int {
	return slices.Clone(slice)
}

func removeElement(slice []int, index int) []int {
	if index < 0 || index >= len(slice) {
		return copySlice(slice)
	}

	res := make([]int, 0, len(slice)-1)

	res = append(res, slice[0:index]...)
	res = append(res, slice[index+1:]...)

	return res
}
