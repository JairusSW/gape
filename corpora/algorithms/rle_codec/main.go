package main
import ("bytes"; "fmt")
func encode(s []byte) []byte {
	var out bytes.Buffer
	for i := 0; i < len(s); {
		j := i + 1
		for j < len(s) && s[j] == s[i] && j-i < 255 { j++ }
		out.WriteByte(byte(j - i)); out.WriteByte(s[i]); i = j
	}
	return out.Bytes()
}
func decode(b []byte) []byte {
	var out bytes.Buffer
	for i := 0; i < len(b); i += 2 {
		for k := 0; k < int(b[i]); k++ { out.WriteByte(b[i+1]) }
	}
	return out.Bytes()
}
func main() {
	in := []byte("aaaaabbbccccccddddddddde")
	if !bytes.Equal(decode(encode(in)), in) { panic("rle") }
	fmt.Println("OK: algorithms/rle_codec")
}
