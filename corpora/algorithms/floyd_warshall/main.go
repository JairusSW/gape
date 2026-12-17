package main
import "fmt"
func main() {
	const inf = 1 << 20
	d := [4][4]int{{0, 3, inf, 7}, {8, 0, 2, inf}, {5, inf, 0, 1}, {2, inf, inf, 0}}
	for k := 0; k < 4; k++ {
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if d[i][k]+d[k][j] < d[i][j] { d[i][j] = d[i][k] + d[k][j] }
			}
		}
	}
	if d[0][3] != 6 || d[1][0] != 5 { panic("fw") }
	fmt.Println("OK: algorithms/floyd_warshall")
}
