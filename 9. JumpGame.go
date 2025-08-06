package main

import "fmt"

func canJumpDP(nums []int) bool {
	dp := make([]bool, len(nums))
	dp[len(nums)-1] = true

	for i := len(nums) - 2; i >= 0; i-- {
		for j := 1; j <= nums[i]; j++ {
			if dp[i+j] {
				dp[i] = true
				break
			}
		}
	}

	return dp[0]
}

func canJumpgreedy(nums []int) bool {
	last := len(nums) - 1

	for i := len(nums) - 2; i >= 0; i-- {
		if i+nums[i] >= last {
			last = i
		}
	}

	return last == 0
}

func jumpGameTest() {
	nums := []int{2, 3, 1, 1, 4}
	fmt.Println("DP Solution:", canJumpDP(nums))
	fmt.Println("Greedy Solution:", canJumpgreedy(nums))
}
