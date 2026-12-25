package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jake-garnier/proxmoxHomeLab/agent/handler"
)

func TestEveryRunsUntilCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	every(ctx, time.Millisecond, func() {
		calls++
		if calls == 3 {
			cancel()
		}
	})
	if calls != 3 {
		t.Errorf("ran %d times, want 3", calls)
	}
}

func TestRoutes(t *testing.T) {
	routes := routes(&handler.MetricsState{})
	for path, want := range map[string]int{
		"/health": http.StatusOK, "/metrics": http.StatusServiceUnavailable, "/api/v1/system": http.StatusServiceUnavailable,
	} {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != want {
			t.Errorf("%s: got %d, want %d", path, rec.Code, want)
		}
	}
}
