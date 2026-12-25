package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func dockerWith(t *testing.T, handler http.HandlerFunc) *DockerCollector {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c := NewDockerCollector()
	c.client = server.Client()
	c.baseURL = server.URL
	return c
}

func TestDockerCollect(t *testing.T) {
	c := dockerWith(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version":
			w.Write([]byte(`{"Version":"29.0.0"}`))
		case "/containers/json":
			w.Write([]byte(`[
				{"Id":"0123456789abcdef","Names":["/web"],"State":"running"},
				{"Id":"short","Names":[],"State":"exited"},
				{"Id":"gone","Names":["/gone"],"State":"running"}]`))
		case "/containers/0123456789abcdef/stats":
			w.Write([]byte(`{
				"cpu_stats":{"cpu_usage":{"total_usage":300},"system_cpu_usage":2000,"online_cpus":4},
				"precpu_stats":{"cpu_usage":{"total_usage":100},"system_cpu_usage":1000},
				"memory_stats":{"usage":1000,"limit":4000,"stats":{"inactive_file":300}}}`))
		default:
			http.NotFound(w, r)
		}
	})

	data := c.Collect(context.Background())
	if !data.Available || data.TotalRunning != 2 || data.TotalStopped != 1 {
		t.Fatalf("got %+v", data)
	}
	web := data.Containers[0]
	if web.Name != "web" || web.ID != "0123456789ab" || web.CPUPercent != 80 || web.MemoryBytes != 700 {
		t.Errorf("web = %+v", web)
	}
	if exited := data.Containers[1]; exited.ID != "short" || exited.Name != "unknown" {
		t.Errorf("exited = %+v", exited)
	}
	if data.MissingStats != 1 {
		t.Errorf("missing stats = %d, want 1", data.MissingStats)
	}
	if data.Containers[2].HasStats {
		t.Error("a container whose stats failed should not report usage")
	}
}

func TestDockerErrorsAreNotAnEmptyHost(t *testing.T) {
	tests := map[string]http.HandlerFunc{
		"error status": func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, `{"message":"client version 1.43 is too old"}`, http.StatusBadRequest)
		},
		"bad JSON": func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>")) },
	}
	for name, handler := range tests {
		t.Run(name, func(t *testing.T) {
			if data := dockerWith(t, handler).Collect(context.Background()); data.Available {
				t.Errorf("got %+v, want unavailable", data)
			}
		})
	}
}

func TestDockerStatsRunInParallel(t *testing.T) {
	const delay = 100 * time.Millisecond
	c := dockerWith(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/version":
			w.Write([]byte(`{}`))
		case "/containers/json":
			w.Write([]byte(`[{"Id":"a","State":"running"},{"Id":"b","State":"running"},{"Id":"c","State":"running"},
				{"Id":"d","State":"running"},{"Id":"e","State":"running"},{"Id":"f","State":"running"}]`))
		default:
			time.Sleep(delay)
			w.Write([]byte(`{}`))
		}
	})
	start := time.Now()
	c.Collect(context.Background())
	if took := time.Since(start); took >= 4*delay {
		t.Errorf("took %s for 6 containers at %s each", took, delay)
	}
}

func TestCPUPercentAfterContainerRestart(t *testing.T) {
	var stats dockerStats
	stats.CPUStats.CPUUsage.TotalUsage = 5
	stats.PreCPUStats.CPUUsage.TotalUsage = 5000
	stats.CPUStats.SystemCPUUsage = 2000
	stats.PreCPUStats.SystemCPUUsage = 1000
	if got := calculateCPUPercent(&stats); got != 0 {
		t.Errorf("got %v, want 0", got)
	}
}

func TestHungDockerTimesOut(t *testing.T) {
	c := dockerWith(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	c.timeout = 50 * time.Millisecond
	done := make(chan DockerData, 1)
	go func() { done <- c.Collect(context.Background()) }()
	select {
	case data := <-done:
		if data.Available {
			t.Error("a hung Docker was reported as available")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still waiting on a hung Docker")
	}
	if NewDockerCollector().timeout <= 0 {
		t.Error("no default timeout")
	}
}

func TestContainerMemoryExcludesCache(t *testing.T) {
	for name, stats := range map[string]map[string]uint64{
		"cgroup v1": {"total_inactive_file": 300, "inactive_file": 1},
		"cgroup v2": {"inactive_file": 300},
	} {
		if got := (memoryStats{Usage: 1000, Stats: stats}).used(); got != 700 {
			t.Errorf("%s: got %d, want 700", name, got)
		}
	}
}
