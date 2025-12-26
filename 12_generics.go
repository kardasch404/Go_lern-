package main

import "fmt"

// BASIC GENERICS

func Print[T any](s []T) {
	for _, v := range s {
		fmt.Println(v)
	}
}

func basicGenerics() {
	Print([]int{1, 2, 3})
	Print([]string{"a", "b", "c"})
}

// GENERIC TYPES

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() T {
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item
}

func genericTypes() {
	intStack := Stack[int]{}
	intStack.Push(1)
	intStack.Push(2)
	fmt.Println(intStack.Pop())
	
	strStack := Stack[string]{}
	strStack.Push("hello")
	strStack.Push("world")
	fmt.Println(strStack.Pop())
}

// TYPE CONSTRAINTS

func Min[T int | float64](a, b T) T {
	if a < b {
		return a
	}
	return b
}

type Number interface {
	int | int64 | float64
}

func Sum[T Number](nums []T) T {
	var sum T
	for _, n := range nums {
		sum += n
	}
	return sum
}

func typeConstraints() {
	fmt.Println(Min(3, 5))
	fmt.Println(Min(3.14, 2.71))
	fmt.Println(Sum([]int{1, 2, 3, 4, 5}))
	fmt.Println(Sum([]float64{1.1, 2.2, 3.3}))
}

func main() {
	basicGenerics()
	genericTypes()
	typeConstraints()
}
