package exercise_8

import (
	"fmt"

	mergeSort "github.com/taonhanvat/intro_to_alg_book/chapter_02/2.3_designing_algorithms/merge_sort"
)

func IsExistedSum(arr []int, sum int) (isExisted bool) {
	testSlice := make([]int, 5, 10)
	a := testSlice[:7]
	fmt.Println(a)
	mergeSort.MergeSort(arr)
	for i, j := 0, len(arr)-1; j > i; {
		if arr[i]+arr[j] == sum {
			isExisted = true
			break
		} else if arr[i]+arr[j] < sum {
			i++
		} else {
			j--
		}
	}
	return
}
