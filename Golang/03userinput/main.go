package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	welcome := ("Welcome to user input")
	fmt.Println(welcome)

	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter some message in Rating")

	// comma ok // err ok

	input, _ := reader.ReadString('\n')
	fmt.Println("Thank You ..", input)
	fmt.Printf("Type of Rating is %T", input)

}
