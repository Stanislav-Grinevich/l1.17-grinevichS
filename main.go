// L1.17 — бинарный поиск
package main

import "fmt"

// Бинарный поиск в отсортированном слайсе.
func binarySearch(arr []int, target int) int {
	left, right := 0, len(arr)-1

	for left <= right {
		mid := (left + right) / 2

		if arr[mid] == target {
			return mid
		}
		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return -1
}

func main() {
	arr := []int{1, 3, 5, 7, 9, 11, 13}
	target := 7

	fmt.Println("array :", arr)
	fmt.Println("target:", target)
	fmt.Println("index :", binarySearch(arr, target))
}
