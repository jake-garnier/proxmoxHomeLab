package collector

import (
	"bufio"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

// NetworkCollector reads /proc/net/dev for network interface stats.
type NetworkCollector struct {
	prev     map[string]rawInterface
	prevTime time.Time
}

type rawInterface struct {
	name    string
	rxBytes uint64
	txBytes uint64
}

func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{}
}

func (c *NetworkCollector) Collect() NetworkData {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return NetworkData{Interfaces: []NetworkInterface{}}
	}
	defer f.Close()
	return c.update(parseNetDev(f), time.Now())
}

func (c *NetworkCollector) update(cur []rawInterface, now time.Time) NetworkData {
	elapsed := now.Sub(c.prevTime).Seconds()
	result := make([]NetworkInterface, 0, len(cur))
	// Built fresh each time, so interfaces that go away (Docker creates and
	// removes veth pairs constantly) do not pile up.
	next := make(map[string]rawInterface, len(cur))

	for _, iface := range cur {
		ni := NetworkInterface{
			Name:         iface.name,
			RxBytesTotal: iface.rxBytes,
			TxBytesTotal: iface.txBytes,
		}
		if prev, ok := c.prev[iface.name]; ok {
			ni.RxBytesPerSec = perSecond(iface.rxBytes, prev.rxBytes, elapsed)
			ni.TxBytesPerSec = perSecond(iface.txBytes, prev.txBytes, elapsed)
		}
		next[iface.name] = iface
		result = append(result, ni)
	}

	c.prev = next
	c.prevTime = now
	return NetworkData{Interfaces: result}
}

// parseNetDev parses /proc/net/dev, skipping lo.
func parseNetDev(r io.Reader) []rawInterface {
	var interfaces []rawInterface
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		// The two header lines have no colon
		name, counters, ok := strings.Cut(scanner.Text(), ":")
		name = strings.TrimSpace(name)
		if !ok || name == "lo" {
			continue
		}
		fields := strings.Fields(counters)
		if len(fields) < 9 {
			continue
		}
		rx, errRx := strconv.ParseUint(fields[0], 10, 64)
		tx, errTx := strconv.ParseUint(fields[8], 10, 64)
		if errRx != nil || errTx != nil {
			continue
		}
		interfaces = append(interfaces, rawInterface{name: name, rxBytes: rx, txBytes: tx})
	}
	return interfaces
}
