package main

 import "fmt"

func main() {
	fmt.Println("Map in Golang")
			//     keywords key   value   in the form 
	languages := make(map[string]string)

	languages["JS"] = "JavaScript"
	languages["RB"] = "Ruby"
	languages["PY"] = "Python"
	fmt.Println(languages)
	fmt.Println("JS shorts for : ",languages["JS"])

	//to delete the string.

	delete(languages,"RB")
	fmt.Println("List of all languages: ",languages)

	//loops are interesting in golang

	for _, value := range languages {
		fmt.Println("For key v , value is %v\n", value)
	}
}