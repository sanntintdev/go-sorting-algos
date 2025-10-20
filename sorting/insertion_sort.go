package sorting

import "github.com/sanntintdev/go-sorting-algos/model"

func InsertionSort(arr []model.Student) {
	n := len(arr)
	for i := 1; i < n; i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && arr[j].Score > key.Score {
			arr[j+1] = arr[j]
			j = j - 1
		}
		arr[j+1] = key
	}
}