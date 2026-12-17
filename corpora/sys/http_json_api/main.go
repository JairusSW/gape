package main
import ("bytes"; "encoding/json"; "fmt"; "net"; "net/http")
func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil { panic(err) }
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]int
		_ = json.NewDecoder(r.Body).Decode(&req)
		_ = json.NewEncoder(w).Encode(map[string]int{"sum": req["a"] + req["b"]})
	})}
	go srv.Serve(ln)
	defer srv.Close()
	resp, err := http.Post("http://"+ln.Addr().String(), "application/json", bytes.NewBufferString(`{"a":17,"b":25}`))
	if err != nil { panic(err) }
	var out map[string]int
	_ = json.NewDecoder(resp.Body).Decode(&out); _ = resp.Body.Close()
	if out["sum"] != 42 { panic("api") }
	fmt.Println("OK: sys/http_json_api")
}
