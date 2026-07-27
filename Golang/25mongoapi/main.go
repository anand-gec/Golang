package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/anand-gec/mongoapi/router"
)

func main() {
	fmt.Println("MongoDB API")
	r := router.Router()
	fmt.Println("Server is getting started...")
	fmt.Println("Listning as port 4000...")
	log.Fatal(http.ListenAndServe(":4000",r))
}
