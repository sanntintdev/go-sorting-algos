package sorting

import "github.com/sanntintdev/go-sorting-algos/model"

func QuickSort(arr []model.Student) {
	quickSort(arr, 0, len(arr)-1)
}

func quickSort(arr []model.Student, low, high int) {
	if low < high {
		pi := partition(arr, low, high)
		quickSort(arr, low, pi-1)
		quickSort(arr, pi+1, high)
	}
}

func partition(arr []model.Student, low, high int) int {
	pivot := arr[high].Score
	i := low - 1
	for j := low; j < high; j++ {
		if arr[j].Score < pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}