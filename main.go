package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	url := "https://google.com"

	client := http.Client{
		Timeout: 5 * time.Second,
	}

	start := time.Now()
	resp, err := client.Get(url)
	latency := time.Since(start)

	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	defer resp.Body.Close()

	fmt.Println("Latency: ", latency)
	fmt.Println("Status: ", resp.Status)
}
