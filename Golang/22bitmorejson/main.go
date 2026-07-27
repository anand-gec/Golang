package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name      string `jsons:"coursename"`
	Price     int
	Plateform string   `json:"website"`
	Password  string   `json:"-"`
	Tags      []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("Welcome to JSON Video")
	// EncodJson()
	DecodeJson()
}

func EncodJson() {

	lcoCourcese := []course{
		{"ReactJS Bootcamp", 299, "LearnCodingOnline.in", "asdg876", []string{"web-dev", "js"}},
		{"FastAPI Bootcamp", 399, "LearnCodingOnline.in", "qwer876", []string{"backend", "py"}},
		{"Golang Bootcamp", 199, "LearnCodingOnline.in", "zxcv876", nil},
	}

	//package this data as JSON data

	finalJson, err := json.MarshalIndent(lcoCourcese, "lco", "\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n", string(finalJson))

}

func DecodeJson() {
	jsonDataFromWeb := []byte(`
	{
        "Name": "ReactJS Bootcamp",
        "Price": 299,
        "website": "LearnCodingOnline.in",
        "tags": ["web-dev","js"]
	}
	`)

	var lcoCourse course

	checkValid := json.Valid(jsonDataFromWeb)

	if checkValid {
		fmt.Println("JSON was vlaid")
		json.Unmarshal(jsonDataFromWeb, &lcoCourse)
		fmt.Printf("%#v\n", lcoCourse)
	} else {
		fmt.Println("JSON WAS NOT VALID")
	}

	//some cases whare you just want to add data to key value 

	var myOnlineData map[string]interface{}
	json.Unmarshal(jsonDataFromWeb,&myOnlineData)
	fmt.Println("%#v\n", myOnlineData)

	for k, v := range myOnlineData{
		fmt.Printf("Key is %v and value is %v and type is : %t\n", k, v, v)
	}
}
