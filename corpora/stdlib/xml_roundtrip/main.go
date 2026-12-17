package main
import ("encoding/xml"; "fmt")
type Book struct { XMLName xml.Name `xml:"book"`; Title string `xml:"title"` }
func main() {
	b, err := xml.Marshal(Book{Title: "APE"})
	if err != nil { panic(err) }
	var out Book
	if err := xml.Unmarshal(b, &out); err != nil || out.Title != "APE" { panic("xml") }
	fmt.Println("OK: stdlib/xml_roundtrip")
}
