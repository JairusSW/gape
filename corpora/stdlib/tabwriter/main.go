package main
import ("bytes"; "fmt"; "strings"; "text/tabwriter")
func main() {
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "a\tb\ncdef\tg")
	_ = tw.Flush()
	if !strings.Contains(buf.String(), "a     b") { panic(buf.String()) }
	fmt.Println("OK: stdlib/tabwriter")
}
