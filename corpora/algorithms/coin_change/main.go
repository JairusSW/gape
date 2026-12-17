package main
import "fmt"
func main() {
	coins := []int{1, 5, 10, 25}
	const amt = 63
	dp := make([]int, amt+1)
	for i := 1; i <= amt; i++ { dp[i] = 1 << 20 }
	for _, c := range coins {
		for i := c; i <= amt; i++ { dp[i] = min(dp[i], dp[i-c]+1) }
	}
	if dp[amt] != 6 { panic("coins") }
	fmt.Println("OK: algorithms/coin_change")
}
