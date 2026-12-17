package main
import ("cmp"; "fmt")
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if v < lo { return lo }
	if v > hi { return hi }
	return v
}
func main() {
	if Clamp(15, 0, 10) != 10 || Clamp(-3, 0, 10) != 0 || Clamp("m", "a", "z") != "m" { panic("clamp") }
	fmt.Println("OK: basic/generics_constraints")
}
