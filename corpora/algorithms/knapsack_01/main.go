package main
import "fmt"
func main() {
	w := []int{2, 3, 4, 5}
	v := []int{3, 4, 5, 6}
	const capW = 5
	dp := make([]int, capW+1)
	for i := range w {
		for c := capW; c >= w[i]; c-- { dp[c] = max(dp[c], dp[c-w[i]]+v[i]) }
	}
	if dp[capW] != 7 { panic("knapsack") }
	fmt.Println("OK: algorithms/knapsack_01")
}
