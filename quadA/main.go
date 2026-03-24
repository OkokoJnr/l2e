package main

import (
	"strconv"
	"os"
	"fmt"
)

func main() {
	args := os.Args[1:]
	if len(args) != 2{
		return
	}
	x,err1 := strconv.Atoi(args[0])
	y,err2 := strconv.Atoi(args[1])
	if err1 != nil || err2 != nil {
		return
	}
	fmt.Println(QuadA(x, y))
}