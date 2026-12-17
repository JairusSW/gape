package main
import ("fmt"; "github.com/JairusSW/gape/zipfs")
func main() {
	zfs, err := zipfs.Open()
	if err != nil { panic(err) }
	defer zfs.Close()
	ents, err := zfs.ReadDir(".gape")
	if err != nil || len(ents) == 0 { panic("readdir") }
	fmt.Println("OK: gape/zipfs_readdir")
}
