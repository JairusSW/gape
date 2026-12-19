package main
import ("fmt"; "os")
func main() {
	os.Setenv("GOAPE_CORPUS_TEST", "42")
	if os.Getenv("GOAPE_CORPUS_TEST") != "42" { panic("env mismatch") }
	os.Unsetenv("GOAPE_CORPUS_TEST")
	if _, ok := os.LookupEnv("GOAPE_CORPUS_TEST"); ok { panic("still set") }
	fmt.Println("OK: basic/env_vars")
}
