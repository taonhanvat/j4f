package mergeSort

func MergeSort(arr []int) []int {
	doMergeSort(arr, 0, len(arr)-1)
	return arr
}

func doMergeSort(arr []int, start, end int) {
	if start >= end {
		return
	}
	middle := (start + end) / 2
	doMergeSort(arr, start, middle)
	doMergeSort(arr, middle+1, end)
	merge(arr, start, middle, end)
}

func merge(arr []int, start, middle, end int) {
	nL := middle - start + 1
	nR := end - middle
	left := make([]int, nL)
	right := make([]int, nR)

	for i := 0; i <= nL-1; i++ {
		left[i] = arr[start+i]
	}
	for j := 0; j <= nR-1; j++ {
		right[j] = arr[middle+1+j]
	}

	x, y := 0, 0
	for x <= nL-1 && y <= nR-1 {
		if left[x] < right[y] {
			arr[start+x+y] = left[x]
			x++
		} else {
			arr[start+x+y] = right[y]
			y++
		}
	}

	for x <= nL-1 {
		arr[start+x+y] = left[x]
		x++
	}
	for y <= nR-1 {
		arr[start+x+y] = right[y]
		y++
	}
}
