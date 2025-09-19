package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parseIPv4ToUint32(ipStr string) (uint32, error) {
	ipStr = strings.TrimSpace(ipStr)
	bytes := strings.Split(ipStr, ".")
	if len(bytes) != 4 {
		return 0, fmt.Errorf("invalid IP format: expected 4 bytes, got %d", len(bytes))
	}
	var result uint32
	for i, byteStr := range bytes {
		u, err := strconv.ParseUint(byteStr, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid byte '%s' at position %d: %w", byteStr, i, err)
		}
		if u > 255 {
			return 0, fmt.Errorf("byte %d out of range 0-255: %d", i, u)
		}
		result = (result << 8) | uint32(u)
	}
	return result, nil
}
