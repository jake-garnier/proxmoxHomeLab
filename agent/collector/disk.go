package collector

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// DiskCollector reads disk usage and IO stats.
type DiskCollector struct {
	prev     map[string]diskIO
	prevTime time.Time
}

// diskIO holds cumulative bytes for one block device.
type diskIO struct {
	read  uint64
	write uint64
}

func NewDiskCollector() *DiskCollector {
	return &DiskCollector{}
}

func (c *DiskCollector) Collect() DiskData {
	data := DiskData{Partitions: collectPartitions()}

	f, err := os.Open("/proc/diskstats")
	if err != nil {
		return data
	}
	defer f.Close()

	data.ReadBytesPerSec, data.WriteBytesPerSec = c.update(parseDiskStats(f, isPhysicalDisk), time.Now())
	return data
}

// update returns the summed read and write rates since the previous call.
// Rates are worked out per device, so a disk that is plugged in or removed
// does not show up as a burst of IO.
func (c *DiskCollector) update(cur map[string]diskIO, now time.Time) (read, write uint64) {
	elapsed := now.Sub(c.prevTime).Seconds()
	for name, io := range cur {
		if prev, ok := c.prev[name]; ok {
			read += perSecond(io.read, prev.read, elapsed)
			write += perSecond(io.write, prev.write, elapsed)
		}
	}
	c.prev = cur
	c.prevTime = now
	return read, write
}

// collectPartitions gets disk usage for common mount points.
func collectPartitions() []Partition {
	mounts := []string{"/"}

	// Check if /home is a separate partition
	var rootDev, homeDev syscall.Stat_t
	if syscall.Stat("/", &rootDev) == nil && syscall.Stat("/home", &homeDev) == nil {
		if rootDev.Dev != homeDev.Dev {
			mounts = append(mounts, "/home")
		}
	}

	partitions := []Partition{}
	for _, mount := range mounts {
		var stat syscall.Statfs_t
		if err := syscall.Statfs(mount, &stat); err != nil {
			continue
		}
		total := stat.Blocks * uint64(stat.Bsize)
		free := stat.Bfree * uint64(stat.Bsize)
		partitions = append(partitions, Partition{
			Mount:      mount,
			TotalBytes: total,
			UsedBytes:  delta(total, free),
		})
	}
	return partitions
}

// parseDiskStats reads cumulative IO from /proc/diskstats for every device
// that include accepts.
func parseDiskStats(r io.Reader, include func(name string) bool) map[string]diskIO {
	const sectorSize = 512 // diskstats always counts 512-byte sectors

	disks := make(map[string]diskIO)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 14 || !include(fields[2]) {
			continue
		}
		read, errRead := strconv.ParseUint(fields[5], 10, 64)
		written, errWrite := strconv.ParseUint(fields[9], 10, 64)
		if errRead != nil || errWrite != nil {
			continue
		}
		disks[fields[2]] = diskIO{read: read * sectorSize, write: written * sectorSize}
	}
	return disks
}

func isPhysicalDisk(name string) bool {
	return isPhysicalDiskIn("/sys/block", name)
}

// isPhysicalDiskIn reports whether name is a whole disk backed by a device.
//
// Guessing from the name does not work: sda1 is a partition, but nvme0n1 and
// mmcblk0 are whole disks. The kernel already knows. Only whole disks appear
// in /sys/block, and only ones with hardware (or a hypervisor) behind them
// have a device link. That also skips LVM, RAID and loop devices, whose IO
// would otherwise be counted twice.
func isPhysicalDiskIn(sysBlock, name string) bool {
	// sysfs replaces "/" in device names with "!", as in cciss!c0d0
	name = strings.ReplaceAll(name, "/", "!")
	device, err := filepath.EvalSymlinks(filepath.Join(sysBlock, name, "device"))
	if err != nil {
		return false
	}
	// With NVMe multipath one disk has several entries: a virtual one, linked
	// to a subsystem, and one per path. Every kernel counts IO on the paths,
	// and newer ones can count it on the virtual entry as well.
	return !strings.HasPrefix(filepath.Base(device), "nvme-subsys")
}
