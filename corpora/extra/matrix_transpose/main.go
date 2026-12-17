package main
import ("fmt")
func main() {
	m := [2][3]int{{1,2,3},{4,5,6}}; var t [3][2]int; for i := 0; i < 2; i++ { for j := 0; j < 3; j++ { t[j][i] = m[i][j] } }; if t[2][1] != 6 { panic("tr") }
	fmt.Println("OK: extra/matrix_transpose")
}
