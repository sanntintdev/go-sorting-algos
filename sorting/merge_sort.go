package sorting

import "github.com/sanntintdev/go-sorting-algos/model"

func MergeSort(arr []model.Student) []model.Student {
	if len(arr) <= 1 {
		return arr
	}

	mid := len(arr) / 2
	left := MergeSort(arr[:mid])
	right := MergeSort(arr[mid:])

	return merge(left, right)
}

func merge(left, right []model.Student) []model.Student {
	result := make([]model.Student, 0, len(left)+len(right))
	for len(left) > 0 || len(right) > 0 {
		if len(left) == 0 {
			return append(result, right...)
		} else if len(right) == 0 {
			return append(result, left...)
		} else if left[0].Score < right[0].Score {
			result = append(result, left[0])
			left = left[1:]
		} else {
			result = append(result, right[0])
			right = right[1:]
		}
	}
	return result
}