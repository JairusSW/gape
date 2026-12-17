package main
import ("fmt")
func main() {
	type V struct{ a, b, c int }; less := func(x, y V) bool { if x.a != y.a { return x.a < y.a }; if x.b != y.b { return x.b < y.b }; return x.c < y.c }; if !less(V{1,2,3}, V{1,10,0}) { panic("semver") }
	fmt.Println("OK: extra/semver_compare")
}
