package main

import (
    "fmt"
	"log"
	"os"
	"bufio"
)


func read_input(filename string) (width int, height int) {
	f, err := os.Open(filename)
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()  // close the file at the end of scope

    scanner := bufio.NewScanner(f)
    for scanner.Scan() {
		line := scanner.Text()
		width = len(line)
		height++
		fmt.Printf("line: %s\n", scanner.Text())
		}

    if err := scanner.Err(); err != nil {
        log.Fatal(err)
    	}
	return width, height
	}

func main() {
    size := 5 
    // declaring a slice of slices of type integer with a length of 5
    plane := make([][]byte , size)
    for i := 0; i < size; i++ {
        plane[i] = make([]byte, size)
        for j := 0; j < size; j++{
            plane[i][j] = '.'
        }
    }
    
    // printing the slice of slices matrix
    for i := 0; i < 5; i++ {
        fmt.Println(plane[i])
    }
    
    fmt.Println("plane: ", plane)
	filename := os.Args[1]
	w, h := read_input(filename)
	fmt.Println(w, h)
}
