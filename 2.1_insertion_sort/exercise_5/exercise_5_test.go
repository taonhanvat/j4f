package exercise_5

import (
	"math/rand"
	"testing"

	util "github.com/taonhanvat/intro_to_alg_book/chapter_02/internal"
)

func TestRandomAddBitArrays(t *testing.T) {
	rng := util.GenerateRandomSeed(t)

	for i := 0; i < 1000; i++ {
		arr1, arr2 := generateCoupleArrays(rng)
		arrResult, err := AddiBitArrays(arr1, arr2)
		if err != nil {
			t.Errorf("Error: %s", err)
		}

		if !recheckResult(arr1, arr2, arrResult) {
			t.Errorf("Add Bit Array Error: %v || %v", arr1, arr2)
		}
	}
}

func generateCoupleArrays(rng *rand.Rand) (arr1, arr2 []int) {
	n := rng.Intn(100)
	arr1, arr2 = make([]int, n), make([]int, n)
	for i := 0; i < n; i++ {
		arr1[i] = rng.Intn(2)
		arr2[i] = rng.Intn(2)
	}
	return
}

func recheckResult(arr1, arr2, arrResult []int) bool {
	bitArrToInt := func(bitArr []int) int {
		var result int
		for _, bit := range bitArr {
			result = (result << 1) | bit
		}
		return result
	}

	return bitArrToInt(arr1)+bitArrToInt(arr2) == bitArrToInt(arrResult)
}
