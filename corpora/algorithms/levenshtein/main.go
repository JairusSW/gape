package main
import "fmt"
func editDist(a, b string) int {
	dp := make([]int, len(b)+1)
	for j := range dp { dp[j] = j }
	for i := 1; i <= len(a); i++ {
		prev := dp[0]; dp[0] = i
		for j := 1; j <= len(b); j++ {
			tmp := dp[j]
			cost := 1
			if a[i-1] == b[j-1] { cost = 0 }
			dp[j] = min(dp[j]+1, dp[j-1]+1, prev+cost)
			prev = tmp
		}
	}
	return dp[len(b)]
}
func main() {
	if editDist("kitten", "sitting") != 3 { panic("lev") }
	fmt.Println("OK: algorithms/levenshtein")
}
