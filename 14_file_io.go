package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

// WRITE FILE

func writeFile() {
	data := []byte("Hello, Go!\n")
	err := os.WriteFile("test.txt", data, 0644)
	if err != nil {
		fmt.Println("Error:", err)
	}
}

// READ FILE

func readFile() {
	data, err := os.ReadFile("test.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(string(data))
}

// FILE OPERATIONS

func fileOperations() {
	f, err := os.Create("output.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	
	f.WriteString("Line 1\n")
	f.WriteString("Line 2\n")
	
	f, _ = os.Open("output.txt")
	defer f.Close()
	
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
}

// BUFFERED I/O

func bufferedIO() {
	f, _ := os.Create("buffered.txt")
	defer f.Close()
	
	w := bufio.NewWriter(f)
	w.WriteString("Buffered write\n")
	w.Flush()
	
	f, _ = os.Open("buffered.txt")
	defer f.Close()
	
	r := bufio.NewReader(f)
	line, _ := r.ReadString('\n')
	fmt.Print(line)
}

// COPY FILE

func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	
	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()
	
	_, err = io.Copy(destination, source)
	return err
}

func main() {
	writeFile()
	readFile()
	fileOperations()
	bufferedIO()
}
