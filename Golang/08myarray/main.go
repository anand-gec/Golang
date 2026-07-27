package main

import "fmt"

func main() {
	fmt.Println("Welcome to array in golangs")

	var fruitList [4]string

	fruitList[0]="Potato"
	fruitList[1]="Curd"
	fruitList[3]="Paneer"

	fmt.Println("Array List Create := ", fruitList)   // it will blank to alocate the fruitList[2] where not to define the any thing so it will be the blank and get a single space to it 
	
	fmt.Println("Array Length to be print := ", len(fruitList))


	var carsList  = [5]string {"BMW","Suzuki","Skoda"}

	fmt.Println("The carsList is :=",carsList)
	fmt.Println("The length of it := ",len(carsList))
}