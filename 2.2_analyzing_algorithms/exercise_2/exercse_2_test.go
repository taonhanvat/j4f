package exercise_2

import (
	"testing"

	util "github.com/taonhanvat/intro_to_alg_book/chapter_02/internal"
)

func TestSelectionIncreasingSort(t *testing.T) {
	rng := util.GenerateRandomSeed(t)

	for i := 0; i < 1000; i++ {
		testArr := util.GenerateRandomArray(rng, 100, 50)
		if !util.IsSortedArray(SelectionIncreasingSort(testArr), util.Increasing) {
			t.Errorf("Sorting Failed: %v", testArr)
		}
	}
}
