package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://lco.dev:3000/learn?courcename=reactjs&paymentid=ghjjjy456yhg"

func main() {
	fmt.Println("Welcom to handling URL sin golanng")
	fmt.Println(myurl)

	//parsing
	result, _ := url.Parse(myurl)


	// fmt.Println(result.Scheme)
	// fmt.Println(result.Host)
	// fmt.Println(result.Path)
	// fmt.Println(result.Port())
	fmt.Println(result.RawQuery)

	qparams := result.Query()
	fmt.Printf("The type of quesry params are: %T\n",qparams)

	fmt.Println(qparams["courcename"])

	for _, val := range qparams{
		fmt.Println("Param is :", val)
	}

	partsOfUrl := &url.URL{
		Scheme: "https",
		Host: "lco.dev",
		Path: "/tutcss",
		RawPath: "user=vikash",
	}

	anotherURL := partsOfUrl.String()
	fmt.Println(anotherURL)

}