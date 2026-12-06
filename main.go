package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	// "log"

	"github.com/fatih/color"
	"github.com/inancgumus/screen"
	// "github.com/mattn/go-tty/v2"
)

func main() {
	board := [20][20]string{
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
		{"*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*", "*"},
	}
	//printboard(board)
	veeder := bufio.NewReader(os.Stdin)
	fmt.Print("Choose amount of neighbors to cause birth (0-8, 23 is two and three, not twenty-three, type 3 for the default): ")
	rulestringB, _ := veeder.ReadString('\n')
	rulestringB = strings.TrimSpace(rulestringB)
	fmt.Print("Choose amount of neighbors to survive (type 23 for the default): ")
	rulestringS, _ := veeder.ReadString('\n')
	rulestringS = strings.TrimSpace(rulestringS)
	ruleintB, _ := strconv.Atoi(rulestringB)
	ruleintS, _ := strconv.Atoi(rulestringS)
	fmt.Printf("Rulestring selected: B%v/S%v\n", rulestringB, rulestringS)
	ruleslicedS := parse(ruleintS)
	ruleslicedB := parse(ruleintB)
	board = randomize(board)
	iterate(board, ruleslicedS, ruleslicedB)
}

/* func printboard(board [20][20]string) {
	for row := 0; row < 20; row++ {
		for col := 0; col < 20; col++ {
			fmt.Print(board[col][row], " ")
		}
		fmt.Print("\n")
	}
} */

func parse(B int) []int {
	slice := []int{}
	for B > 0 {
		slice = append(slice, B%10)
		B /= 10
	}

	result := []int{}
	for i := range slice {
		result = append(result, slice[len(slice)-1-i])
	}
	return result
}

func randomize(board [20][20]string) [20][20]string {
	for row := 0; row < 20; row++ {
		for col := 0; col < 20; col++ {
			bling := rand.Intn(2)
			if bling == 1 {
				board[col][row] = "o"
			} else {
				board[col][row] = "*"
			}
		}
	}
	return board
}

func iterate(board [20][20]string, sliceS, sliceB []int) {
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
		board = ford
		lord := board
		time.Sleep(1 * time.Second)
		screen.Clear()
		// for row := 0; row < 20; row++ {
		for col := 0; col < 20; col++ {
			for row := 0; row < 20; row++ {
				if board[col][row] == "o" {
					lord[col][row] = c.Sprint(lord[col][row])
				}
			}
			fmt.Println(lord[col])
		}
		//}
	}
}
