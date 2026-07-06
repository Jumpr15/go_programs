package main

import (
	"fmt"
)

func main() {
	m := make(map[string]int)
	m["one"] = 1
	m["two"] = 2
	m["three"] = 3

	fmt.Println(m, 	len(m))

	delete(m, "one")

	fmt.Println(m, len(m))

	_, prs := m["two"]

	fmt.Println(prs)
}