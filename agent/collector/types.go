package collector

// CPUData holds CPU usage metrics.
type CPUData struct {
	UsagePercent float64   `json:"usage_percent"`
	Cores        []float64 `json:"cores"`
	NumCores     int       `json:"num_cores"`
}

// MemoryData holds memory usage metrics.
type MemoryData struct {
	UsedBytes      uint64 `json:"used_bytes"`
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes"`
	SwapUsedBytes  uint64 `json:"swap_used_bytes"`
	SwapTotalBytes uint64 `json:"swap_total_bytes"`
}

// Partition holds disk usage for one mount point.
type Partition struct {
	Mount      string `json:"mount"`
	UsedBytes  uint64 `json:"used_bytes"`
	TotalBytes uint64 `json:"total_bytes"`
}

// DiskData holds disk usage and IO metrics.
type DiskData struct {
	Partitions       []Partition `json:"partitions"`
	ReadBytesPerSec  uint64      `json:"read_bytes_per_sec"`
	WriteBytesPerSec uint64      `json:"write_bytes_per_sec"`
}

// NetworkInterface holds metrics for one network interface.
type NetworkInterface struct {
	Name          string `json:"name"`
	RxBytesPerSec uint64 `json:"rx_bytes_per_sec"`
	TxBytesPerSec uint64 `json:"tx_bytes_per_sec"`
	RxBytesTotal  uint64 `json:"rx_bytes_total"`
	TxBytesTotal  uint64 `json:"tx_bytes_total"`
}

// NetworkData holds network IO metrics.
type NetworkData struct {
	Interfaces []NetworkInterface `json:"interfaces"`
}

// ContainerInfo holds metrics for one Docker container.
type ContainerInfo struct {
	Name        string  `json:"name"`
	ID          string  `json:"id"`
	Image       string  `json:"image"`
	Status      string  `json:"status"`
	State       string  `json:"state"`
	CPUPercent  float64 `json:"cpu_percent"`
	MemoryBytes uint64  `json:"memory_bytes"`
	MemoryLimit uint64  `json:"memory_limit"`
	HasStats    bool    `json:"has_stats"` // false if usage could not be read
}

// DockerData holds Docker container metrics.
type DockerData struct {
	Available     bool            `json:"available"` // false if Docker did not answer
	Containers    []ContainerInfo `json:"containers"`
	TotalRunning  int             `json:"total_running"`
	TotalStopped  int             `json:"total_stopped"`
	MissingStats  int             `json:"missing_stats"` // running, but usage could not be read
	DockerVersion string          `json:"docker_version"`
}

// GPUInfo holds metrics for one GPU. Values the card does not report are nil.
type GPUInfo struct {
	ID                 int      `json:"id"`
	Name               string   `json:"name"`
	MemoryUsedMB       *float64 `json:"memory_used_mb"`
	MemoryTotalMB      *float64 `json:"memory_total_mb"`
	UtilizationPercent *float64 `json:"utilization_percent"`
	TemperatureC       *float64 `json:"temperature_c"`
	PowerDrawW         *float64 `json:"power_draw_w"`
	PowerLimitW        *float64 `json:"power_limit_w"`
}

// GPUData holds GPU metrics for all GPUs.
type GPUData struct {
	Installed bool      `json:"installed"` // nvidia-smi exists on this host
	Available bool      `json:"available"` // nvidia-smi answered
	GPUs      []GPUInfo `json:"gpus"`
}
