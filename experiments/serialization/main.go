package main

import (
	"encoding/json"
	"fmt"
)

type Student struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	data := []byte(`{"name":"Faheem","age":20}`)

	var s Student

	fmt.Printf("Before: %+v\n", s)

	err := json.Unmarshal(data, &s)
	if err != nil {
		fmt.Println("Decoding failed:", err)
		return
	}

	fmt.Printf("After: %+v\n", s)
}
