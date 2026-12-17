package main
import ("fmt"; "net/netip")
func main() {
	p := netip.MustParsePrefix("10.0.0.0/8")
	if !p.Contains(netip.MustParseAddr("10.1.2.3")) || p.Contains(netip.MustParseAddr("192.168.1.1")) { panic("netip") }
	fmt.Println("OK: stdlib/net_netip")
}
