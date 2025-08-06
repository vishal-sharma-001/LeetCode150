package main

import "fmt"

func RotateArrayTest() {
	arr := []int{1, 2, 3, 4, 5, 6, 7}
	rotate(arr, 3)
	fmt.Println(arr)
}

func rotate(nums []int, k int) {
	k = k % len(nums)
	rev(nums, 0, len(nums)-k)
	rev(nums, len(nums)-k, len(nums))
	rev(nums, 0, len(nums))
}

func rev(nums []int, i, end int) {
	j := end - 1
	for i < j {
		nums[i], nums[j] = nums[j], nums[i]

		i++
		j--
	}
}