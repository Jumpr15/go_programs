package main

import (
	"fmt"
	"time"
)

func display(str string) {
	for i := 0; i < 5; i++ {
		fmt.Println(str)
	}
}

func main() {
	defer fmt.Println("Main function is closing")
	go display("Goroutine says hello!!!!")
	display("Main function says hello!!!!")
	time.Sleep(5 * time.Second)
}