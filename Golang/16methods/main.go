package main

import "fmt"

func main() {
	fmt.Println("Structs in golang")
	//no inharitance in golang: No super or parent
	vikash := User{"Vikash", "Kushwaha2@gmail.com", true, 22}
	fmt.Println(vikash)
	fmt.Printf("vikash details are: %+v\n", vikash)
	fmt.Printf("Name is %v and email is %v\n ", vikash.Name , vikash.Email)
	vikash.GetStatus()
	vikash.NewEmail()
	fmt.Printf("Name is %v and email is %v\n ", vikash.Name , vikash.Email)

}
type User struct{
	Name string
	Email string
	Status bool
	Age int
}

func (u User) GetStatus(){
	fmt.Println("Is User active: ", u.Status)
}

func (u User) NewEmail(){
	u.Email = "viksh23@gmail.com"
	fmt.Println("Email of this user is: ", u.Email)
}

