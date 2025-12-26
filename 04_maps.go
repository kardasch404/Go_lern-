package main

import "fmt"

// MAPS - Key-value pairs

func basicMaps() {
	// Declaration
	var m map[string]int
	fmt.Println(m == nil) // true
	
	// Make map
	ages := make(map[string]int)
	ages["Alice"] = 25
	ages["Bob"] = 30
	
	// Map literal
	scores := map[string]int{
		"Alice": 95,
		"Bob":   87,
		"Carol": 92,
	}
	
	// Access
	fmt.Println(scores["Alice"])
	
	// Check if key exists
	value, exists := scores["David"]
	if exists {
		fmt.Println("David's score:", value)
	} else {
		fmt.Println("David not found")
	}
	
	// Delete
	delete(scores, "Bob")
	
	// Length
	fmt.Println(len(scores))
	
	fmt.Println(ages, scores)
}

// ITERATE MAPS

func iterateMaps() {
	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
	}
	
	// Iterate key-value
	for key, value := range m {
		fmt.Println(key, value)
	}
	
	// Iterate keys only
	for key := range m {
		fmt.Println(key)
	}
}

// NESTED MAPS

func nestedMaps() {
	users := map[string]map[string]string{
		"user1": {
			"name":  "Alice",
			"email": "alice@example.com",
		},
		"user2": {
			"name":  "Bob",
			"email": "bob@example.com",
		},
	}
	
	fmt.Println(users["user1"]["name"])
}

// MAP WITH STRUCT VALUES

type Person struct {
	Name string
	Age  int
}

func mapWithStructs() {
	people := map[string]Person{
		"alice": {"Alice", 25},
		"bob":   {"Bob", 30},
	}
	
	// Modify struct in map
	p := people["alice"]
	p.Age = 26
	people["alice"] = p
	
	fmt.Println(people)
}

// MAP OPERATIONS

func mapOperations() {
	// Count occurrences
	words := []string{"apple", "banana", "apple", "cherry", "banana", "apple"}
	count := make(map[string]int)
	for _, word := range words {
		count[word]++
	}
	fmt.Println(count)
	
	// Group by property
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8}
	grouped := make(map[string][]int)
	for _, n := range nums {
		if n%2 == 0 {
			grouped["even"] = append(grouped["even"], n)
		} else {
			grouped["odd"] = append(grouped["odd"], n)
		}
	}
	fmt.Println(grouped)
}

func main() {
	basicMaps()
	iterateMaps()
	nestedMaps()
	mapWithStructs()
	mapOperations()
}
