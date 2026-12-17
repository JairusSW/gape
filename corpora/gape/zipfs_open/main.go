package main
import ("fmt"; "github.com/JairusSW/gape/zipfs")
func main() {
	zfs, err := zipfs.Open()
	if err != nil { panic(err) }
	defer zfs.Close()
	b, err := zfs.ReadFile(".gape/manifest.json")
	if err != nil || len(b) == 0 { panic("manifest") }
	fmt.Println("OK: gape/zipfs_open")
}
