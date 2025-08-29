package util

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

const (
	Increasing int = iota
	Decreasing
)

func IsSortedArray(arr []int, direction int) (isSorted bool) {
	isSorted = true
	isSortedElements := func(x, y, direction int) (result bool) {
		switch direction {
		case Increasing:
			if x >= y {
				result = true
			}
		case Decreasing:
			if x <= y {
				result = true
			}
		}
		return
	}

	for i := 1; i < len(arr); i++ {
		if !isSortedElements(arr[i], arr[i-1], direction) {
			isSorted = false
			break
		}
	}

	return
}

func GenerateRandomSeed(t *testing.T) *rand.Rand {
	seed := time.Now().UTC().UnixNano()
	t.Logf("Random seed: %d", seed)
	return rand.New(rand.NewSource(seed))
}

func GenerateRandomArray(rng *rand.Rand, arrRange, eleRange int) []int {
	n := rng.Intn(arrRange)
	result := make([]int, n)
	for i := range result {
		result[i] = rng.Intn(eleRange)
	}
	return result
}

func GenerateRandomSortedArray(rng *rand.Rand, arrRange, sortingDirection int) []int {
	n := rng.Intn(arrRange)
	result := make([]int, n)
	if n == 0 {
		return result
	} else {
		result[0] = rng.Intn(100)
		for i := 1; i < n; i++ {
			if sortingDirection == Increasing {
				result[i] = result[i-1] + rng.Intn(20)
			} else {
				result[i] = result[i-1] - rng.Intn(20)
			}
		}
		return result
	}
}

func GenerateRandomNumberInArray(rng *rand.Rand, arr []int, excludedIndex ...int) (int, int, error) {
	if len(arr) == 0 {
		return -1, -1, fmt.Errorf("Array doesn't have any element")
	} else {
		var randomIndex int
		if len(excludedIndex) >= len(arr) {
			return -1, -1, fmt.Errorf("There is no more number for generating")
		}
		existed := true

	ExistedCheckLoop:
		for existed {
			randomIndex = rng.Intn(len(arr))
			for _, v := range excludedIndex {
				if v == randomIndex {
					continue ExistedCheckLoop
				}
			}
			existed = false
		}
		return arr[randomIndex], randomIndex, nil
	}
}

func GenerateRandomNumberNotInArray(rng *rand.Rand, arr []int) int {
	existedValue := make(map[int]bool)
	for _, v := range arr {
		existedValue[v] = true
	}

	for {
		num := rng.Intn(1000)
		if !existedValue[num] {
			return num
		}
	}
}
