package main

import "fmt"

func main(){
	fmt.Println("Welcome to a class on pointer")

	// var ptr *int
	// fmt.Println("Value of pointer is ", ptr)

	myNumber := 23

	var ptr = &myNumber

	fmt.Println("Pointer's is too ", ptr, *ptr, &ptr) 

	*ptr = *ptr + 2
	fmt.Println("Next to be added of *ptr=*ptr+2 than call myNumber := ", myNumber)

}