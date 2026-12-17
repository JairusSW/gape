package main
import ("container/ring"; "fmt")
func main() {
	r := ring.New(5)
	for i := 1; i <= 5; i++ { r.Value = i; r = r.Next() }
	sum := 0
	r.Do(func(v any) { sum += v.(int) })
	if sum != 15 { panic("ring") }
	fmt.Println("OK: stdlib/container_ring")
}
