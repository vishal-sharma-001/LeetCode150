package main

import "fmt"

func maxProfitII(prices []int) int {
	ans := 0
	for i := 1; i < len(prices); i++ {
		p := prices[i] - prices[i-1]

		if p > 0 {
			ans += p
		}
	}
	return ans
}

func bestTimeToByAndSellStocksIITest() {
	prices := []int{7, 1, 5, 3, 6, 4}
	fmt.Println(maxProfitII(prices))
}
