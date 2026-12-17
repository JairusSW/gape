package main
import ("fmt"; "time")
func main() {
	d, err := time.ParseDuration("1h30m"); if err != nil || d != 90*time.Minute { panic("dur") }
	fmt.Println("OK: extra/time_duration")
}
