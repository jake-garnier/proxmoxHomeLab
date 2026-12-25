package collector

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
)

// MemoryCollector reads /proc/meminfo.
type MemoryCollector struct{}

func NewMemoryCollector() *MemoryCollector {
	return &MemoryCollector{}
}

func (c *MemoryCollector) Collect() MemoryData {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryData{}
	}
	defer f.Close()

	return memoryFrom(parseMemInfo(f))
}

func memoryFrom(info map[string]uint64) MemoryData {
	return MemoryData{
		TotalBytes:     info["MemTotal"] * 1024,
		AvailableBytes: info["MemAvailable"] * 1024,
		UsedBytes:      delta(info["MemTotal"], info["MemAvailable"]) * 1024,
		SwapTotalBytes: info["SwapTotal"] * 1024,
		SwapUsedBytes:  delta(info["SwapTotal"], info["SwapFree"]) * 1024,
	}
}

// parseMemInfo parses /proc/meminfo into a map of field name -> kB value.
func parseMemInfo(r io.Reader) map[string]uint64 {
	info := make(map[string]uint64)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		key, value, ok := strings.Cut(scanner.Text(), ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(strings.TrimSuffix(value, " kB"))
		if n, err := strconv.ParseUint(value, 10, 64); err == nil {
			info[strings.TrimSpace(key)] = n
		}
	}
	return info
}
