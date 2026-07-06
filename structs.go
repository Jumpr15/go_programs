package main

import "fmt"

type rect struct {
	width int 
	height int
}

func (r rect) area() int {
	return r.height * r.width
}

func (r rect) peri() int {
	return 2 * (r.height + r.width)
}

func main() {
	r := rect{width:10, height:5}
	fmt.Println(r)
	fmt.Println(r.area())
	fmt.Println(r.peri())
}
