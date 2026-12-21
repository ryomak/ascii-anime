// Browser example: pass a character array and colors, and the page draws them.
//
//	GOOS=js GOARCH=wasm go build -o main.wasm .
package main

import (
	"fmt"

	"github.com/ryomak/ascii-anime/display"
	"github.com/ryomak/ascii-anime/frame"
)

func main() {
	rows := []string{
		"############",
		"#          #",
		"#  ASCII   #",
		"#  GRID    #",
		"#          #",
		"############",
	}
	red := frame.Hex(0xff3355)
	cyan := frame.Hex(0x33ddff)
	gold := frame.Hex(0xffcc33)
	white := frame.Hex(0xffffff)
	colors := make([][]frame.RGB, len(rows))
	for y, row := range rows {
		colors[y] = make([]frame.RGB, len([]rune(row)))
		for x, ch := range row {
			switch {
			case ch == '#':
				colors[y][x] = red
			case y == 2:
				colors[y][x] = cyan
			case y == 3:
				colors[y][x] = gold
			default:
				colors[y][x] = white
			}
		}
	}
	if err := display.ShowGrid(rows, colors); err != nil {
		fmt.Println(err)
	}
	select {}
}
