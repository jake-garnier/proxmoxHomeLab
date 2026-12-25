package collector

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestParseGPUs(t *testing.T) {
	gpus := parseGPUs("0, NVIDIA GeForce RTX 2080 Ti, 1024, 11264, 37, 61, 120.52, 250.00\n" +
		"1, GRID RTX6000-4Q, 512, 4096, 0, [N/A], [N/A], [N/A]\n")
	if len(gpus) != 2 {
		t.Fatalf("got %d GPUs, want 2", len(gpus))
	}
	if gpus[0].Name != "NVIDIA GeForce RTX 2080 Ti" || *gpus[0].PowerDrawW != 120.52 {
		t.Errorf("got %+v", gpus[0])
	}
	if gpus[1].TemperatureC != nil {
		t.Error("[N/A] should be nil, not 0 degrees")
	}
	if *gpus[1].UtilizationPercent != 0 {
		t.Error("a real 0 should be kept")
	}
}

func TestStuckGPUQueryDoesNotBlock(t *testing.T) {
	release := make(chan struct{})
	calls := 0
	c := &GPUCollector{
		installed: true,
		timeout:   20 * time.Millisecond,
		query: func(context.Context) ([]GPUInfo, error) {
			calls++
			if calls == 1 {
				<-release // ignores its context, like a process stuck in the kernel
			}
			return []GPUInfo{{ID: 0}}, nil
		},
	}

	start := time.Now()
	for i := 0; i < 5; i++ {
		if c.Collect(context.Background()).Available {
			t.Fatal("a stuck GPU was reported as available")
		}
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("collections blocked for %s", took)
	}

	// Once the stuck query ends, metrics come back
	close(release)
	deadline := time.Now().Add(2 * time.Second)
	for !c.Collect(context.Background()).Available {
		if time.Now().After(deadline) {
			t.Fatal("did not recover")
		}
		time.Sleep(time.Millisecond)
	}
	if calls != 2 {
		t.Errorf("ran %d queries, want 2: only one may be in flight", calls)
	}
}

func TestGPUQueryError(t *testing.T) {
	c := &GPUCollector{installed: true, timeout: time.Second, query: func(context.Context) ([]GPUInfo, error) {
		return nil, errors.New("driver mismatch")
	}}
	if data := c.Collect(context.Background()); data.Available || !data.Installed {
		t.Errorf("got %+v, want installed but unavailable", data)
	}
}
