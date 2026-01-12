package main

import (
	"fmt"
	"log"
)

// # quick sort
// unstable
// choose pivot element
// wrost time O(n square) average case O(nlogn)
// space O(logn)
// general purpose and array

func main() {
	var arr = []int{1, 6, 2, 10, 5, 8, 3, 4, 7, 9}
	fmt.Println("original ", arr)
	quickSort(arr, 0, len(arr)-1)
	fmt.Println("result ", arr)

}
func quickSort(arr []int, low, high int) {
	if low < high {
		pivotIdx := partitioning(arr, low, high)
		quickSort(arr, low, pivotIdx-1)
		quickSort(arr, pivotIdx+1, high)
	}
}

func partitioning(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1
	log.Printf("pivot %d and i %d .......\n", pivot, i)
	for j := low; j < high; j++ {
		if arr[j] < pivot {
			i++
			fmt.Printf("i %d  ,j %d: before swapping %d and after swapping %d \n", i, j, arr[i], arr[j])
			arr[i], arr[j] = arr[j], arr[i]
		}
	}
	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}
