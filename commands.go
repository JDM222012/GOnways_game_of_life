package main

import (
	"fmt"
	"os"
)

func checkForCLI() int {
	if len(os.Args) != 1 {
		if os.Args[1] == "-h" || os.Args[1] == "--help" {
			fmt.Println("Conways game of life simulator written in Golang")
			fmt.Print("\n")
			fmt.Println("-h   --help: print this message")
			fmt.Println("-d   --default: use default configuration (B3/S23; Speed: 1)")
			os.Exit(0)
			return 1
		} else if os.Args[1] == "-d" || os.Args[1] == "--default" {
			return 2
		}
	}
	return 0
}
