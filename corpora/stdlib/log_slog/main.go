package main
import ("bytes"; "fmt"; "log/slog"; "strings")
func main() {
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, nil))
	l.Info("boot", "version", 2)
	if !strings.Contains(buf.String(), `"msg":"boot"`) || !strings.Contains(buf.String(), `"version":2`) { panic(buf.String()) }
	fmt.Println("OK: stdlib/log_slog")
}
