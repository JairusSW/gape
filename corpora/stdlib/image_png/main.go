package main
import ("bytes"; "fmt"; "image"; "image/color"; "image/png")
func main() {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(3, 4, color.RGBA{255, 0, 128, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil { panic(err) }
	dec, err := png.Decode(&buf)
	if err != nil || dec.Bounds().Dx() != 8 { panic("png") }
	fmt.Println("OK: stdlib/image_png")
}
