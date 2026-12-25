package collector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	dockerSocket = "/var/run/docker.sock"
	// For one whole collection. If Docker hangs halfway through one, it takes
	// the next one to notice, so an outage shows up within twice this long.
	dockerTimeout = 5 * time.Second
	// Docker takes over a second to answer each stats request, because it
	// samples twice to work out CPU usage.
	dockerStatsWorkers = 32
)

// DockerCollector uses the Docker Engine API via unix socket.
type DockerCollector struct {
	client  *http.Client
	baseURL string
	timeout time.Duration
	lastErr string
}

func NewDockerCollector() *DockerCollector {
	return &DockerCollector{
		// Requests carry no API version, so the daemon uses its own. A
		// pinned version stops working once Docker drops support for it.
		baseURL: "http://docker",
		timeout: dockerTimeout,
		client: &http.Client{
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
					var d net.Dialer
					return d.DialContext(ctx, "unix", dockerSocket)
				},
				MaxIdleConnsPerHost: dockerStatsWorkers,
			},
		},
	}
}

// Collect lists containers and their usage. If Docker cannot be reached,
// Available is false, which is different from having no containers.
func (c *DockerCollector) Collect(ctx context.Context) DockerData {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	data, err := c.collect(ctx)
	c.logChange(err)
	return data
}

func (c *DockerCollector) collect(ctx context.Context) (DockerData, error) {
	data := DockerData{Containers: []ContainerInfo{}}

	var version struct {
		Version string `json:"Version"`
	}
	if err := c.get(ctx, "/version", &version); err != nil {
		return data, err
	}

	var containers []dockerContainer
	if err := c.get(ctx, "/containers/json?all=true", &containers); err != nil {
		return data, err
	}

	data.Available = true
	data.DockerVersion = version.Version
	data.Containers = make([]ContainerInfo, len(containers))

	var wg sync.WaitGroup
	slots := make(chan struct{}, dockerStatsWorkers)
	for i, container := range containers {
		data.Containers[i] = ContainerInfo{
			Name:   cleanContainerName(container.Names),
			ID:     shortID(container.ID),
			Image:  container.Image,
			Status: container.Status,
			State:  container.State,
		}
		if container.State != "running" {
			data.TotalStopped++
			continue
		}
		data.TotalRunning++

		wg.Add(1)
		go func(info *ContainerInfo, id string) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()

			var stats dockerStats
			if err := c.get(ctx, "/containers/"+url.PathEscape(id)+"/stats?stream=false", &stats); err != nil {
				return // most often the container has just stopped
			}
			info.HasStats = true
			info.CPUPercent = calculateCPUPercent(&stats)
			info.MemoryBytes = stats.MemoryStats.used()
			info.MemoryLimit = stats.MemoryStats.Limit
		}(&data.Containers[i], container.ID)
	}
	wg.Wait()

	for _, c := range data.Containers {
		if c.State == "running" && !c.HasStats {
			data.MissingStats++
		}
	}

	return data, nil
}

// get fetches an API path and decodes the JSON response into out.
func (c *DockerCollector) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("docker API returned %s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("decoding docker API response: %w", err)
	}
	return nil
}

// logChange logs an error once instead of on every collection. A missing
// socket just means Docker is not installed.
func (c *DockerCollector) logChange(err error) {
	msg := ""
	if err != nil && !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, context.Canceled) {
		msg = err.Error()
	}
	if msg == c.lastErr {
		return
	}
	if msg != "" {
		log.Printf("Docker metrics unavailable: %s", msg)
	} else if err == nil {
		log.Print("Docker metrics available again")
	}
	c.lastErr = msg
}

type dockerContainer struct {
	ID     string   `json:"Id"`
	Names  []string `json:"Names"`
	Image  string   `json:"Image"`
	Status string   `json:"Status"`
	State  string   `json:"State"`
}

type dockerStats struct {
	CPUStats    cpuStats    `json:"cpu_stats"`
	PreCPUStats cpuStats    `json:"precpu_stats"`
	MemoryStats memoryStats `json:"memory_stats"`
}

type cpuStats struct {
	CPUUsage struct {
		TotalUsage uint64 `json:"total_usage"`
	} `json:"cpu_usage"`
	SystemCPUUsage uint64 `json:"system_cpu_usage"`
	OnlineCPUs     int    `json:"online_cpus"`
}

type memoryStats struct {
	Usage uint64            `json:"usage"`
	Limit uint64            `json:"limit"`
	Stats map[string]uint64 `json:"stats"`
}

// used subtracts reclaimable page cache, the same way "docker stats" does.
func (m memoryStats) used() uint64 {
	cache, ok := m.Stats["total_inactive_file"] // cgroup v1
	if !ok {
		cache = m.Stats["inactive_file"] // cgroup v2
	}
	if cache >= m.Usage {
		return m.Usage
	}
	return m.Usage - cache
}

func calculateCPUPercent(stats *dockerStats) float64 {
	cpu := delta(stats.CPUStats.CPUUsage.TotalUsage, stats.PreCPUStats.CPUUsage.TotalUsage)
	system := delta(stats.CPUStats.SystemCPUUsage, stats.PreCPUStats.SystemCPUUsage)
	if system == 0 {
		return 0
	}
	cpus := stats.CPUStats.OnlineCPUs
	if cpus == 0 {
		cpus = 1
	}
	return float64(cpu) / float64(system) * float64(cpus) * 100
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func cleanContainerName(names []string) string {
	if len(names) == 0 {
		return "unknown"
	}
	// Docker prepends "/" to container names
	return strings.TrimPrefix(names[0], "/")
}
