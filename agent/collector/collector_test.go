package collector

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPerSecond(t *testing.T) {
	tests := []struct {
		name      string
		cur, prev uint64
		elapsed   float64
		want      uint64
	}{
		{"normal", 3000, 1000, 2, 1000},
		{"counter reset", 10, 1000, 2, 0},
		{"no time passed", 3000, 1000, 0, 0},
	}
	for _, tt := range tests {
		if got := perSecond(tt.cur, tt.prev, tt.elapsed); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestCPUUsage(t *testing.T) {
	// Fields: user nice system idle iowait irq softirq steal guest guest_nice
	first := parseCPUStat(strings.NewReader(
		"cpu  100 0 100 800 0 0 0 0 50 0\ncpu0 100 0 100 800 0 0 0 0 50 0\nintr 5 0\nctxt 1\n"))
	second := parseCPUStat(strings.NewReader(
		"cpu  150 0 100 850 0 0 0 0 100 0\ncpu0 150 0 100 850 0 0 0 0 100 0\n"))

	c := NewCPUCollector()
	if got := c.update(first); got.UsagePercent != 0 || got.NumCores != 1 {
		t.Errorf("baseline = %+v, want no usage and 1 core", got)
	}
	// 50 of 100 new jiffies were busy. Guest time is already part of user.
	got := c.update(second)
	if got.UsagePercent != 50 || len(got.Cores) != 1 || got.Cores[0] != 50 {
		t.Errorf("usage = %+v, want 50", got)
	}
	// Counters going backwards must not wrap
	if got := c.update(first); got.UsagePercent != 0 {
		t.Errorf("usage after reset = %v, want 0", got.UsagePercent)
	}
}

func TestCPUUsageWhenIowaitDecreases(t *testing.T) {
	got := usagePercent(cpuTimes{total: 200, idle: 90}, cpuTimes{total: 100, idle: 100})
	if got != 100 {
		t.Errorf("got %v, want 100", got)
	}
}

func TestParseCPUStatLongInterruptLine(t *testing.T) {
	stat := "cpu 1 1 1 1 1 1 1 1\nintr " + strings.Repeat("0 ", 100_000) + "\ncpu0 1 1 1 1 1 1 1 1\n"
	if got := len(parseCPUStat(strings.NewReader(stat))); got != 2 {
		t.Errorf("got %d cpu lines, want 2", got)
	}
}

func TestParseMemInfo(t *testing.T) {
	info := parseMemInfo(strings.NewReader("MemTotal:       16000 kB\nMemAvailable:    4000 kB\nHugePages_Total:       3\n"))
	if info["MemTotal"] != 16000 || info["MemAvailable"] != 4000 || info["HugePages_Total"] != 3 {
		t.Errorf("got %v", info)
	}
}

func TestMemoryFrom(t *testing.T) {
	got := memoryFrom(map[string]uint64{"MemTotal": 16, "MemAvailable": 4, "SwapTotal": 8, "SwapFree": 7})
	want := MemoryData{TotalBytes: 16384, AvailableBytes: 4096, UsedBytes: 12288, SwapTotalBytes: 8192, SwapUsedBytes: 1024}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestIowaitCountsAsIdle(t *testing.T) {
	got := parseCPUStat(strings.NewReader("cpu 1 2 4 8 16 32 64 128 256 512\n"))
	if want := (cpuTimes{total: 255, idle: 24}); got[0] != want {
		t.Errorf("got %+v, want %+v", got[0], want)
	}
}

func TestRootPartitionUsage(t *testing.T) {
	root := collectPartitions()[0]
	if root.Mount != "/" || root.UsedBytes == 0 || root.UsedBytes >= root.TotalBytes {
		t.Errorf("got %+v", root)
	}
}

const diskStats = ` 259       0 nvme0n1 10 0 100 0 20 0 200 0 0 0 0
 259       1 nvme0n1p1 10 0 100 0 20 0 200 0 0 0 0
   8       0 sda 10 0 1000 0 20 0 2000 0 0 0 0
   8       1 sda1 10 0 1000 0 20 0 2000 0 0 0 0
 253       0 dm-0 10 0 1000 0 20 0 2000 0 0 0 0
`

func TestParseDiskStats(t *testing.T) {
	physical := map[string]bool{"nvme0n1": true, "sda": true}
	disks := parseDiskStats(strings.NewReader(diskStats), func(name string) bool { return physical[name] })

	if len(disks) != 2 {
		t.Fatalf("got %v, want nvme0n1 and sda", disks)
	}
	if got, want := disks["nvme0n1"], (diskIO{read: 100 * 512, write: 200 * 512}); got != want {
		t.Errorf("nvme0n1 = %+v, want %+v", got, want)
	}
}

func TestIsPhysicalDisk(t *testing.T) {
	sys := t.TempDir()
	// disk name -> the device it links to
	for disk, device := range map[string]string{
		"nvme0n1":    "nvme0",        // ordinary NVMe disk
		"nvme1n1":    "nvme-subsys1", // virtual multipath entry
		"nvme1c0n1":  "nvme1",        // the path behind it
		"mmcblk0":    "mmc0:0001",
		"cciss!c0d0": "c0d0",
		"dm-0":       "",
	} {
		dir := filepath.Join(sys, "block", disk)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if device == "" {
			continue
		}
		target := filepath.Join(sys, "devices", device)
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(dir, "device")); err != nil {
			t.Fatal(err)
		}
	}
	for name, want := range map[string]bool{
		"nvme0n1": true, "nvme1n1": false, "nvme1c0n1": true, "mmcblk0": true,
		"cciss/c0d0": true, "dm-0": false, "nvme0n1p1": false,
	} {
		if got := isPhysicalDiskIn(filepath.Join(sys, "block"), name); got != want {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
}

func TestDiskRates(t *testing.T) {
	start := time.Now()
	c := NewDiskCollector()
	c.update(map[string]diskIO{"nvme0n1": {read: 1000, write: 1000}}, start)

	// sda has just been plugged in, so its lifetime total is not a rate
	read, write := c.update(map[string]diskIO{
		"nvme0n1": {read: 3000, write: 5000},
		"sda":     {read: 1 << 40, write: 1 << 40},
	}, start.Add(2*time.Second))
	if read != 1000 || write != 2000 {
		t.Errorf("read %d write %d, want 1000 and 2000", read, write)
	}

	read, write = c.update(map[string]diskIO{"nvme0n1": {read: 0, write: 0}}, start.Add(4*time.Second))
	if read != 0 || write != 0 {
		t.Errorf("after reset: read %d write %d, want 0", read, write)
	}
}

const netDev = `Inter-|   Receive                                                |  Transmit
 face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed
    lo:    500       5    0    0    0     0          0         0      500       5    0    0    0     0       0          0
  eth0:   1000      10    0    0    0     0          0         0     2000      20    0    0    0     0       0          0
veth12:9000 1 0 0 0 0 0 0 9000 1 0 0 0 0 0 0
`

func TestNetworkRates(t *testing.T) {
	start := time.Now()
	c := NewNetworkCollector()
	first := c.update(parseNetDev(strings.NewReader(netDev)), start)
	if len(first.Interfaces) != 2 || first.Interfaces[0].Name != "eth0" || first.Interfaces[0].TxBytesTotal != 2000 {
		t.Fatalf("got %+v", first)
	}

	got := c.update([]rawInterface{
		{name: "eth0", rxBytes: 3000, txBytes: 10}, // tx was reset
	}, start.Add(2*time.Second)).Interfaces[0]
	if got.RxBytesPerSec != 1000 || got.TxBytesPerSec != 0 {
		t.Errorf("rx %d tx %d, want 1000 and 0", got.RxBytesPerSec, got.TxBytesPerSec)
	}
	if len(c.prev) != 1 {
		t.Errorf("still tracking removed interfaces: %v", c.prev)
	}
}
