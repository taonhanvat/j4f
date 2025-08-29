package exercise_2

import (
	"testing"

	util "github.com/taonhanvat/intro_to_alg_book/chapter_02/internal"
)

func TestRandomBubbleSort(t *testing.T) {
	rng := util.GenerateRandomSeed(t)

	for i := 0; i < 1000; i++ {
		arr := util.GenerateRandomArray(rng, 100, 200)
		if !util.IsSortedArray(BubbleSort(arr), util.Increasing) {
			t.Errorf("Sorting Failed: %v", arr)
		}
	}
}
