package main
import ("fmt"; "time")
func main() {
	t, err := time.Parse(time.RFC3339, "2026-12-17T12:00:00Z")
	if err != nil || t.Year() != 2026 || t.Month() != time.December { panic("time") }
	if t.Add(2*time.Hour).Hour() != 14 { panic("add") }
	fmt.Println("OK: stdlib/time_parse")
}
