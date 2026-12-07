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
		url := scanner.Text()

		latencyLoopTime, status, err := checkURL(&client, url)
		if err != nil {
			fmt.Println("Error: ", err)
			continue
		}

		printResult(latencyLoopTime, status, url)
	}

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
	latencyLoopTime := time.Since(startLoopTime.Local())
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()

	return latencyLoopTime, resp.Status, nil
}

func printResult(latencyLoopTime time.Duration, status string, url string) {
	fmt.Println("Latency: ", latencyLoopTime)
	fmt.Println("Status: ", status)
	fmt.Println(url)
}
