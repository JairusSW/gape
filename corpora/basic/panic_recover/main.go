package main
import "fmt"
func safeDiv(a, b int) (res int, err error) {
	defer func() {
		if r := recover(); r != nil { err = fmt.Errorf("recovered: %v", r) }
	}()
	return a / b, nil
}
func main() {
	if _, err := safeDiv(10, 0); err == nil { panic("expected err") }
	if v, err := safeDiv(10, 2); err != nil || v != 5 { panic("expected 5") }
	fmt.Println("OK: basic/panic_recover")
}
