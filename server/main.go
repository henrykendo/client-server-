package main

import (
	"fmt"
	"net/http"
)

func getHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello from Go server!")
}

func main() {
	http.HandleFunc("/get", getHandler)

	fmt.Println("Server running on http://localhost:3000")

	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
