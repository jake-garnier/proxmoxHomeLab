package collector

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
)

// CPUCollector reads /proc/stat to calculate CPU usage.
type CPUCollector struct {
	prev []cpuTimes
}

// cpuTimes holds cumulative jiffies for one "cpu" line of /proc/stat.
type cpuTimes struct {
	total uint64
	idle  uint64
}

func NewCPUCollector() *CPUCollector {
	return &CPUCollector{}
}

// Collect returns usage since the previous call. The first call only records a
// baseline, so its usage is 0.
func (c *CPUCollector) Collect() CPUData {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return CPUData{}
	}
	defer f.Close()
	return c.update(parseCPUStat(f))
}

func (c *CPUCollector) update(cur []cpuTimes) CPUData {
	if len(cur) == 0 {
		return CPUData{}
	}

	data := CPUData{NumCores: len(cur) - 1} // first entry is the aggregate
	if len(c.prev) == len(cur) {
		usages := make([]float64, len(cur))
		for i := range cur {
			usages[i] = usagePercent(cur[i], c.prev[i])
		}
		data.UsagePercent = usages[0]
		data.Cores = usages[1:]
	}
	c.prev = cur
	return data
}

func usagePercent(cur, prev cpuTimes) float64 {
	total := delta(cur.total, prev.total)
	idle := delta(cur.idle, prev.idle) // iowait is allowed to decrease
	if total == 0 {
		return 0
	}
	if idle > total {
		idle = total
	}
	return float64(total-idle) / float64(total) * 100
}

// parseCPUStat reads the cpu lines of /proc/stat. Index 0 is the aggregate
// line and the rest are individual cores.
func parseCPUStat(r io.Reader) []cpuTimes {
	var result []cpuTimes
	scanner := bufio.NewScanner(r)
	// The "intr" line has one field per interrupt and can outgrow the default
	// 64 KiB limit on large machines.
	scanner.Buffer(nil, 1<<20)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 6 || !strings.HasPrefix(fields[0], "cpu") {
			continue
		}

		// user, nice, system, idle, iowait, irq, softirq, steal. The guest
		// fields after these are already counted in user and nice.
		values := fields[1:]
		if len(values) > 8 {
			values = values[:8]
		}
		var t cpuTimes
		for i, field := range values {
			val, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				continue
			}
			t.total += val
			if i == 3 || i == 4 { // idle + iowait
				t.idle += val
			}
		}
		result = append(result, t)
	}
	return result
}
