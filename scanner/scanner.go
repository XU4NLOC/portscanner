package scanner

import (
	"fmt"
	"net"
	"time"
	"sort"
	"sync"
	"portscanner/ports"
)

type ScanResult struct {
	Port int
	Open bool
}

func Scan(host string, startPort, endPort, workers int, timeout time.Duration) []int {
	jobs := make(chan int, workers)
	results := make(chan ScanResult, endPort-startPort+1)

	var wg sync.WaitGroup

	// Start worker goroutines
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range jobs {
				open := probe(host, port, timeout)
				results <- ScanResult{Port: port, Open: open}
			}
		}()
	}

	go func() {
		for port := startPort; port <= endPort; port++ {
			jobs <- port
		}
		close(jobs)
	}()

	go func () {
		wg.Wait()
		close(results)
	}()

	var openPorts []int
	for result := range results {
		if result.Open {
			openPorts = append(openPorts, result.Port)
		}
	}
	
	sort.Ints(openPorts)
	return openPorts
}

func probe(host string, port int, timeout time.Duration) bool {
	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func PrintResults(host string, openPorts []int, elapsed time.Duration) {
	if len(openPorts) == 0 {
		fmt.Println ("No open ports found.")
		return
	}
	for _, port := range openPorts {
		fmt.Printf("[OPEN] port %-5d - %s\n", port, ports.Name(port))
	}
	fmt.Printf("\nScan complete. %d open port(s) found in %.2fs\n", len(openPorts), elapsed.Seconds())
}