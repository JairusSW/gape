package main
import ("fmt"; "io"; "net"; "net/http")
func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { panic(err) }
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "http-ok:"+r.URL.Path)
	})}
	go srv.Serve(ln)
	defer srv.Close()
	resp, err := http.Get("http://" + ln.Addr().String() + "/ping")
	if err != nil { panic(err) }
	b, _ := io.ReadAll(resp.Body); _ = resp.Body.Close()
	if string(b) != "http-ok:/ping" { panic(string(b)) }
	fmt.Println("OK: sys/http_loopback")
}
