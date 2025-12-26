package main

import (
	"encoding/json"
	"fmt"
)

// STRUCT TO JSON

type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email,omitempty"`
}

func structToJSON() {
	p := Person{Name: "Alice", Age: 25, Email: "alice@example.com"}
	
	jsonData, err := json.Marshal(p)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(jsonData))
	
	// Pretty print
	jsonPretty, _ := json.MarshalIndent(p, "", "  ")
	fmt.Println(string(jsonPretty))
}

// JSON TO STRUCT

func jsonToStruct() {
	jsonStr := `{"name":"Bob","age":30,"email":"bob@example.com"}`
	
	var p Person
	err := json.Unmarshal([]byte(jsonStr), &p)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("%+v\n", p)
}

// MAP TO JSON

func mapToJSON() {
	data := map[string]interface{}{
		"name":   "Charlie",
		"age":    35,
		"active": true,
	}
	
	jsonData, _ := json.Marshal(data)
	fmt.Println(string(jsonData))
}

// JSON TO MAP

func jsonToMap() {
	jsonStr := `{"name":"David","age":40,"active":true}`
	
	var data map[string]interface{}
	json.Unmarshal([]byte(jsonStr), &data)
	fmt.Println(data)
	fmt.Println(data["name"])
}

// SLICE TO JSON

func sliceToJSON() {
	people := []Person{
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 30},
	}
	
	jsonData, _ := json.MarshalIndent(people, "", "  ")
	fmt.Println(string(jsonData))
}

func main() {
	structToJSON()
	jsonToStruct()
	mapToJSON()
	jsonToMap()
	sliceToJSON()
}
