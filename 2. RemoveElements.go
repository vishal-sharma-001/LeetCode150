package main

import "fmt"

func removeElementTest() {
	arr := []int{3, 2, 2, 3}
	fmt.Println(removeElement(arr, 3))
}
func removeElement(nums []int, val int) int {
	i, j := 0, 0

	for i < len(nums) && j < len(nums) {
		if nums[j] == val {
			j++
		} else {
			nums[i] = nums[j]
			i++
			j++
		}
	}
	return i
}
