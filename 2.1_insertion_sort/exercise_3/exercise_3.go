package exercise_3

func InsertionDecreasingSort(arr []int) []int {
	var insertPosition int
	for i, ele := range arr {
		insertPosition = 0
		for j := i - 1; j >= 0; j-- {
			if arr[j] < ele {
				arr[j+1] = arr[j]
			} else {
				insertPosition = j + 1
				break
			}
		}
		arr[insertPosition] = ele
	}
	return arr
}
