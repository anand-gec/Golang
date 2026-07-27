package main

import "fmt"

func main() {
	fmt.Println("Welcome fuction in golang... ")
	greeter()

	result := adder(3, 5)
	fmt.Println("Result is : ", result)

	proRes, mymessage := proAdder(2, 5, 8, 4)
	fmt.Println("Pro result is:", proRes)
	fmt.Println("Pro Message is:", mymessage)

}

func adder(valOne int, valTwo int) int {
	return valOne + valTwo
}

func proAdder(values ...int) (int, string) {
	total := 0

	for _, val := range values {
		total += val
	}

	return total, "Hi proResul function"
}

func greeter() {
	fmt.Println("Namaste by Anand.")
}
