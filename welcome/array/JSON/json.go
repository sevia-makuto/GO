package json

import (
	"encoding/json"
	"fmt"
)

type Person struct {
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Email  string `json:"email"`
	Active bool   `json:"active"`
}
type User struct {
	Id       int    `json:"id"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Password string `json:"-"`             //hide password from json
	Age      int    `json:"age,omitempty"` //omit if 0
	IsAdmin  bool   `json:"is_admin"`
}

func Json() {
	p := Person{
		Name:   "prof ",
		Age:    30,
		Email:  "prof@gmail.com",
		Active: true,
	}
	user := User{
		Id:       1,
		FullName: "professor makuto",
		Email:    "prof@gmail.com",
		Age:      23,
		IsAdmin:  true,
	}

	// personJson, err := json.MarshalIndent(p, "", " ")
	// if err != nil {
	// 	fmt.Println("error", err)
	// 	return
	// }
	// fmt.Println(string(personJson))

	// userJson, err := json.MarshalIndent(user, "", " ")
	// if err != nil {
	// 	fmt.Print("Error", err)
	// 	return
	// }

	// fmt.Println(string(userJson))
	data := map[string]interface{}{
		"person": p,
		"user":   user,
	}
	jsonData, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		fmt.Println("Error : ", err)
		return
	}
	fmt.Println(string(jsonData))
}
