package main

import "fmt"

func removeDuplicatesIITest() {
	nums := []int{1, 1, 1, 2, 2, 3}
	removeDuplicatesII(nums)
	fmt.Println(nums)
}

func removeDuplicatesII(nums []int) int {
	i, j := 0, 1
	for j < len(nums) {
		duplicates := 0
		for j < len(nums) && nums[j] == nums[j-1] {
			if duplicates == 0 {
				nums[i+1] = nums[j]
				duplicates = 1
				i++
			}
			j++
		}

		if j < len(nums) {
			nums[i+1] = nums[j]
			i++
			j++
		}
	}
	return i + 1
}