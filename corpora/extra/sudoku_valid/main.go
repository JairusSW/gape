package main
import ("fmt")
func main() {
	row := [9]int{5,3,4,6,7,8,9,1,2}; var seen [10]bool; for _, x := range row { if seen[x] { panic("dup") }; seen[x] = true }
	fmt.Println("OK: extra/sudoku_valid")
}
