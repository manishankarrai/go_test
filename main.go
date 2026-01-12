package main

import "fmt"

// # merge sort
// devide and concure
// average time O(nlogn)  , wrost time O(nlogn)
// space O(n)
// stable  yes and linked list and stable sort and memory safe

func main() {
	var arr = []int{10, 6, 2, 1, 5, 8, 3, 4, 7, 9}
	// var arr1 = []int{2, 3, 10, 23}
	// var arr2 = []int{1, 3, 4, 5, 6}
	fmt.Printf("arr len %d\n", len(arr))
	result := mergeFun(arr)
	fmt.Printf("result len %d\n", len(result))

	fmt.Printf("result is %+v\n", result)

}
func mergeFun(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}
	first := mergeFun(arr[:len(arr)/2])
	second := mergeFun(arr[len(arr)/2:])
	return mergeTwoArray(first, second)
}
func mergeTwoArray(arr1, arr2 []int) []int {
	// find small one and loop and when one is end then go to add remain one
	var i int = 0
	var j int = 0
	var newArr = make([]int, 0)
	for i < len(arr1) && j < len(arr2) {
		// compare both and which one is smaller then add it to third element
		if arr1[i] < arr2[j] {
			newArr = append(newArr, arr1[i])
			i++
		} else {
			newArr = append(newArr, arr2[j])
			j++
		}
	}
	if i < len(arr1) {
		newArr = append(newArr, arr1[i:]...)
	}
	if j < len(arr2) {
		newArr = append(newArr, arr2[j:]...)
	}
	return newArr
}
