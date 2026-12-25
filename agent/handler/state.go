package handler

import (
	"sync"
	"time"

	"github.com/jake-garnier/proxmoxHomeLab/agent/collector"
)

// MetricsState holds the latest metrics, protected by a mutex. The host, Docker
// and the GPU are collected separately, so each has its own update method.
type MetricsState struct {
	Hostname string

	mu     sync.RWMutex
	latest Snapshot
}

// UpdateHost replaces the metrics read from the kernel.
func (s *MetricsState) UpdateHost(
	ts time.Time,
	cpu collector.CPUData,
	mem collector.MemoryData,
	disk collector.DiskData,
	net collector.NetworkData,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest.Timestamp = ts
	s.latest.CPU = cpu
	s.latest.Memory = mem
	s.latest.Disk = disk
	s.latest.Network = net
}

// UpdateDocker replaces the Docker metrics.
func (s *MetricsState) UpdateDocker(docker collector.DockerData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest.Docker = &docker
}

// UpdateGPU replaces the GPU metrics.
func (s *MetricsState) UpdateGPU(gpu collector.GPUData) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest.GPU = &gpu
}

// Snapshot holds a point-in-time copy of all metrics. Docker and GPU are nil
// until their first collection finishes.
type Snapshot struct {
	Hostname      string                `json:"hostname"`
	Timestamp     time.Time             `json:"timestamp"`
	UptimeSeconds float64               `json:"uptime_seconds"`
	CPU           collector.CPUData     `json:"cpu"`
	Memory        collector.MemoryData  `json:"memory"`
	Disk          collector.DiskData    `json:"disk"`
	Network       collector.NetworkData `json:"network"`
	Docker        *collector.DockerData `json:"docker"`
	GPU           *collector.GPUData    `json:"gpu"`
}

// Ready reports whether the host metrics have been collected yet.
func (s *MetricsState) Ready() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return !s.latest.Timestamp.IsZero()
}

// GetSnapshot returns a consistent snapshot of current metrics.
func (s *MetricsState) GetSnapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	snap := s.latest
	snap.Hostname = s.Hostname
	snap.UptimeSeconds = collector.ReadUptime()
	return snap
}
