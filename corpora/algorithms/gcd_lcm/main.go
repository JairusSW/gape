package main
import "fmt"
func gcd(a, b int) int { for b != 0 { a, b = b, a%b }; return a }
func main() {
	if gcd(48, 18) != 6 || (48/gcd(48, 18))*18 != 144 { panic("gcd") }
	fmt.Println("OK: algorithms/gcd_lcm")
}
