package main
import ("crypto/sha1"; "encoding/hex"; "fmt")
func main() {
	s := sha1.Sum([]byte("abc")); if hex.EncodeToString(s[:]) != "a9993e364706816aba3e25717850c26c9cd0d89d" { panic("sha1") }
	fmt.Println("OK: extra/sha1_digest")
}
