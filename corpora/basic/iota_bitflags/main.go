package main
import "fmt"
type Perm uint8
const (
	Read Perm = 1 << iota
	Write
	Exec
)
func main() {
	p := Read | Exec
	if p&Read == 0 || p&Write != 0 || p&Exec == 0 { panic("flags") }
	fmt.Println("OK: basic/iota_bitflags")
}
