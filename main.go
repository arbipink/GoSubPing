package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	file, err := os.Open("domain.txt")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer file.Close()

	client := http.Client{
		Timeout: 5 * time.Second,
	}

	startTotalTime := time.Now()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		startLoopTime := time.Now()
		resp, err := client.Get(line)
		latencyLoopTime := time.Since(startLoopTime.Local())

		if err != nil {
			fmt.Println("Error: ", err)
			return
		}

		defer resp.Body.Close()

		fmt.Println("Latency: ", latencyLoopTime)
		fmt.Println("Status: ", resp.Status)
		fmt.Println(line)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error: ", err)
		return
	}

	totalTime := time.Since(startTotalTime)
	fmt.Println("Total time: ", totalTime)
}
