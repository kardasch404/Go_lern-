package main

import "fmt"

// ARRAYS - Fixed size

func arrays() {
	// Declaration
	var arr [5]int
	arr[0] = 10
	arr[4] = 50
	
	// Initialization
	numbers := [5]int{1, 2, 3, 4, 5}
	names := [3]string{"Alice", "Bob", "Charlie"}
	
	// Compiler counts length
	auto := [...]int{10, 20, 30}
	
	// Length
	fmt.Println(len(numbers))
	
	// Iterate
	for i := 0; i < len(numbers); i++ {
		fmt.Println(numbers[i])
	}
	
	for index, value := range names {
		fmt.Println(index, value)
	}
	
	fmt.Println(arr, numbers, auto)
}

// SLICES - Dynamic size

func slices() {
	// Create slice
	var s []int
	fmt.Println(s, len(s), cap(s))
	
	// Make slice
	slice := make([]int, 5)      // len=5, cap=5
	slice2 := make([]int, 3, 10) // len=3, cap=10
	
	// Slice literal
	nums := []int{1, 2, 3, 4, 5}
	
	// Append
	nums = append(nums, 6)
	nums = append(nums, 7, 8, 9)
	
	// Slicing
	sub := nums[1:4]   // [2 3 4]
	sub2 := nums[:3]   // [1 2 3]
	sub3 := nums[3:]   // [4 5 6 7 8 9]
	sub4 := nums[:]    // all elements
	
	// Copy
	dest := make([]int, len(nums))
	copy(dest, nums)
	
	fmt.Println(slice, slice2, nums, sub, sub2, sub3, sub4, dest)
}

// SLICE OPERATIONS

func sliceOperations() {
	// Remove element at index
	s := []int{1, 2, 3, 4, 5}
	index := 2
	s = append(s[:index], s[index+1:]...)
	fmt.Println(s) // [1 2 4 5]
	
	// Insert element
	s = []int{1, 2, 4, 5}
	index = 2
	value := 3
	s = append(s[:index], append([]int{value}, s[index:]...)...)
	fmt.Println(s) // [1 2 3 4 5]
	
	// Filter
	nums := []int{1, 2, 3, 4, 5, 6}
	var evens []int
	for _, n := range nums {
		if n%2 == 0 {
			evens = append(evens, n)
		}
	}
	fmt.Println(evens)
}

// 2D SLICES

func twoDimensional() {
	// 2D array
	matrix := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	
	// 2D slice
	grid := [][]int{
		{1, 2, 3},
		{4, 5},
		{6, 7, 8, 9},
	}
	
	// Create 2D slice dynamically
	rows, cols := 3, 4
	table := make([][]int, rows)
	for i := range table {
		table[i] = make([]int, cols)
	}
	
	fmt.Println(matrix, grid, table)
}

func main() {
	arrays()
	slices()
	sliceOperations()
	twoDimensional()
}
