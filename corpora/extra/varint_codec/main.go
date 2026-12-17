package main
import ("encoding/binary"; "fmt")
func main() {
	var b [10]byte; n := binary.PutUvarint(b[:], 300000); v, m := binary.Uvarint(b[:n]); if m != n || v != 300000 { panic("varint") }
	fmt.Println("OK: extra/varint_codec")
}
