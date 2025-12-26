package main

import "fmt"

// BASIC STRUCTS

type Person struct {
	Name string
	Age  int
	City string
}

func basicStructs() {
	// Create struct
	var p1 Person
	p1.Name = "Alice"
	p1.Age = 25
	
	// Struct literal
	p2 := Person{Name: "Bob", Age: 30, City: "NYC"}
	p3 := Person{"Charlie", 35, "LA"}
	
	// Partial initialization
	p4 := Person{Name: "David"}
	
	fmt.Println(p1, p2, p3, p4)
}

// ANONYMOUS STRUCTS

func anonymousStructs() {
	person := struct {
		Name string
		Age  int
	}{
		Name: "Alice",
		Age:  25,
	}
	
	fmt.Println(person)
}

// NESTED STRUCTS

type Address struct {
	Street  string
	City    string
	ZipCode string
}

type Employee struct {
	Name    string
	Age     int
	Address Address
}

func nestedStructs() {
	emp := Employee{
		Name: "Alice",
		Age:  30,
		Address: Address{
			Street:  "123 Main St",
			City:    "NYC",
			ZipCode: "10001",
		},
	}
	
	fmt.Println(emp.Address.City)
}

// EMBEDDED STRUCTS

type Contact struct {
	Email string
	Phone string
}

type User struct {
	Name string
	Age  int
	Contact
}

func embeddedStructs() {
	u := User{
		Name: "Bob",
		Age:  25,
		Contact: Contact{
			Email: "bob@example.com",
			Phone: "555-1234",
		},
	}
	
	// Access embedded fields directly
	fmt.Println(u.Email)
	fmt.Println(u.Contact.Email)
}

// METHODS

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Pointer receiver (can modify struct)
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

func methods() {
	rect := Rectangle{Width: 10, Height: 5}
	fmt.Println(rect.Area())
	fmt.Println(rect.Perimeter())
	
	rect.Scale(2)
	fmt.Println(rect)
}

// STRUCT TAGS

type Product struct {
	Name  string `json:"name" xml:"name"`
	Price float64 `json:"price" xml:"price"`
	Stock int    `json:"stock,omitempty"`
}

// STRUCT COMPARISON

func structComparison() {
	p1 := Person{Name: "Alice", Age: 25}
	p2 := Person{Name: "Alice", Age: 25}
	p3 := Person{Name: "Bob", Age: 30}
	
	fmt.Println(p1 == p2) // true
	fmt.Println(p1 == p3) // false
}

// POINTERS TO STRUCTS

func pointerStructs() {
	p := &Person{Name: "Alice", Age: 25}
	p.Age = 26 // Go automatically dereferences
	
	fmt.Println(p)
	fmt.Println(*p)
}

func main() {
	basicStructs()
	anonymousStructs()
	nestedStructs()
	embeddedStructs()
	methods()
	structComparison()
	pointerStructs()
}
