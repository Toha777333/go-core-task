package main

import "fmt"

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	res := diffStrings(slice1, slice2)
	fmt.Println(res)
}

func diffStrings(source, exclude []string) []string {
	if len(source) == 0 {
		return nil
	}

	if len(exclude) == 0 {
		out := make([]string, len(source))
		copy(out, source)
		return out
	}

	excludeMap := make(map[string]struct{}, len(exclude))
	for _, item := range exclude {
		excludeMap[item] = struct{}{}
	}

	res := make([]string, 0, len(source))
	for _, item := range source {
		if _, found := excludeMap[item]; !found {
			res = append(res, item)
		}
	}

	return res
}
