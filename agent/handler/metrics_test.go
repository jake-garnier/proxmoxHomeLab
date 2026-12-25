package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jake-garnier/proxmoxHomeLab/agent/collector"
)

func scrape(t *testing.T, method string, state *MetricsState) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	MetricsHandler(rec, httptest.NewRequest(method, "/metrics", nil), state)
	return rec
}

func fullState() *MetricsState {
	value := func(v float64) *float64 { return &v }
	state := &MetricsState{Hostname: "h"}
	state.UpdateHost(time.Unix(1700000000, 0),
		collector.CPUData{UsagePercent: 12.5, Cores: []float64{10, 15}},
		collector.MemoryData{UsedBytes: 1, TotalBytes: 2, AvailableBytes: 3, SwapUsedBytes: 4},
		collector.DiskData{ReadBytesPerSec: 5, WriteBytesPerSec: 6, Partitions: []collector.Partition{
			{Mount: "/", UsedBytes: 7, TotalBytes: 8}, {Mount: "/home", UsedBytes: 9, TotalBytes: 10}}},
		collector.NetworkData{Interfaces: []collector.NetworkInterface{
			{Name: "eth0", RxBytesPerSec: 11, TxBytesPerSec: 12, RxBytesTotal: 13, TxBytesTotal: 14}, {Name: "docker0"}}},
	)
	state.UpdateDocker(collector.DockerData{Available: true, TotalRunning: 15, TotalStopped: 16, MissingStats: 17,
		Containers: []collector.ContainerInfo{
			{Name: "web", HasStats: true, CPUPercent: 18, MemoryBytes: 19}, {Name: "db", HasStats: true}, {Name: "old"}}})
	state.UpdateGPU(collector.GPUData{Installed: true, Available: true, GPUs: []collector.GPUInfo{
		{ID: 0, Name: "a", MemoryUsedMB: value(20), MemoryTotalMB: value(21), UtilizationPercent: value(22),
			TemperatureC: value(23), PowerDrawW: value(24.5)},
		{ID: 1, Name: "b", UtilizationPercent: value(0)}}})
	return state
}

func TestMetricsHandler(t *testing.T) {
	rec := scrape(t, http.MethodGet, fullState())
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := "\n" + rec.Body.String()
	for _, want := range []string{
		`cpu_usage_percent{host="h"} 12.5`,
		`cpu_core_usage_percent{host="h",core="1"} 15`,
		`memory_used_bytes{host="h"} 1`,
		`memory_total_bytes{host="h"} 2`,
		`memory_available_bytes{host="h"} 3`,
		`swap_used_bytes{host="h"} 4`,
		`disk_read_bytes_per_sec{host="h"} 5`,
		`disk_write_bytes_per_sec{host="h"} 6`,
		`disk_used_bytes{host="h",mount="/"} 7`,
		`disk_total_bytes{host="h",mount="/"} 8`,
		`network_rx_bytes_per_sec{host="h",iface="eth0"} 11`,
		`network_tx_bytes_per_sec{host="h",iface="eth0"} 12`,
		`network_rx_bytes_total{host="h",iface="eth0"} 13`,
		`network_tx_bytes_total{host="h",iface="eth0"} 14`,
		`docker_up{host="h"} 1`,
		`docker_containers_running{host="h"} 15`,
		`docker_containers_stopped{host="h"} 16`,
		`docker_containers_missing_stats{host="h"} 17`,
		`docker_container_cpu_percent{host="h",container="web"} 18`,
		`docker_container_memory_bytes{host="h",container="web"} 19`,
		`gpu_up{host="h"} 1`,
		`gpu_memory_used_mb{host="h",gpu="0",name="a"} 20`,
		`gpu_memory_total_mb{host="h",gpu="0",name="a"} 21`,
		`gpu_utilization_percent{host="h",gpu="0",name="a"} 22`,
		`gpu_utilization_percent{host="h",gpu="1",name="b"} 0`,
		`gpu_temperature_celsius{host="h",gpu="0",name="a"} 23`,
		`gpu_power_draw_watts{host="h",gpu="0",name="a"} 24.5`,
		`last_collection_timestamp_seconds{host="h"} 1700000000`,
	} {
		if !strings.Contains(body, "\nhomelab_"+want+"\n") {
			t.Errorf("missing %q", want)
		}
	}
	if !strings.Contains(body, "# TYPE homelab_network_rx_bytes_total counter\n") {
		t.Error("totals should be counters")
	}
	for _, unwanted := range []string{`gpu_temperature_celsius{host="h",gpu="1"`, `container="old"`} {
		if strings.Contains(body, unwanted) {
			t.Errorf("reported a value that was never read: %s", unwanted)
		}
	}
}

