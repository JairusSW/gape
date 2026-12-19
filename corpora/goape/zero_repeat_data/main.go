package main
import "fmt"
var zeroTable = [1 << 20]byte{0: 1, (1 << 20) - 1: 2}
func main() {
	if zeroTable[0] != 1 || zeroTable[500000] != 0 || zeroTable[(1<<20)-1] != 2 { panic("zeros") }
	fmt.Println("OK: goape/zero_repeat_data")
}
