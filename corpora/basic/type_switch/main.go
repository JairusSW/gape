package main
import "fmt"
func classify(x any) string {
	switch v := x.(type) {
	case int: return fmt.Sprintf("i:%d", v)
	case string: return "s:" + v
	case bool: return fmt.Sprintf("b:%v", v)
	default: return "other"
	}
}
func main() {
	if classify(7) != "i:7" || classify("hi") != "s:hi" || classify(true) != "b:true" || classify(3.14) != "other" {
		panic("classify")
	}
	fmt.Println("OK: basic/type_switch")
}
