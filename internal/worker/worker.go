package worker

import (
	"fmt"
	"time"
)

func Run(
	stop <-chan struct{},
	done chan<- struct{},
	getStats func() (uint64, int),
) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	defer close(done)

	fmt.Println("Statistics worker started")

	for {
		select {
		case <-ticker.C:
			requests, keys := getStats()

			fmt.Printf(
				"[Worker] Requests: %d, Keys: %d\n",
				requests,
				keys,
			)

		case <-stop:
			fmt.Println("Statistics worker stopped")
			return
		}
	}
}
