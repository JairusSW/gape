package main
import ("fmt"; "io"; "net")
func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { panic(err) }
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err != nil { return }
		defer c.Close()
		_, _ = io.Copy(c, c)
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil { panic(err) }
	_, _ = c.Write([]byte("tcp-echo"))
	_ = c.(*net.TCPConn).CloseWrite()
	got, err := io.ReadAll(c)
	_ = c.Close()
	if err != nil || string(got) != "tcp-echo" { panic("tcp") }
	fmt.Println("OK: sys/net_tcp_loopback")
}
