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
	fmt.Println(`__        __   _                            _        `)
	fmt.Println(`\ \      / /__| | ___ ___  _ __ ___   ___  | |_ ___  `)
	fmt.Println(` \ \ /\ / / _ \ |/ __/ _ \| '_ ' _ \ / _ \ | __/ _ \ `)
	fmt.Println(`  \ V  V /  __/ | (_| (_) | | | | | |  __/ | || (_) |`)
	fmt.Println(`  _\_/\_/ \___|_|\___\___/|_| |_| |_|\___|_ \__\___/ `)
	fmt.Println(` / ___| ___  _ ____      ____ _ _   _ ___| | |       `)
	fmt.Println(`| |  _ / _ \| '_ \ \ /\ / / _' | | | / __| | |       `)
	fmt.Println(`| |_| | (_) | | | \ V  V / (_| | |_| \__ \_|_|       `)
	fmt.Println(` \____|\___/|_| |_|\_/\_/ \__,_|\__, |___(_|_)       `)
	fmt.Println(`                                |___/                `)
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
	veeder := bufio.NewReader(os.Stdin)
	ruleintBB := 3
	ruleintSS := 23
	speedd := 1.0
	fmt.Print("Choose amount of neighbors to cause birth (0-8, 23 is two and three, not twenty-three, default is 3): ")
	rulestringB, _ := veeder.ReadString('\n')
	rulestringB = strings.TrimSpace(rulestringB)
	fmt.Print("Choose amount of neighbors to survive (default is 23): ")
	rulestringS, _ := veeder.ReadString('\n')
	rulestringS = strings.TrimSpace(rulestringS)
	ruleintB, errB := strconv.Atoi(rulestringB)
	ruleintS, errS := strconv.Atoi(rulestringS)
	fmt.Printf("Rulestring selected: B%v/S%v\n", rulestringB, rulestringS)
	ruleslicedS := parse(ruleintS)
	ruleslicedB := parse(ruleintB)
	fmt.Print("Choose speed (default is 1): ")
	speedstring, _ := veeder.ReadString('\n')
	speedstring = strings.TrimSpace(speedstring)
	speed, errP := strconv.ParseFloat(speedstring, 32)
	if errB != nil {
		ruleslicedB = parse(ruleintBB)
	}
	if errS != nil {
		ruleslicedS = parse(ruleintSS)
	}
	if errP != nil {
		speed = speedd
	}
	speedo := float64(speed)
	board = randomize(board)
	screen.Clear()
	for i := 0; ; i++ {
		fmt.Println("\n")
		if i > 10000 {
			break
		}
	}
	iterate(board, ruleslicedS, ruleslicedB, speedo)
}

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
