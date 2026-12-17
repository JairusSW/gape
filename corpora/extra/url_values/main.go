package main
import ("fmt"; "net/url")
func main() {
	v := url.Values{}; v.Add("k", "1"); v.Add("k", "2"); if v.Encode() != "k=1&k=2" { panic(v.Encode()) }
	fmt.Println("OK: extra/url_values")
}
