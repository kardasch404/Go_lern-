package main

import "fmt"

// BASIC FUNCTIONS

func greet(name string) {
	fmt.Println("Hello,", name)
}

func add(a int, b int) int {
	return a + b
}

// Multiple parameters of same type
func multiply(a, b, c int) int {
	return a * b * c
}

// MULTIPLE RETURN VALUES

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

func swap(x, y string) (string, string) {
	return y, x
}

// NAMED RETURN VALUES

func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // naked return
}

// VARIADIC FUNCTIONS

func sum(nums ...int) int {
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}

func printAll(prefix string, values ...interface{}) {
	fmt.Print(prefix, ": ")
	for _, v := range values {
		fmt.Print(v, " ")
	}
	fmt.Println()
}

// ANONYMOUS FUNCTIONS

func anonymousFunctions() {
	// Function literal
	add := func(a, b int) int {
		return a + b
	}
	fmt.Println(add(3, 5))
	
	// Immediate invocation
	func(msg string) {
		fmt.Println(msg)
	}("Hello from anonymous function")
}

// CLOSURES

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func adder(x int) func(int) int {
	return func(y int) int {
		return x + y
	}
}

// DEFER

func deferExample() {
	defer fmt.Println("World")
	defer fmt.Println("Beautiful")
	fmt.Println("Hello")
	// Output: Hello, Beautiful, World (LIFO order)
}

// RECURSION

func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

func main() {
	greet("Gopher")
	fmt.Println(add(5, 3))
	fmt.Println(multiply(2, 3, 4))
	
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}
	
	a, b := swap("hello", "world")
	fmt.Println(a, b)
	
	fmt.Println(split(17))
	fmt.Println(sum(1, 2, 3, 4, 5))
	printAll("Numbers", 1, 2, 3, "four", 5.0)
	
	anonymousFunctions()
	
	c := counter()
	fmt.Println(c(), c(), c())
	
	add5 := adder(5)
	fmt.Println(add5(3), add5(10))
	
	deferExample()
	
	fmt.Println(factorial(5))
	fmt.Println(fibonacci(7))
}
