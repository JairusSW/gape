package main
import "fmt"
func main() {
	m := [3][3]int{{6, 1, 1}, {4, -2, 5}, {2, 8, 7}}
	det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	if det != -306 { panic("det") }
	fmt.Println("OK: math/determinant_3x3")
}
