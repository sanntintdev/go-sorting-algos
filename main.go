package main

import (
	"fmt"
	"github.com/sanntintdev/go-sorting-algos/model"
	"github.com/sanntintdev/go-sorting-algos/sorting"
)

func main() {
	students := []model.Student{
		{ID: 1, Name: "Alice", Score: 85.5},
		{ID: 2, Name: "Bob", Score: 92.0},
		{ID: 3, Name: "Charlie", Score: 78.0},
		{ID: 4, Name: "David", Score: 92.0},
		{ID: 5, Name: "Eve", Score: 88.5},
	}

	fmt.Println("Original students:", students)

	// Bubble Sort
	bubbleArr := make([]model.Student, len(students))
	copy(bubbleArr, students)
	sorting.BubbleSort(bubbleArr)
	fmt.Println("Bubble Sort:", bubbleArr)

	// Selection Sort
	selectionArr := make([]model.Student, len(students))
	copy(selectionArr, students)
	sorting.SelectionSort(selectionArr)
	fmt.Println("Selection Sort:", selectionArr)

	// Insertion Sort
	insertionArr := make([]model.Student, len(students))
	copy(insertionArr, students)
	sorting.InsertionSort(insertionArr)
	fmt.Println("Insertion Sort:", insertionArr)

	// Quick Sort
	quickArr := make([]model.Student, len(students))
	copy(quickArr, students)
	sorting.QuickSort(quickArr)
	fmt.Println("Quick Sort:", quickArr)

	// Merge Sort
	mergeArr := make([]model.Student, len(students))
	copy(mergeArr, students)
	mergeArr = sorting.MergeSort(mergeArr)
	fmt.Println("Merge Sort:", mergeArr)
}
