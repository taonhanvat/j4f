package exercise_5

func InsertionDecreasingRecursiveSort(arr []int) []int {
	if len(arr) == 1 || len(arr) == 0 {
		return arr
	} else {
		sort(arr, len(arr)-2, arr[len(arr)-1])
		return arr
	}
}

func sort(arr []int, sortUntil, newEle int) {
	if sortUntil == 0 {
		arr[0] = newEle
	} else {
		sort(arr, sortUntil-1, arr[sortUntil])
		var insertPosition int
		for i := sortUntil; i >= 0; i-- {
			if newEle > arr[i] {
				arr[i+1] = arr[i]
			} else {
				insertPosition = i + 1
				break
			}
		}
		arr[insertPosition] = newEle
	}
}
