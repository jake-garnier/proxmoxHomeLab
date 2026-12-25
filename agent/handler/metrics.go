package handler

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// family is one metric with all of its samples. The Prometheus text format
// requires a metric's samples to be grouped together under its HELP and TYPE.
type family struct {
	name    string
	kind    string
	help    string
	samples []sample
}

type sample struct {
	labels []string // alternating name, value
	value  float64
}

func (f *family) add(value float64, labels ...string) {
	f.samples = append(f.samples, sample{labels, value})
}

// addOptional skips values that the hardware does not report.
func (f *family) addOptional(value *float64, labels ...string) {
	if value != nil {
		f.add(*value, labels...)
	}
}

var labelEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)

func (f *family) write(w io.Writer) {
	if len(f.samples) == 0 {
		return
	}
	fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n", f.name, f.help, f.name, f.kind)
	for _, s := range f.samples {
		pairs := make([]string, 0, len(s.labels)/2)
		for i := 0; i+1 < len(s.labels); i += 2 {
			pairs = append(pairs, s.labels[i]+`="`+labelEscaper.Replace(s.labels[i+1])+`"`)
		}
		fmt.Fprintf(w, "%s{%s} %s\n", f.name, strings.Join(pairs, ","), strconv.FormatFloat(s.value, 'f', -1, 64))
	}
}

// MetricsHandler returns metrics in Prometheus exposition format.
func MetricsHandler(w http.ResponseWriter, r *http.Request, state *MetricsState) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !state.Ready() {
		http.Error(w, "No metrics collected yet", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	for _, f := range buildFamilies(state.GetSnapshot()) {
		f.write(w)
	}
}

func buildFamilies(snap Snapshot) []*family {
	var families []*family
	metric := func(name, kind, help string) *family {
		f := &family{name: "homelab_" + name, kind: kind, help: help}
		families = append(families, f)
		return f
	}
	host := []string{"host", snap.Hostname}
	with := func(labels ...string) []string {
		return append(append([]string{}, host...), labels...)
	}

	// CPU
	metric("cpu_usage_percent", "gauge", "CPU usage across all cores.").add(snap.CPU.UsagePercent, host...)
	core := metric("cpu_core_usage_percent", "gauge", "CPU usage per core.")
	for i, usage := range snap.CPU.Cores {
		core.add(usage, with("core", strconv.Itoa(i))...)
	}

	// Memory
	metric("memory_used_bytes", "gauge", "Memory in use.").add(float64(snap.Memory.UsedBytes), host...)
	metric("memory_total_bytes", "gauge", "Total memory.").add(float64(snap.Memory.TotalBytes), host...)
	metric("memory_available_bytes", "gauge", "Memory available to new processes.").add(float64(snap.Memory.AvailableBytes), host...)
	metric("swap_used_bytes", "gauge", "Swap in use.").add(float64(snap.Memory.SwapUsedBytes), host...)

	// Disk
	diskUsed := metric("disk_used_bytes", "gauge", "Disk space in use.")
	diskTotal := metric("disk_total_bytes", "gauge", "Disk size.")
	for _, p := range snap.Disk.Partitions {
		diskUsed.add(float64(p.UsedBytes), with("mount", p.Mount)...)
		diskTotal.add(float64(p.TotalBytes), with("mount", p.Mount)...)
	}
	metric("disk_read_bytes_per_sec", "gauge", "Read rate summed over physical disks.").add(float64(snap.Disk.ReadBytesPerSec), host...)
	metric("disk_write_bytes_per_sec", "gauge", "Write rate summed over physical disks.").add(float64(snap.Disk.WriteBytesPerSec), host...)

	// Network
	rxRate := metric("network_rx_bytes_per_sec", "gauge", "Receive rate.")
	txRate := metric("network_tx_bytes_per_sec", "gauge", "Transmit rate.")
	rxTotal := metric("network_rx_bytes_total", "counter", "Bytes received.")
	txTotal := metric("network_tx_bytes_total", "counter", "Bytes transmitted.")
	for _, iface := range snap.Network.Interfaces {
		labels := with("iface", iface.Name)
		rxRate.add(float64(iface.RxBytesPerSec), labels...)
		txRate.add(float64(iface.TxBytesPerSec), labels...)
		rxTotal.add(float64(iface.RxBytesTotal), labels...)
		txTotal.add(float64(iface.TxBytesTotal), labels...)
	}

	// Docker. The counts are left out when Docker is down, because 0 would
	// look like a healthy host with nothing running.
	if snap.Docker != nil {
		metric("docker_up", "gauge", "Whether the Docker API answered.").add(boolValue(snap.Docker.Available), host...)
	}
	if snap.Docker != nil && snap.Docker.Available {
		metric("docker_containers_running", "gauge", "Running containers.").add(float64(snap.Docker.TotalRunning), host...)
		metric("docker_containers_stopped", "gauge", "Containers in any other state.").add(float64(snap.Docker.TotalStopped), host...)
		metric("docker_containers_missing_stats", "gauge", "Running containers whose usage could not be read.").add(float64(snap.Docker.MissingStats), host...)
		cpu := metric("docker_container_cpu_percent", "gauge", "Container CPU usage, where 100 is one full core.")
		memory := metric("docker_container_memory_bytes", "gauge", "Container memory in use, without page cache.")
		for _, c := range snap.Docker.Containers {
			if !c.HasStats {
				continue
			}
			cpu.add(c.CPUPercent, with("container", c.Name)...)
			memory.add(float64(c.MemoryBytes), with("container", c.Name)...)
		}
	}

	// GPU, only on hosts that have nvidia-smi
	if snap.GPU != nil && snap.GPU.Installed {
		metric("gpu_up", "gauge", "Whether nvidia-smi answered.").add(boolValue(snap.GPU.Available), host...)
		memUsed := metric("gpu_memory_used_mb", "gauge", "GPU memory in use, in MiB.")
		memTotal := metric("gpu_memory_total_mb", "gauge", "Total GPU memory, in MiB.")
		utilization := metric("gpu_utilization_percent", "gauge", "GPU utilization.")
		temperature := metric("gpu_temperature_celsius", "gauge", "GPU temperature.")
		power := metric("gpu_power_draw_watts", "gauge", "GPU power draw.")
		for _, gpu := range snap.GPU.GPUs {
			labels := with("gpu", strconv.Itoa(gpu.ID), "name", gpu.Name)
			memUsed.addOptional(gpu.MemoryUsedMB, labels...)
			memTotal.addOptional(gpu.MemoryTotalMB, labels...)
			utilization.addOptional(gpu.UtilizationPercent, labels...)
			temperature.addOptional(gpu.TemperatureC, labels...)
			power.addOptional(gpu.PowerDrawW, labels...)
		}
	}

	metric("uptime_seconds", "gauge", "System uptime.").add(snap.UptimeSeconds, host...)
	metric("last_collection_timestamp_seconds", "gauge", "When the host metrics were collected.").add(float64(snap.Timestamp.Unix()), host...)
	return families
}

func boolValue(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
