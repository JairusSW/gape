package main
import ("encoding/json"; "fmt")
type Item struct { ID int `json:"id"`; Tags []string `json:"tags"` }
func main() {
	in := Item{ID: 7, Tags: []string{"go", "ape"}}
	b, err := json.Marshal(in)
	if err != nil { panic(err) }
	var out Item
	if err := json.Unmarshal(b, &out); err != nil || out.ID != 7 || len(out.Tags) != 2 { panic("json") }
	fmt.Println("OK: stdlib/json_roundtrip")
}
