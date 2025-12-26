package main

import "fmt"

// BASICS: Variables, Types, and Constants

func basics() {
	// Variable declarations
	var name string = "Go"
	var age int = 15
	var isAwesome bool = true
	
	// Short declaration
	language := "Golang"
	
	// Multiple declarations
	var x, y, z int = 1, 2, 3
	
	// Constants
	const PI = 3.14159
	const greeting = "Hello"
	
	// Basic types
	var i int = 42
	var f float64 = 3.14
	var b byte = 'A'
	var r rune = '世'
	
	fmt.Println(name, age, isAwesome, language, x, y, z, PI, greeting, i, f, b, r)
}

// OPERATORS

func operators() {
	// Arithmetic
	sum := 5 + 3
	diff := 5 - 3
	prod := 5 * 3
	quot := 5 / 3
	rem := 5 % 3
	
	// Comparison
	equal := 5 == 3
	notEqual := 5 != 3
	greater := 5 > 3
	
	// Logical
	and := true && false
	or := true || false
	not := !true
	
	fmt.Println(sum, diff, prod, quot, rem, equal, notEqual, greater, and, or, not)
}

// CONTROL FLOW

func controlFlow() {
	// If-else
	x := 10
	if x > 5 {
		fmt.Println("x is greater than 5")
	} else if x == 5 {
		fmt.Println("x is 5")
	} else {
		fmt.Println("x is less than 5")
	}
	
	// If with short statement
	if y := x * 2; y > 15 {
		fmt.Println("y is", y)
	}
	
	// Switch
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Other day")
	}
	
	// Switch without condition (like if-else chain)
	switch {
	case x < 5:
		fmt.Println("Small")
	case x < 15:
		fmt.Println("Medium")
	default:
		fmt.Println("Large")
	}
}

// LOOPS

func loops() {
	// Basic for loop
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}
	
	// While-style loop
	j := 0
	for j < 5 {
		fmt.Println(j)
		j++
	}
	
	// Infinite loop with break
	k := 0
	for {
		if k >= 5 {
			break
		}
		fmt.Println(k)
		k++
	}
	
	// Continue
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println(i)
	}
}

func main() {
	basics()
	operators()
	controlFlow()
	loops()
}
