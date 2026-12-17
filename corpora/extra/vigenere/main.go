package main
import ("fmt")
func main() {
	pt, key := "ATTACKATDAWN", "LEMON"; ct := make([]byte, len(pt)); for i := range pt { ct[i] = byte((int(pt[i]-'A')+int(key[i%len(key)]-'A'))%26+'A') }; if string(ct) != "LXFOPVEFRNHR" { panic(string(ct)) }
	fmt.Println("OK: extra/vigenere")
}
