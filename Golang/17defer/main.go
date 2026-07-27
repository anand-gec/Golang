package main

import (
	"fmt"

)

func main() {
	defer fmt.Println("World")
	defer fmt.Println("Vikash")
	defer fmt.Println("Kunj")
	fmt.Println("Hello")
	myDefer()
}

// world, Vikash, Kunj

func myDefer() {
	for i := 0; i < 5; i++ {
		defer fmt.Print(i)
	}
}