package main

import (
	"fmt"
	"time"

	"github.com/fatih/color"
	"github.com/inancgumus/screen"
)

func iterate(board [20][20]string, sliceS, sliceB []int, speed float64) {
	var bloop [][20][20]string
	c := color.New(color.FgHiCyan)
	for i := 0; ; i++ {
		ford := board
		for row := 0; row < 20; row++ {
			for col := 0; col < 20; col++ {
				blink := 0
				switch {
				case col == 0 && row == 0: /* top left iirc */
					// nothing - 1
					if board[col+1][row+1] == "o" {
						blink++
					}
					if board[col][row+1] == "o" {
						blink++
					}
					if board[col+1][row] == "o" {
						blink++
					}
				case col == 19 && row == 0: /* top right? */
					// no col + or row -
					if board[col-1][row] == "o" {
						blink++
					}
					if board[col-1][row+1] == "o" {
						blink++
					}
					if board[col][row+1] == "o" {
						blink++
					}
				case col == 19 && row == 19: /*bottom right*/
					// nothing + 1
					if board[col-1][row-1] == "o" {
						blink++
					}
					if board[col][row-1] == "o" {
						blink++
					}
					if board[col-1][row] == "o" {
						blink++
					}
				case col == 0 && row == 19:
					// no col - 1, and no row + 1
					if board[col+1][row-1] == "o" {
						blink++
					}
					if board[col][row-1] == "o" {
						blink++
					}
					if board[col+1][row] == "o" {
						blink++
					}
				case col == 0:
					// no col - 1
					if board[col+1][row] == "o" {
						blink++
					}
					if board[col+1][row+1] == "o" {
						blink++
					}
					if board[col+1][row-1] == "o" {
						blink++
					}
					if board[col][row+1] == "o" {
						blink++
					}
					if board[col][row-1] == "o" {
						blink++
					}
				case row == 0:
					// no row -
					if board[col+1][row+1] == "o" {
						blink++
					}
					if board[col+1][row] == "o" {
						blink++
					}
					if board[col-1][row+1] == "o" {
						blink++
					}
					if board[col-1][row] == "o" {
						blink++
					}
					if board[col][row+1] == "o" {
						blink++
					}
				case col == 19:
					// no col +
					if board[col-1][row] == "o" {
						blink++
					}
					if board[col-1][row+1] == "o" {
						blink++
					}
					if board[col-1][row-1] == "o" {
						blink++
					}
					if board[col][row+1] == "o" {
						blink++
					}
					if board[col][row-1] == "o" {
						blink++
					}
				case row == 19:
					// no row +
					if board[col+1][row-1] == "o" {
						blink++
					}
					if board[col+1][row] == "o" {
						blink++
					}
					if board[col-1][row-1] == "o" {
						blink++
					}
					if board[col-1][row] == "o" {
						blink++
					}
					if board[col][row-1] == "o" {
						blink++
					}
				default:
					if board[col][row-1] == "o" {
						blink++
					}
					if board[col-1][row-1] == "o" {
						blink++
					}
					if board[col-1][row] == "o" {
						blink++
					}
					if board[col-1][row+1] == "o" {
						blink++
					}
					if board[col][row+1] == "o" {
						blink++
					}
					if board[col+1][row+1] == "o" {
						blink++
					}
					if board[col+1][row] == "o" {
						blink++
					}
					if board[col+1][row-1] == "o" {
						blink++
					}
				}
				survives := false
				born := false
				for sss := range sliceS {
					if board[col][row] == "o" {
						if blink == sliceS[sss] {
							survives = true
						}
					}
				}
				if !survives {
					ford[col][row] = "*"
				}
				for bbb := range sliceB {
					if board[col][row] == "*" {
						if blink == sliceB[bbb] {
							born = true
						}
						if born {
							ford[col][row] = "o"
						}
					}
				}
			}
		}
		if ford == board {
			stink := 0
			for col := 0; col < 20; col++ {
				for row := 0; row < 20; row++ {
					if board[col][row] == "o" {
						stink++
					}
				}
			}
			if stink >= 1 {
				fmt.Printf("Stagnant life detected! this game lasted: %v generations\n", i)
			} else {
				fmt.Printf("No life detected! this game lasted: %v generations\n", i)
			}
			break
		}
		sloop := board
		pppp := false
		for poops := range bloop {
			if bloop[poops] == sloop {
				fmt.Printf("Repeating life detected! this game lasted: %v generations\n", i)
				pppp = true
			}
		}
		if pppp {
			break
		}
		bloop = append(bloop, board)
		board = ford
		lord := board
		shtick := speed * float64(time.Second)
		blook := time.Duration(shtick)
		// time.Sleep(blook)
		screen.Clear()
		for col := 0; col < 20; col++ {
			for row := 0; row < 20; row++ {
				if board[col][row] == "o" {
					lord[col][row] = c.Sprint(lord[col][row])
				}
			}
			fmt.Println(lord[col])
		}
		time.Sleep(blook)
	}
}
