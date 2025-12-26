package main

import (
	"fmt"
	"time"
)

// BASIC GOROUTINES

func say(s string) {
	for i := 0; i < 3; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(s)
	}
}

func basicGoroutines() {
	go say("world")
	say("hello")
}

// ANONYMOUS GOROUTINES

func anonymousGoroutines() {
	go func() {
		fmt.Println("Anonymous goroutine")
	}()
	
	go func(msg string) {
		fmt.Println(msg)
	}("Parameterized goroutine")
	
	time.Sleep(100 * time.Millisecond)
}

// MULTIPLE GOROUTINES

func worker(id int) {
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func multipleGoroutines() {
	for i := 1; i <= 5; i++ {
		go worker(i)
	}
	time.Sleep(2 * time.Second)
}

func main() {
	basicGoroutines()
	anonymousGoroutines()
	multipleGoroutines()
}
