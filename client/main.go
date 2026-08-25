package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	var resp *http.Response
	var err error

	for i := 0; i < 10; i++ {
		resp, err = http.Get("http://localhost:3000/get")
		if err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	if err != nil {
		fmt.Println("Request failed:", err)
		return
	}

	defer resp.Body.Close()

	fmt.Println("Status:", resp.Status)

	content, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Could not read response:", err)
		return
	}

	fmt.Println("Response:", string(content))
}
