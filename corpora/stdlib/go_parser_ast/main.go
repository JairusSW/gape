package main
import ("fmt"; "go/parser"; "go/token")
func main() {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", "package p\nfunc F() int { return 1 }\n", 0)
	if err != nil || f.Name.Name != "p" || len(f.Decls) != 1 { panic("ast") }
	fmt.Println("OK: stdlib/go_parser_ast")
}
