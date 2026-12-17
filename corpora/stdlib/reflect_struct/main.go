package main
import ("fmt"; "reflect")
type S struct { A int `tag:"x"`; B string `tag:"y"` }
func main() {
	t := reflect.TypeOf(S{})
	if t.NumField() != 2 || t.Field(0).Tag.Get("tag") != "x" { panic("reflect") }
	v := reflect.ValueOf(&S{A: 1}).Elem()
	v.FieldByName("A").SetInt(99)
	if v.Interface().(S).A != 99 { panic("reflect set") }
	fmt.Println("OK: stdlib/reflect_struct")
}
