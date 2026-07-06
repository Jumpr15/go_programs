package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello world")
	fmt.Println("hello world")
}

func headers(w http.ResponseWriter, r *http.Request) {
	for name, headers := range r.Header {
		fmt.Fprintf(w, "%v: %v\n", name, headers)
		fmt.Printf("%v: %v\n", name, headers)
		for _, h := range headers {
			fmt.Fprintf(w, "%v\n", h)
			fmt.Printf("%v\n", h)
		}
	}
}

func main() {

	defer fmt.Println("Server closing")

	http.HandleFunc("/hello", hello)
	http.HandleFunc("/headers", headers)

	http.ListenAndServe(":8080", nil)
}