package main
import ("fmt"; "net")
func main() {
	srv, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil { panic(err) }
	defer srv.Close()
	go func() {
		var buf [64]byte
		n, addr, err := srv.ReadFrom(buf[:])
		if err == nil { _, _ = srv.WriteTo(buf[:n], addr) }
	}()
	c, err := net.Dial("udp", srv.LocalAddr().String())
	if err != nil { panic(err) }
	defer c.Close()
	_, _ = c.Write([]byte("udp-ok"))
	var buf [64]byte
	n, err := c.Read(buf[:])
	if err != nil || string(buf[:n]) != "udp-ok" { panic("udp") }
	fmt.Println("OK: sys/net_udp_loopback")
}
