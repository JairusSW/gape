package main
import "fmt"
func kmp(text, pat string) int {
	pi := make([]int, len(pat))
	for i, j := 1, 0; i < len(pat); i++ {
		for j > 0 && pat[i] != pat[j] { j = pi[j-1] }
		if pat[i] == pat[j] { j++ }
		pi[i] = j
	}
	for i, j := 0, 0; i < len(text); i++ {
		for j > 0 && text[i] != pat[j] { j = pi[j-1] }
		if text[i] == pat[j] { j++ }
		if j == len(pat) { return i - j + 1 }
	}
	return -1
}
func main() {
	if kmp("ababcabcabababd", "ababd") != 10 { panic("kmp") }
	fmt.Println("OK: algorithms/kmp_search")
}
