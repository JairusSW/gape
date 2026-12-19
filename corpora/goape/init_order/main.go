package main
import "fmt"
var seq []int
func init() { seq = append(seq, 1) }
func init() { seq = append(seq, 2) }
func main() {
	if len(seq) != 2 || seq[0] != 1 || seq[1] != 2 { panic("init") }
	fmt.Println("OK: goape/init_order")
}
