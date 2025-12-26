package main

import "fmt"

// BASIC POINTERS

func basicPointers() {
	// Declare variable
	x := 42
	
	// Pointer to x
	p := &x
	
	// Read value through pointer (dereference)
	fmt.Println(*p)
	
	// Modify value through pointer
	*p = 21
	fmt.Println(x)
	
	// Zero value of pointer is nil
	var ptr *int
	fmt.Println(ptr == nil)
}

// POINTERS WITH FUNCTIONS

func increment(n int) {
	n++
}

func incrementPtr(n *int) {
	*n++
}

func pointerFunctions() {
	x := 5
	increment(x)
	fmt.Println(x) // 5 (unchanged)
	
	incrementPtr(&x)
	fmt.Println(x) // 6 (changed)
}

// POINTERS TO STRUCTS

type Point struct {
	X, Y int
}

func movePoint(p *Point, dx, dy int) {
	p.X += dx
	p.Y += dy
}

func pointerStructs() {
	p := Point{X: 10, Y: 20}
	movePoint(&p, 5, 5)
	fmt.Println(p)
}

// NEW FUNCTION

func newFunction() {
	// new allocates memory and returns pointer
	p := new(int)
	fmt.Println(*p) // 0
	*p = 42
	fmt.Println(*p)
	
	person := new(Point)
	person.X = 10
	person.Y = 20
	fmt.Println(person)
}

// POINTER TO ARRAY VS SLICE

func modifyArray(arr *[3]int) {
	arr[0] = 100
}

func modifySlice(s []int) {
	s[0] = 100
}

func arrayVsSlice() {
	// Array needs pointer to modify
	arr := [3]int{1, 2, 3}
	modifyArray(&arr)
	fmt.Println(arr)
	
	// Slice is reference type
	slice := []int{1, 2, 3}
	modifySlice(slice)
	fmt.Println(slice)
}

// POINTER RECEIVERS

type Counter struct {
	count int
}

func (c *Counter) Increment() {
	c.count++
}

func (c Counter) Value() int {
	return c.count
}

func pointerReceivers() {
	c := Counter{}
	c.Increment()
	c.Increment()
	fmt.Println(c.Value())
}

// RETURNING POINTERS

func createPoint(x, y int) *Point {
	p := Point{X: x, Y: y}
	return &p // Safe in Go
}

func returningPointers() {
	p := createPoint(10, 20)
	fmt.Println(p)
}

func main() {
	basicPointers()
	pointerFunctions()
	pointerStructs()
	newFunction()
	arrayVsSlice()
	pointerReceivers()
	returningPointers()
}
