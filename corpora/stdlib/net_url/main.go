package main
import ("fmt"; "net/url")
func main() {
	u, err := url.Parse("https://example.com:8443/api/v1?k=v&n=2#top")
	if err != nil || u.Hostname() != "example.com" || u.Port() != "8443" || u.Query().Get("k") != "v" { panic("url") }
	fmt.Println("OK: stdlib/net_url")
}
