package main

import (
	"fmt"
	"math"
)

// BASIC INTERFACES

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func printShapeInfo(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

func basicInterfaces() {
	r := Rectangle{Width: 10, Height: 5}
	c := Circle{Radius: 7}
	
	printShapeInfo(r)
	printShapeInfo(c)
}

// EMPTY INTERFACE

func describe(i interface{}) {
	fmt.Printf("Type: %T, Value: %v\n", i, i)
}

func emptyInterface() {
	describe(42)
	describe("hello")
	describe(true)
	describe([]int{1, 2, 3})
}

// TYPE ASSERTIONS

func typeAssertions() {
	var i interface{} = "hello"
	
	// Type assertion
	s := i.(string)
	fmt.Println(s)
	
	// Type assertion with check
	s, ok := i.(string)
	fmt.Println(s, ok)
	
	f, ok := i.(float64)
	fmt.Println(f, ok)
}

// TYPE SWITCHES

func typeSwitch(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

func typeSwitches() {
	typeSwitch(42)
	typeSwitch("hello")
	typeSwitch(true)
	typeSwitch(3.14)
}

// INTERFACE COMPOSITION

type Reader interface {
	Read() string
}

type Writer interface {
	Write(string)
}

type ReadWriter interface {
	Reader
	Writer
}

type File struct {
	content string
}

func (f *File) Read() string {
	return f.content
}

func (f *File) Write(s string) {
	f.content = s
}

func interfaceComposition() {
	var rw ReadWriter = &File{}
	rw.Write("Hello, World!")
	fmt.Println(rw.Read())
}

// INTERFACE VALUES

func interfaceValues() {
	var s Shape
	fmt.Println(s == nil) // true
	
	s = Rectangle{Width: 10, Height: 5}
	fmt.Println(s == nil) // false
	
	// Interface holds (value, type)
	fmt.Printf("(%v, %T)\n", s, s)
}

// STRINGER INTERFACE

type Person struct {
	Name string
	Age  int
}

func (p Person) String() string {
	return fmt.Sprintf("%s (%d years)", p.Name, p.Age)
}

func stringerInterface() {
	p := Person{Name: "Alice", Age: 25}
	fmt.Println(p) // Calls String() method
}

// ERROR INTERFACE

type MyError struct {
	Msg  string
	Code int
}

func (e *MyError) Error() string {
	return fmt.Sprintf("Error %d: %s", e.Code, e.Msg)
}

func doSomething() error {
	return &MyError{Msg: "something went wrong", Code: 500}
}

func errorInterface() {
	err := doSomething()
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	basicInterfaces()
	emptyInterface()
	typeAssertions()
	typeSwitches()
	interfaceComposition()
	interfaceValues()
	stringerInterface()
	errorInterface()
}
