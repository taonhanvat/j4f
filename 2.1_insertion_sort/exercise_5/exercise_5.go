package exercise_5

import (
	"fmt"
)

func AddiBitArrays(arr1, arr2 []int) ([]int, error) {
	if len(arr1) != len(arr2) {
		return nil, fmt.Errorf("Two arrays don't have the same length: %v || %v", arr1, arr2)
	}

	arrResult := make([]int, len(arr1)+1)
	carry := 0
	for i := len(arr1) - 1; i >= 0; i-- {
		result := arr1[i] + arr2[i] + carry
		arrResult[i+1] = result % 2
		if result >= 2 {
			carry = 1
		} else {
			carry = 0
		}
	}
	arrResult[0] = carry
	return arrResult, nil
}
