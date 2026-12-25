package collector

import (
	"os"
	"strconv"
	"strings"
)

// ReadUptime returns the system uptime in seconds from /proc/uptime.
func ReadUptime() float64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}

	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return 0
	}

	uptime, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}

	return uptime
}
