package main

import "fmt"

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	ok, res := intersections(a, b)
	fmt.Println(ok, res)
}

func intersections(slice1, slice2 []int) (bool, []int) {
	if len(slice1) == 0 || len(slice2) == 0 {
		return false, []int{}
	}

	m := make(map[int]struct{}, len(slice1))

	for _, item := range slice1 {
		m[item] = struct{}{}
	}

	res := make([]int, 0, min(len(slice1), len(slice2)))

	for _, item := range slice2 {
		if _, ok := m[item]; ok {
			res = append(res, item)
		}
	}

	return len(res) > 0, res
}
