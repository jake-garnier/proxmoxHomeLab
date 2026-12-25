package collector

import (
	"context"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const gpuTimeout = 5 * time.Second

// GPUCollector reads GPU metrics via nvidia-smi.
type GPUCollector struct {
	installed bool
	timeout   time.Duration
	query     func(context.Context) ([]GPUInfo, error)
	pending   chan gpuResult // a query that has not finished yet
	failing   bool
}

type gpuResult struct {
	gpus []GPUInfo
	err  error
}

func NewGPUCollector() *GPUCollector {
	_, err := exec.LookPath("nvidia-smi")
	return &GPUCollector{installed: err == nil, timeout: gpuTimeout, query: queryGPUs}
}

// Collect never blocks for longer than the timeout.
//
// When a GPU or its driver hangs, nvidia-smi can get stuck inside the kernel,
// where even SIGKILL does not end it. A timeout on the command alone would then
// still wait forever. So the query runs in its own goroutine, and if it is
// stuck, later calls report the GPU as unavailable instead of starting more.
func (c *GPUCollector) Collect(ctx context.Context) GPUData {
	data := GPUData{Installed: c.installed, GPUs: []GPUInfo{}}
	if !c.installed {
		return data
	}

	wait := time.Duration(0)
	if c.pending == nil {
		wait = c.timeout
		pending := make(chan gpuResult, 1) // buffered, so the goroutine can always finish
		c.pending = pending
		go func() {
			queryCtx, cancel := context.WithTimeout(ctx, c.timeout)
			defer cancel()
			gpus, err := c.query(queryCtx)
			pending <- gpuResult{gpus, err}
		}()
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case res := <-c.pending:
		c.pending = nil
		if wait == 0 {
			// Left over from an earlier collection, so too old to report
			return data
		}
		if res.err != nil {
			c.setFailing(true, res.err.Error())
			return data
		}
		c.setFailing(false, "")
		data.Available = true
		data.GPUs = res.gpus
	case <-timer.C:
		c.setFailing(true, "nvidia-smi is not responding")
	case <-ctx.Done():
	}
	return data
}

func (c *GPUCollector) setFailing(failing bool, reason string) {
	if failing == c.failing {
		return
	}
	c.failing = failing
	if failing {
		log.Printf("GPU metrics unavailable: %s", reason)
	} else {
		log.Print("GPU metrics available again")
	}
}

func queryGPUs(ctx context.Context) ([]GPUInfo, error) {
	cmd := exec.CommandContext(ctx, "nvidia-smi",
		"--query-gpu=index,name,memory.used,memory.total,utilization.gpu,temperature.gpu,power.draw,power.limit",
		"--format=csv,noheader,nounits",
	)
	cmd.WaitDelay = time.Second // do not wait on a child that kept stdout open
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return parseGPUs(string(output)), nil
}

func parseGPUs(output string) []GPUInfo {
	gpus := []GPUInfo{}
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Split(line, ",")
		if len(fields) != 8 {
			continue
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		id, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		gpus = append(gpus, GPUInfo{
			ID:                 id,
			Name:               fields[1],
			MemoryUsedMB:       optionalFloat(fields[2]),
			MemoryTotalMB:      optionalFloat(fields[3]),
			UtilizationPercent: optionalFloat(fields[4]),
			TemperatureC:       optionalFloat(fields[5]),
			PowerDrawW:         optionalFloat(fields[6]),
			PowerLimitW:        optionalFloat(fields[7]),
		})
	}
	return gpus
}

// optionalFloat returns nil for values the card does not report, which
// nvidia-smi prints as "[N/A]". Reporting those as 0 would be wrong.
func optionalFloat(s string) *float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}
