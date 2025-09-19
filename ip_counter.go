package main

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

type IPv4Shard struct {
	counter map[uint32]struct{}
}

type IPWork struct {
	ShardID int
	IP      uint32
}

type IPv4Handler struct {
	workers    int
	ipv4Shards []*IPv4Shard
	useBitset  bool
	bitset     []uint64
}

func NewIPv4Handler(workers int, useBitset bool) *IPv4Handler {
	if useBitset {
		bitsetSize := (1 << 32) / 64
		bitset := make([]uint64, bitsetSize)
		return &IPv4Handler{
			workers:    workers,
			ipv4Shards: nil,
			useBitset:  true,
			bitset:     bitset,
		}
	} else {
		shards := make([]*IPv4Shard, workers)
		for i := 0; i < workers; i++ {
			shards[i] = &IPv4Shard{
				counter: make(map[uint32]struct{}),
			}
		}
		return &IPv4Handler{
			workers:    workers,
			ipv4Shards: shards,
			useBitset:  false,
			bitset:     nil,
		}
	}
}

func (h *IPv4Handler) addIP(shardId int, ip uint32) {
	if h.useBitset {
		uint64Index := ip / 64
		bitIndex := ip % 64
		h.bitset[uint64Index] |= 1 << bitIndex
	} else {
		workerID := shardId % len(h.ipv4Shards)
		h.ipv4Shards[workerID].counter[ip] = struct{}{}
	}
}

func (h *IPv4Handler) getTotalUniqueCount() int {
	if h.useBitset {
		count := 0
		for _, word := range h.bitset {
			if word != 0 {
				count += bitCount(word)
			}
		}
		fmt.Printf("Total unique IPs: %d\n", count)
		return count
	} else {
		totalUnique := 0
		for _, shard := range h.ipv4Shards {
			totalUnique += len(shard.counter)
		}
		fmt.Printf("Total unique IPs: %d\n", totalUnique)
		return totalUnique
	}
}

func (h *IPv4Handler) worker(workChan <-chan IPWork, wg *sync.WaitGroup) {
	defer wg.Done()
	for work := range workChan {
		h.addIP(work.ShardID, work.IP)
	}
}

func CountUniqueIPs(filePath string, workers int) (int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return 0, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return 0, fmt.Errorf("failed to get file info: %w", err)
	}
	fileSize := fileInfo.Size()

	useBitset := fileSize > 1024*1024*1024
	if useBitset {
		fmt.Printf("Large file detected (%d MB). Using bitset mode (512MB fixed memory).\n", fileSize/(1024*1024))
	} else {
		fmt.Printf("Small file detected (%d MB). Using map mode.\n", fileSize/(1024*1024))
	}

	handler := NewIPv4Handler(workers, useBitset)
	workChs := make([]chan IPWork, workers)
	for i := 0; i < workers; i++ {
		workChs[i] = make(chan IPWork, 1000)
	}

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go handler.worker(workChs[i], &wg)
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	lineCount := 0
	fmt.Printf("Processing...\n")

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		ip, err := parseIPv4ToUint32(line)
		if err != nil {
			continue
		}

		shardID := int(ip >> 24)
		workerID := shardID % workers

		workChs[workerID] <- IPWork{
			ShardID: shardID,
			IP:      ip,
		}
		lineCount++

		if lineCount%1000000 == 0 {
			fmt.Printf("Processed %d lines...\n", lineCount)
		}
	}

	if err := scanner.Err(); err != nil {
		for i := 0; i < workers; i++ {
			close(workChs[i])
		}
		wg.Wait()
		return 0, fmt.Errorf("error reading file: %w", err)
	}

	fmt.Printf("Finished reading %d lines. Counting unique IPs...\n", lineCount)

	for i := 0; i < workers; i++ {
		close(workChs[i])
	}
	wg.Wait()

	return handler.getTotalUniqueCount(), nil
}

func bitCount(x uint64) int {
	count := 0
	for x != 0 {
		count++
		x &= x - 1
	}
	return count
}
