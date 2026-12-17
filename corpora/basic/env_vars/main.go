package main
import ("fmt"; "os")
func main() {
	os.Setenv("GAPE_CORPUS_TEST", "42")
	if os.Getenv("GAPE_CORPUS_TEST") != "42" { panic("env mismatch") }
	os.Unsetenv("GAPE_CORPUS_TEST")
	if _, ok := os.LookupEnv("GAPE_CORPUS_TEST"); ok { panic("still set") }
	fmt.Println("OK: basic/env_vars")
}
