package main

import "fmt"

func main() {
	fmt.Println("Welcome to loops in golang")

	days := []string{"Sunda", "Monday", "Tuesday", "Wednesday", "Thrusday", "Friday", "Saturday"}

	fmt.Println(days)

	// for d := 0; d < len(days); d++ {
	// 	fmt.Println(days[d])
	// }


	// hare i is return the all the index value. 
	// for i := range days{
	// 	fmt.Println(days[i])
	// }

	// for _,  day := range days{
	// 	fmt.Printf("index is and value is %v\n", day)
	// }

	rougeValue := 1

	
	for rougeValue < 10 {

		if rougeValue ==2 {
			goto lco
		}

		if rougeValue ==5 {
			rougeValue++
			continue
		}
		fmt.Println("Value is : ",rougeValue)
		rougeValue++
	}

	lco:
		fmt.Println("Jumping at Learn Somthing New")

}