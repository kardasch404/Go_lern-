package main

import "fmt"

// BASIC CHANNELS

func basicChannels() {
	messages := make(chan string)
	
	go func() {
		messages <- "ping"
	}()
	
	msg := <-messages
	fmt.Println(msg)
}

// BUFFERED CHANNELS

func bufferedChannels() {
	messages := make(chan string, 2)
	
	messages <- "buffered"
	messages <- "channel"
	
	fmt.Println(<-messages)
	fmt.Println(<-messages)
}

// CHANNEL SYNCHRONIZATION

func worker(done chan bool) {
	fmt.Println("working...")
	done <- true
}

func channelSync() {
	done := make(chan bool)
	go worker(done)
	<-done
}

// CHANNEL DIRECTIONS

func ping(pings chan<- string, msg string) {
	pings <- msg
}

func pong(pings <-chan string, pongs chan<- string) {
	msg := <-pings
	pongs <- msg
}

func channelDirections() {
	pings := make(chan string, 1)
	pongs := make(chan string, 1)
	ping(pings, "passed message")
	pong(pings, pongs)
	fmt.Println(<-pongs)
}

// SELECT

func selectStatement() {
	c1 := make(chan string)
	c2 := make(chan string)
	
	go func() {
		c1 <- "one"
	}()
	go func() {
		c2 <- "two"
	}()
	
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("received", msg1)
		case msg2 := <-c2:
			fmt.Println("received", msg2)
		}
	}
}

// CLOSE CHANNELS

func closeChannels() {
	jobs := make(chan int, 5)
	done := make(chan bool)
	
	go func() {
		for {
			j, more := <-jobs
			if more {
				fmt.Println("received job", j)
			} else {
				fmt.Println("received all jobs")
				done <- true
				return
			}
		}
	}()
	
	for j := 1; j <= 3; j++ {
		jobs <- j
	}
	close(jobs)
	<-done
}

// RANGE OVER CHANNELS

func rangeChannels() {
	queue := make(chan string, 2)
	queue <- "one"
	queue <- "two"
	close(queue)
	
	for elem := range queue {
		fmt.Println(elem)
	}
}

func main() {
	basicChannels()
	bufferedChannels()
	channelSync()
	channelDirections()
	selectStatement()
	closeChannels()
	rangeChannels()
}