// Meaningful with -race: collection and scrapes happen at the same time.
func TestConcurrentUpdatesAndScrapes(t *testing.T) {
	state := fullState()
	var wg sync.WaitGroup
	for _, f := range []func(){
		func() {
			state.UpdateHost(time.Now(), collector.CPUData{}, collector.MemoryData{}, collector.DiskData{}, collector.NetworkData{})
		},
		func() { state.UpdateDocker(collector.DockerData{}) },
		func() { state.UpdateGPU(collector.GPUData{}) },
		func() { state.GetSnapshot() },
		func() { state.Ready() },
	} {
		wg.Add(1)
		go func(f func()) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				f()
			}
		}(f)
	}
	wg.Wait()
}

// Every metric needs a TYPE line, and all of its samples must follow it.
func TestMetricFamiliesAreGrouped(t *testing.T) {
	seen := map[string]bool{}
	current := ""
	for _, line := range strings.Split(strings.TrimSpace(scrape(t, http.MethodGet, fullState()).Body.String()), "\n") {
		if name, ok := strings.CutPrefix(line, "# TYPE "); ok {
			current = strings.Fields(name)[0]
			if seen[current] {
				t.Errorf("%s appears twice", current)
			}
			seen[current] = true
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if name, _, _ := strings.Cut(line, "{"); name != current {
			t.Errorf("sample %q is under %s", line, current)
		}
	}
}

func TestUnavailableIsNotZero(t *testing.T) {
	state := fullState()
	state.UpdateDocker(collector.DockerData{})
	state.UpdateGPU(collector.GPUData{Installed: true})
	body := scrape(t, http.MethodGet, state).Body.String()
	for _, want := range []string{`homelab_docker_up{host="h"} 0`, `homelab_gpu_up{host="h"} 0`} {
		if !strings.Contains(body, want+"\n") {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(body, "containers_running") {
		t.Error("container counts reported while Docker is down")
	}

	state.UpdateGPU(collector.GPUData{})
	if strings.Contains(scrape(t, http.MethodGet, state).Body.String(), "homelab_gpu") {
		t.Error("GPU metrics present on a host without a GPU")
	}
}

func TestDockerNotCheckedYetIsNotDown(t *testing.T) {
	state := &MetricsState{}
	state.UpdateHost(time.Now(), collector.CPUData{}, collector.MemoryData{}, collector.DiskData{}, collector.NetworkData{})
	if strings.Contains(scrape(t, http.MethodGet, state).Body.String(), "docker_up") {
		t.Error("docker_up reported before Docker was checked")
	}
}

func TestLabelEscaping(t *testing.T) {
	state := fullState()
	state.Hostname = "a\"b\\c\né"
	if body := scrape(t, http.MethodGet, state).Body.String(); !strings.Contains(body, `host="a\"b\\c\né"`) {
		t.Error("labels are not escaped the way Prometheus expects")
	}
}

func TestNotReadyBeforeFirstCollection(t *testing.T) {
	if code := scrape(t, http.MethodGet, &MetricsState{}).Code; code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", code)
	}
}

func TestMetricsHandlerRejectsPost(t *testing.T) {
	if code := scrape(t, http.MethodPost, &MetricsState{}).Code; code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", code)
	}
}
