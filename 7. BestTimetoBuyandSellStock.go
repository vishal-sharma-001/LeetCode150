package main

import (
	"fmt"
	"math"
)

func BestTimeToByAndSellStocks() {
	testPrices := []int{7, 1, 5, 3, 6, 4}
	fmt.Println(maxProfit(testPrices))
}

func maxProfit(prices []int) int {
	min := float64(prices[0])
	profit := 0.0
	for i := 1; i < len(prices); i++ {
		min = math.Min(min, float64(prices[i]))
		profit = math.Max(profit, float64(prices[i])-min)
	}
	return int(profit)
}

func bestTimeToByAndSellStocksTest() {
	prices := []int{7, 1, 5, 3, 6, 4}
	fmt.Println(maxProfit(prices))
}
