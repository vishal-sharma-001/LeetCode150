package main

import "fmt"

func majorityElementTests() {
	nums := []int{2,2,1,1,1,2,2}
	fmt.Println(majorityElement(nums))
}

func majorityElement(nums []int) int {
	ans := nums[0]
	count := 0
	for _, val := range nums {
		if count == 0 {
			ans = val
		}

		if ans == val {
			count++
		} else {
			count--
		}
	}
	return ans
}