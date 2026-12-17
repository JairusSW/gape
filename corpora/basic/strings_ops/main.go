package main
import ("fmt"; "strings")
func main() {
	s := strings.Join([]string{"go", "ape", "portable"}, "-")
	if !strings.Contains(s, "ape") || strings.Count(s, "-") != 2 { panic(s) }
	if strings.ToUpper(strings.ReplaceAll(s, "-", "_")) != "GO_APE_PORTABLE" { panic(s) }
	fmt.Println("OK: basic/strings_ops")
}
