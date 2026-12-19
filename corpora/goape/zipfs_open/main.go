package main
import ("fmt"; "github.com/JairusSW/go-ape/zipfs")
func main() {
	zfs, err := zipfs.Open()
	if err != nil { panic(err) }
	defer zfs.Close()
	b, err := zfs.ReadFile(".go-ape/manifest.json")
	if err != nil || len(b) == 0 { panic("manifest") }
	fmt.Println("OK: goape/zipfs_open")
}
