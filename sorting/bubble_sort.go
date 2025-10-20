package sorting

import "github.com/sanntintdev/go-sorting-algos/model"

func BubbleSort(arr []model.Student) {
	n := len(arr)
	for i := range n-1 {
		for j := range n-i-1 {
			if arr[j].Score > arr[j+1].Score {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}
}
