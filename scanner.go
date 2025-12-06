package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

// worker processes ports from the ports channel
func worker(ports, results chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for p := range ports {
		address := fmt.Sprintf("scanme.nmap.org:%d", p) // Target URL (safe for testing)
		
		// Attempt to connect with a 1-second timeout
		conn, err := net.DialTimeout("tcp", address, 1*time.Second)
		if err != nil {
			// Port is closed or filtered
			results <- 0
			continue
		}
		
		// Port is open
		conn.Close()
		results <- p
	}
}

func main() {
	fmt.Println("Scanning scanme.nmap.org (Ports 1-1024)...")
	start := time.Now()

	ports := make(chan int, 100)
	results := make(chan int)
	var openPorts []int
	var wg sync.WaitGroup

	// 1. Start 100 workers (goroutines)
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go worker(ports, results, &wg)
	}

	// 2. Send ports to the workers in a separate goroutine
	go func() {
		for i := 1; i <= 1024; i++ {
			ports <- i
		}
		close(ports)
	}()

	// 3. Collect results in a separate goroutine
	go func() {
		for p := range results {
			if p != 0 {
				openPorts = append(openPorts, p)
			}
		}
	}()

	// 4. Wait for all workers to finish
	wg.Wait()
	close(results) // Close results to stop the collector loop

	// 5. Output
	sort.Ints(openPorts)
	fmt.Printf("\nScan complete in %v.\n", time.Since(start))
	fmt.Println("Open Ports:")
	for _, port := range openPorts {
		fmt.Printf(" - %d open\n", port)
	}
}
