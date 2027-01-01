package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

const (
	serverURL = "http://localhost:8080"
	workers   = 50
	perWorker = 20
)

type DataRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type StatsResponse struct {
	Requests      int `json:"requests"`
	Keys          int `json:"keys"`
	UptimeSeconds int `json:"uptime_seconds"`
}

func main() {
	var wg sync.WaitGroup

	client := &http.Client{}

	var errorCount int
	var errorMu sync.Mutex

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < perWorker; j++ {
				data := DataRequest{
					Key:   fmt.Sprintf("worker-%d-key-%d", workerID, j),
					Value: fmt.Sprintf("value-%d-%d", workerID, j),
				}

				jsonData, err := json.Marshal(data)
				if err != nil {
					errorMu.Lock()
					errorCount++
					errorMu.Unlock()
					continue
				}

				req, err := http.NewRequest(
					http.MethodPost,
					serverURL+"/data",
					bytes.NewReader(jsonData),
				)

				if err != nil {
					errorMu.Lock()
					errorCount++
					errorMu.Unlock()
					continue
				}

				req.Header.Set("Content-Type", "application/json")

				resp, err := client.Do(req)
				if err != nil {
					errorMu.Lock()
					errorCount++
					errorMu.Unlock()
					continue
				}

				if resp.StatusCode != http.StatusCreated {
					errorMu.Lock()
					errorCount++
					errorMu.Unlock()
				}

				resp.Body.Close()
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("Load generator finished")
	fmt.Printf("Requests sent: %d\n", workers*perWorker)
	fmt.Printf("Failed requests: %d\n", errorCount)

	// Get server statistics
	resp, err := client.Get(serverURL + "/stats")
	if err != nil {
		fmt.Println("Could not get server statistics:", err)
		return
	}
	defer resp.Body.Close()

	var stats StatsResponse

	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		fmt.Println("Could not decode statistics:", err)
		return
	}

	fmt.Println("\nServer statistics:")
	fmt.Printf("Requests reported: %d\n", stats.Requests)
	fmt.Printf("Keys: %d\n", stats.Keys)
	fmt.Printf("Uptime: %d seconds\n", stats.UptimeSeconds)
}
