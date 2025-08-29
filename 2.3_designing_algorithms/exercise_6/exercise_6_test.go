package exercise_6

import (
	"testing"

	util "github.com/taonhanvat/intro_to_alg_book/chapter_02/internal"
)

func TestRandomBinarySearch(t *testing.T) {
	rng := util.GenerateRandomSeed(t)
	for i := 0; i < 1000; i++ {
		sortedArr := util.GenerateRandomSortedArray(rng, 100, util.Increasing)
		if rng.Intn(2) == 1 {
			existedValueInArray, _, err := util.GenerateRandomNumberInArray(rng, sortedArr)
			if err == nil {
				i := BinarySearch(sortedArr, existedValueInArray)
				if i == -1 || sortedArr[i] != existedValueInArray {
					t.Errorf("Existed Searching Failed: %v ||| %v", sortedArr, existedValueInArray)
				}
			}
		} else {
			nonExistedValueInArray := util.GenerateRandomNumberNotInArray(rng, sortedArr)
			i := BinarySearch(sortedArr, nonExistedValueInArray)
			if i != -1 {
				t.Errorf("NonExisted Searching Failed: %v ||| %v", sortedArr, nonExistedValueInArray)
			}
		}
	}
}
