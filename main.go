package main

import (
	"fmt"
	"flag"
	"time"
	"portscanner/scanner"
)

func main() {
	host := flag.String("host", "localhost", "Host to scan")
	start := flag.Int("start", 1, "Start port")
	end := flag.Int("end", 1024, "End port")
	workers := flag.Int("workers", 100, "Number of concurrent workers")
	timeout := flag.Int("timeout", 200, "Connection timeout")
	flag.Parse()

	if *start > *end {
		fmt.Println("Start port must be less than or equal to end port")
		return
	}

	fmt.Printf("Scanning %s (ports %d-%d) with %d workers...\n", *host, *start, *end, *workers)

	t := time.Now()
	openPorts := scanner.Scan(
		*host, *start, *end, *workers, time.Duration(*timeout)*time.Millisecond,	
	)
	elasped := time.Since(t)

	scanner.PrintResults(*host, openPorts, elasped)
}