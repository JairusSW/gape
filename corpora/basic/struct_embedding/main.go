package main
import "fmt"
type Base struct{ ID int }
func (b Base) Tag() string { return fmt.Sprintf("id=%d", b.ID) }
type Child struct{ Base; Name string }
func main() {
	c := Child{Base: Base{ID: 7}, Name: "gape"}
	if c.Tag() != "id=7" || c.Name != "gape" { panic("embed") }
	fmt.Println("OK: basic/struct_embedding")
}
