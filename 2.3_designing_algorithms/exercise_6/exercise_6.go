package exercise_6

func BinarySearch(arr []int, searchValue int) int {
	if len(arr) == 0 {
		return -1
	}
	return search(arr, 0, len(arr)-1, searchValue)
}

func search(arr []int, start, end, searchValue int) int {
	if start >= end {
		if arr[start] == searchValue {
			return start
		} else {
			return -1
		}
	}

	middle := (start + end) / 2
	if searchValue == arr[middle] {
		return middle
	} else if searchValue < arr[middle] {
		return search(arr, start, middle-1, searchValue)
	} else {
		return search(arr, middle+1, end, searchValue)
	}
}
