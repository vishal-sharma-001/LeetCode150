package main

import (
	"fmt"
	"math"
)

func jumpGameIITest() {
	nums := []int{2, 3, 1, 1, 4}
	fmt.Println("DP Solution:", jumpIIDP(nums))
	fmt.Println("Greedy Solution:", jumpIIGreedy(nums))
}

func jumpIIGreedy(nums []int) int {
	jumps := 0
	curEnd := 0
	farthest := 0

	for i := 0; i < len(nums)-1; i++ {
		farthest = max(farthest, i+nums[i])

		if i == curEnd {
			jumps++
			curEnd = farthest
		}
	}

	return jumps
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func jumpIIDP(nums []int) int {
	dp := make([]int, len(nums))

	for i := len(nums) - 2; i >= 0; i-- {
		minJumps := math.MaxInt32
		if nums[i] == 0 {
			dp[i] = minJumps
			continue
		}

		for j := 1; j <= nums[i]; j++ {
			if i+j >= len(nums)-1 {
				minJumps = 0
				break
			} else {
				minJumps = min(minJumps, dp[i+j])
			}
		}

		dp[i] = minJumps + 1
	}
	return dp[0]
}

func min(i, j int) int {
	if i > j {
		return j
	} else {
		return i
	}
}
