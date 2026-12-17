package main
import ("fmt")
func main() {
	s := "abcxyz"; out := make([]byte, len(s)); for i := range s { out[i] = byte((int(s[i]-'a')+3)%26+'a') }; if string(out) != "defabc" { panic("caesar") }
	fmt.Println("OK: extra/caesar_cipher")
}
