package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("t")

	strs := []string{"c", "b", "a"}
	sort.Strings(strs)
	fmt.Println(strs)

	ints := []int{6, 5, 2, 4}
	sort.Ints(ints)
	fmt.Println(ints)
}
