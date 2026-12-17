package main
import ("fmt"; "os"; "github.com/JairusSW/gape/zipfs")
func main() {
	if err := os.Chdir(os.TempDir()); err != nil { panic(err) }
	zfs, err := zipfs.Open()
	if err != nil { panic(err) }
	defer zfs.Close()
	if _, err := zfs.Stat(".gape/manifest.json"); err != nil { panic(err) }
	fmt.Println("OK: gape/zipfs_after_chdir")
}
