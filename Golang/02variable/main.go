package main

import "fmt"

const LoginToken string = "VikashAjayRanjesh"  //public 

func main(){
	var username string ="Vikash"
	fmt.Println(username)
	fmt.Printf("Variable is of type : %T \n", username)

	var IsLoggedIn bool = false
	fmt.Println(IsLoggedIn)
	fmt.Printf("Variable is of type : %T \n", IsLoggedIn)
	
	var smallFloat float64 = 255.3458954334567898654
	fmt.Println(smallFloat)
	fmt.Printf("Variable is of type : %T \n", smallFloat)

	// defaut value and some aloases 
	var anotherVariable int
	fmt.Println(anotherVariable)
	fmt.Printf("Variable is of type : %T \n", anotherVariable)

	// implicity type

	var website = "learncodeonline.in"
	fmt.Println(website)

	// no ver style
	numberOfUser:= 3000
	fmt.Println(numberOfUser)

	fmt.Println(LoginToken)
	fmt.Printf("Variable is of type: %T\n", LoginToken)

}
