package main

import (
	"fmt"
	"slices"
)

func SortAndMerge(left, right []int) []int {
	slices.Sort(left)
	slices.Sort(right)

	sortSl := make([]int, 0, len(left)+len(right))
	l := 0
	r := 0

	for l < len(left) || r < len(right) {
		if l == len(left) {
			sortSl = append(sortSl, right[r])
			r++
		} else if r == len(right) {
			sortSl = append(sortSl, left[l])
			l++
		} else if left[l] <= right[r] {
			sortSl = append(sortSl, left[l])
			l++
		} else {
			sortSl = append(sortSl, right[r])
			r++
		}
	}
	return sortSl
}

func main() {
	sl1 := []int{40, -30}
	sl2 := []int{500, 100}
	res := SortAndMerge(sl1, sl2)
	fmt.Print(res)
}
