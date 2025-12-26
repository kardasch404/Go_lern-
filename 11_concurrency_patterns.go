package main

import (
	"fmt"
	"sync"
	"time"
)

// WAITGROUPS

func workerWG(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("Worker %d done\n", id)
}

func waitGroups() {
	var wg sync.WaitGroup
	
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go workerWG(i, &wg)
	}
	
	wg.Wait()
}

// MUTEX

type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}

func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	c.v[key]++
	c.mu.Unlock()
}

func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v[key]
}

func mutexExample() {
	c := SafeCounter{v: make(map[string]int)}
	for i := 0; i < 1000; i++ {
		go c.Inc("key")
	}
	
	time.Sleep(time.Second)
	fmt.Println(c.Value("key"))
}

// WORKER POOL

func workerPool(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("worker %d processing job %d\n", id, j)
		time.Sleep(time.Millisecond * 100)
		results <- j * 2
	}
}

func workerPoolPattern() {
	jobs := make(chan int, 100)
	results := make(chan int, 100)
	
	for w := 1; w <= 3; w++ {
		go workerPool(w, jobs, results)
	}
	
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)
	
	for a := 1; a <= 5; a++ {
		<-results
	}
}

// RATE LIMITING

func rateLimiting() {
	requests := make(chan int, 5)
	for i := 1; i <= 5; i++ {
		requests <- i
	}
	close(requests)
	
	limiter := time.Tick(200 * time.Millisecond)
	
	for req := range requests {
		<-limiter
		fmt.Println("request", req, time.Now())
	}
}

func main() {
	waitGroups()
	mutexExample()
	workerPoolPattern()
	rateLimiting()
}
