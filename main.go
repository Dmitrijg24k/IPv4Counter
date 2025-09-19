package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"
)

func main() {
	var (
		filePath = flag.String("file", "", "Path to the IP addresses file")
		workers  = flag.Int("workers", runtime.NumCPU(), "Number of workers")
	)
	flag.Parse()

	if *filePath == "" {
		fmt.Println("Usage: ip-counter -file <file> [-workers <num>]")
		os.Exit(1)
	}

	if _, err := os.Stat(*filePath); os.IsNotExist(err) {
		log.Fatalf("File not found: %s", *filePath)
	}

	fmt.Printf("Processing %s with %d workers...\n", *filePath, *workers)

	start := time.Now()
	uniqueCount, err := CountUniqueIPs(*filePath, *workers)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Println("Done")
	fmt.Printf("Found %d unique IPs in %v\n", uniqueCount, time.Since(start))
}
