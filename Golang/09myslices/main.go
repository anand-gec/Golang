package main

import (
	"fmt"
	// "sort"
)

func main(){
	fmt.Println("Welcome to the slices..")

	var fruitList = []string{"Apple","Mango","Lichi"}
	fmt.Printf("Type of fruitList is %T\n ", fruitList )

	fruitList = append(fruitList, "Guava","Pumpkin")
	fmt.Println(fruitList)

	fruitList = append(fruitList[1:2])  //that maens we cont to value is 0 null than 1 is print than 2 is end like it not be to print 
	fmt.Println(fruitList)

	highScore := make([]int, 4)

	highScore[0] = 234
	highScore[1] = 957
	highScore[2] = 476
	highScore[3] = 845

	highScore = append(highScore, 634, 365, 598)
	// fmt.Println(highScore)

	
	// fmt.Println(sort.IntsAreSorted(highScore)) //to check it will short or not
	// sort.Ints(highScore) //methods to low to high value printed 
	// fmt.Println("After the Shorte value ")
	// fmt.Println(highScore)
	
	//how to remove value from slice based on index

	var courses = []string{"reacts","javaScripts","MongoDB","Golang","FastAPI"}
	fmt.Println(courses)
	var index int = 1
	courses = append(courses[:index], courses[index+1:]...)   //used for deleting functions
	fmt.Println(courses)
}



	