package main
import "fmt"
type Node struct{ Val int; Next *Node }
func main() {
	var head *Node
	for i := 10; i >= 1; i-- { head = &Node{Val: i, Next: head} }
	sum := 0
	for p := head; p != nil; p = p.Next { sum += p.Val }
	if sum != 55 { panic("list") }
	fmt.Println("OK: basic/pointer_aliasing")
}
