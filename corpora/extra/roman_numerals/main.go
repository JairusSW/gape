package main
import ("fmt")
func main() {
	vals := []int{1000,900,500,400,100,90,50,40,10,9,5,4,1}; syms := []string{"M","CM","D","CD","C","XC","L","XL","X","IX","V","IV","I"}; n, s := 1994, ""; for i, v := range vals { for n >= v { s += syms[i]; n -= v } }; if s != "MCMXCIV" { panic(s) }
	fmt.Println("OK: extra/roman_numerals")
}
