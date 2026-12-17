package main
import ("encoding/binary"; "fmt")
func main() {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], 0x0102030405060708)
	if binary.BigEndian.Uint64(b[:]) != 0x0807060504030201 { panic("endian") }
	fmt.Println("OK: stdlib/binary_le_be")
}
