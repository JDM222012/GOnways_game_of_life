package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/inancgumus/screen"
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
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "★", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "★", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "★", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
		{"☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆", "☆"},
	}
	veeder := bufio.NewReader(os.Stdin)
	ruleintBB := 3
	ruleintSS := 23
	speedd := 1.0
	var speedo float64
	var ruleslicedB []int
	var ruleslicedS []int
	fang := checkForCLI()
	if fang != 2 {
		fmt.Print("Choose amount of neighbors to cause birth (0-8, 23 is two and three, not twenty-three, default is 3): ")
		rulestringB, _ := veeder.ReadString('\n')
		rulestringB = strings.TrimSpace(rulestringB)
		fmt.Print("Choose amount of neighbors to survive (default is 23): ")
		rulestringS, _ := veeder.ReadString('\n')
		rulestringS = strings.TrimSpace(rulestringS)
		ruleintB, errB := strconv.Atoi(rulestringB)
		ruleintS, errS := strconv.Atoi(rulestringS)
		fmt.Print("Choose speed (default is 1): ")
		speedstring, _ := veeder.ReadString('\n')
		speedstring = strings.TrimSpace(speedstring)
		speed, errP := strconv.ParseFloat(speedstring, 32)
		if errB != nil {
			ruleintB = ruleintBB
		}
		if errS != nil {
			ruleintS = ruleintSS
		}
		ruleslicedS = parse(ruleintS)
		ruleslicedB = parse(ruleintB)
		if errP != nil {
			speed = speedd
		}
		speedo = speed
		if speedstring == "" {
			speedstring = "1"
		}
		fmt.Printf("Rulestring selected: B%v/S%v\nSpeed selected: %v\n", ruleintB, ruleintS, speedstring)
	} else {
		ruleslicedB = parse(ruleintBB)
		ruleslicedS = parse(ruleintSS)
		speedo = float64(speedd)
		fmt.Println("Rulestring selected: B3/S23\nSpeed selected: 1")
	}
	// speedo := float64(speed)
	time.Sleep(2 * time.Second)
	// board = randomize(board)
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
				board[col][row] = "★"
			} else {
				board[col][row] = "☆"
			}
		}
	}
	return board
}
