package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jake-garnier/proxmoxHomeLab/agent/collector"
	"github.com/jake-garnier/proxmoxHomeLab/agent/handler"
)

var version = "dev"

func main() {
	listen := flag.String("listen", "127.0.0.1:9100", "Address to serve on. There is no authentication, so only use a trusted network")
	interval := flag.Duration("interval", 5*time.Second, "Time between collections, at least 1s")
	flag.Parse()
	if *interval < time.Second {
		fmt.Fprintln(os.Stderr, "--interval must be at least 1s")
		os.Exit(2)
	}

	if err := run(*listen, *interval); err != nil {
		log.Fatal(err)
	}
}

func run(listen string, interval time.Duration) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	hostname, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("reading hostname: %w", err)
	}
	log.Printf("homelab-agent %s starting on %s, interval %s", version, hostname, interval)

	state := &handler.MetricsState{Hostname: hostname}
	collectors := newCollectors()
	collected := make(chan struct{})
	go func() {
		defer close(collected)
		collectors.run(ctx, state, interval)
	}()

	server := &http.Server{
		Addr:         listen,
		Handler:      routes(state),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  2 * time.Minute,
	}
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Listening on %s", listen)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("HTTP server: %w", err)
	case <-ctx.Done():
	}

	log.Print("Shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("shutting down: %w", err)
	}
	<-collected
	return nil
}

func routes(state *handler.MetricsState) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/system", func(w http.ResponseWriter, r *http.Request) {
		handler.SystemHandler(w, r, state)
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		handler.MetricsHandler(w, r, state)
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "healthy", "version": version})
	})
	return mux
}

type collectors struct {
	cpu    *collector.CPUCollector
	memory *collector.MemoryCollector
	disk   *collector.DiskCollector
	net    *collector.NetworkCollector
	docker *collector.DockerCollector
	gpu    *collector.GPUCollector
}

func newCollectors() *collectors {
	return &collectors{
		cpu:    collector.NewCPUCollector(),
		memory: collector.NewMemoryCollector(),
		disk:   collector.NewDiskCollector(),
		net:    collector.NewNetworkCollector(),
		docker: collector.NewDockerCollector(),
		gpu:    collector.NewGPUCollector(),
	}
}

// run collects until ctx is cancelled. Docker and the GPU driver can both hang,
// so each has its own loop and cannot hold up the host metrics.
func (c *collectors) run(ctx context.Context, state *handler.MetricsState, interval time.Duration) {
	var wg sync.WaitGroup
	loop := func(collect func()) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			every(ctx, interval, collect)
		}()
	}
	loop(func() { state.UpdateDocker(c.docker.Collect(ctx)) })
	loop(func() { state.UpdateGPU(c.gpu.Collect(ctx)) })

	// Rates need two readings, so take a baseline before the first real one.
	c.cpu.Collect()
	c.disk.Collect()
	c.net.Collect()
	select {
	case <-time.After(time.Second):
		every(ctx, interval, func() {
			state.UpdateHost(time.Now(), c.cpu.Collect(), c.memory.Collect(), c.disk.Collect(), c.net.Collect())
		})
	case <-ctx.Done():
	}
	wg.Wait()
}

// every calls f right away and then on each interval until ctx is cancelled.
func every(ctx context.Context, interval time.Duration, f func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		f()
		select {
		case <-ticker.C:
		case <-ctx.Done():
		}
	}
}
