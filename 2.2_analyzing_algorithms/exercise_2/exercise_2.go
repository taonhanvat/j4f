package exercise_2

func SelectionIncreasingSort(arr []int) []int {
	var smallestValue, smallestIndex int
	for i := 0; i < len(arr)-1; i++ {
		smallestIndex, smallestValue = i, arr[i]
		for j := i; j < len(arr); j++ {
			if arr[j] < smallestValue {
				smallestIndex, smallestValue = j, arr[j]
			}
		}
		arr[smallestIndex] = arr[i]
		arr[i] = smallestValue
	}
	return arr
}
