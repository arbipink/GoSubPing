package main

import (
	"bufio"
	"fmt"
	"net/http"
	"os"
	"sync"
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
	wg := sync.WaitGroup{}
	limit := make(chan struct{}, 10)

	for scanner.Scan() {
		url := scanner.Text()

		limit <- struct{}{}
		wg.Add(1)

		go func(url string) {
			defer wg.Done()
			defer func() { <-limit }()
			latencyLoopTime, status, err := checkURL(&client, url)
			if err != nil {
				fmt.Println("Error: ", err)
				return
			}
			printResult(latencyLoopTime, status, url)
		}(url)
	}

	wg.Wait()

	if err := scanner.Err(); err != nil {
		fmt.Println("Error: ", err)
		return
	}

	totalTime := time.Since(startTotalTime)
	fmt.Println("Total time: ", totalTime)
}

func checkURL(client *http.Client, url string) (time.Duration, string, error) {
	startLoopTime := time.Now()
	resp, err := client.Get(url)
	latencyLoopTime := time.Since(startLoopTime)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	return latencyLoopTime, resp.Status, nil
}

func printResult(latency time.Duration, status, url string) {
	fmt.Printf("Latency: %v | Status: %s | %s\n", latency, status, url)
}
