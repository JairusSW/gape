package main
import ("fmt")
func main() {
	d := "79927398713"; sum := 0; alt := false; for i := len(d)-1; i >= 0; i-- { n := int(d[i]-'0'); if alt { n *= 2; if n > 9 { n -= 9 } }; sum += n; alt = !alt }; if sum%10 != 0 { panic("luhn") }
	fmt.Println("OK: extra/luhn_check")
}
