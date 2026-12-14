package main

import (
	"fmt"
	"os"
)



func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("Hello empty world!")
		return
	}

	fmt.Println("You typed:", args)
}