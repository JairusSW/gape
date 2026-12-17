package main
import ("fmt")
func main() {
	g := [3][3]int{{0,1,0},{0,1,0},{0,1,0}}; var n [3][3]int; for r := 0; r < 3; r++ { for c := 0; c < 3; c++ { cnt := 0; for dr := -1; dr <= 1; dr++ { for dc := -1; dc <= 1; dc++ { if (dr != 0 || dc != 0) && r+dr >= 0 && r+dr < 3 && c+dc >= 0 && c+dc < 3 { cnt += g[r+dr][c+dc] } } }; if cnt == 3 || (g[r][c] == 1 && cnt == 2) { n[r][c] = 1 } } }; if n[1][0] != 1 || n[1][2] != 1 || n[0][1] != 0 { panic("gol") }
	fmt.Println("OK: extra/game_of_life_blinker")
}
