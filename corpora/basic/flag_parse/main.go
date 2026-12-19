package main
import ("flag"; "fmt")
func main() {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	n := fs.Int("n", 1, "count")
	s := fs.String("name", "", "name")
	v := fs.Bool("v", false, "verbose")
	if err := fs.Parse([]string{"-n", "42", "-name=go-ape", "-v", "extra"}); err != nil { panic(err) }
	if *n != 42 || *s != "go-ape" || !*v || fs.Arg(0) != "extra" { panic("flag") }
	fmt.Println("OK: basic/flag_parse")
}
