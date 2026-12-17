package main
import ("bytes"; "encoding/csv"; "fmt")
func main() {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.WriteAll([][]string{{"os", "arch"}, {"linux", "amd64"}, {"darwin", "arm64"}})
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil || len(rows) != 3 || rows[2][1] != "arm64" { panic("csv") }
	fmt.Println("OK: stdlib/csv_roundtrip")
}
