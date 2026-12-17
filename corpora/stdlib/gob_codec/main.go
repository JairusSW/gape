package main
import ("bytes"; "encoding/gob"; "fmt")
type Msg struct{ A int; B string }
func main() {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(Msg{42, "gob"}); err != nil { panic(err) }
	var m Msg
	if err := gob.NewDecoder(&buf).Decode(&m); err != nil || m.A != 42 || m.B != "gob" { panic("gob") }
	fmt.Println("OK: stdlib/gob_codec")
}
