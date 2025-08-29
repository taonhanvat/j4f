package exercise_8

import (
	"testing"

	util "github.com/taonhanvat/intro_to_alg_book/chapter_02/internal"
)

func TestRandomCheckSum(t *testing.T) {
	rng := util.GenerateRandomSeed(t)

	for i := 0; i < 1000; i++ {
		arr := util.GenerateRandomArray(rng, 100, 200)
		x, index, err := util.GenerateRandomNumberInArray(rng, arr)
		if err == nil {
			y, _, err := util.GenerateRandomNumberInArray(rng, arr, index)
			if err == nil {
				if !IsExistedSum(arr, x+y) {
					t.Errorf("Existed Checking Failed: %v ||| (%v|%v)", arr, x, y)
				}
			}
		}
	}
}
