package main
import ("fmt"; "github.com/JairusSW/go-ape/zipfs")
func main() {
	zfs, err := zipfs.Open()
	if err != nil { panic(err) }
	defer zfs.Close()
	ents, err := zfs.ReadDir(".go-ape")
	if err != nil || len(ents) == 0 { panic("readdir") }
	fmt.Println("OK: goape/zipfs_readdir")
}
