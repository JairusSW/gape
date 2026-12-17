package main
import ("errors"; "fmt")
var errBase = errors.New("base")
type customErr struct{ code int }
func (e *customErr) Error() string { return fmt.Sprintf("code %d", e.code) }
func main() {
	e := errors.Join(fmt.Errorf("wrap: %w", errBase), &customErr{code: 99})
	if !errors.Is(e, errBase) { panic("is") }
	var ce *customErr
	if !errors.As(e, &ce) || ce.code != 99 { panic("as") }
	fmt.Println("OK: basic/errors_wrap")
}
