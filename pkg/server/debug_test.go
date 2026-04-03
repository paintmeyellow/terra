// Package server
package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_routes(t *testing.T) {
	mux := routes()
	tests := []struct {
		name       string
		url        string
		statusCode int
	}{
		{
			name:       "Prometheus metrics",
			url:        "/metrics",
			statusCode: http.StatusOK,
		},
		{
			name:       "Pprof index",
			url:        "/debug/pprof/",
			statusCode: http.StatusOK,
		},
		{
			name:       "Pprof cmdline",
			url:        "/debug/pprof/cmdline",
			statusCode: http.StatusOK,
		},
		{
			name:       "Pprof profile (query to avoid long wait)",
			url:        "/debug/pprof/profile?seconds=1",
			statusCode: http.StatusOK,
		},
		{
			name:       "Non-existent route",
			url:        "/unknown",
			statusCode: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.url, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			assert.Equal(t, rec.Code, tt.statusCode)
		})
	}
}
