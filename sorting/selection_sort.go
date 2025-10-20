package sorting

import "github.com/sanntintdev/go-sorting-algos/model"

func SelectionSort(arr []model.Student) {
	n := len(arr)
	for i := range n-1 {
		minIndex := i
		for j := i + 1; j < n; j++ {
			if arr[j].Score < arr[minIndex].Score {
				minIndex = j
			}
		}
		arr[i], arr[minIndex] = arr[minIndex], arr[i]
	}
}
