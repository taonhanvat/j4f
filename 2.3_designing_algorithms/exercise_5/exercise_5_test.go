package exercise_5

import (
	"testing"

	util "github.com/taonhanvat/intro_to_alg_book/chapter_02/internal"
)

func TestRandomInsertionDecreasingRecursiveSort(t *testing.T) {
	rng := util.GenerateRandomSeed(t)

	for i := 0; i < 1000; i++ {
		testArr := util.GenerateRandomArray(rng, 100, 50)
		if !util.IsSortedArray(InsertionDecreasingRecursiveSort(testArr), util.Decreasing) {
			t.Errorf("Sorting Failed: %v", testArr)
		}
	}
}
