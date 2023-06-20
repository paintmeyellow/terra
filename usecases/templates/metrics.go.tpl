// Package metrics геренирует метрики для Prometheus.
package metrics

import (
	"fmt"
	"net/http"
	"net/http/pprof"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

const (
	// DefaultPrometheusPort порт для метрики Prometheus по умолчанию.
	DefaultPrometheusPort = 9091
	prometheusNamespace   = "go-module-template" //nolint:deadcode,varcheck
)

// PrometheusMetrics описывает контролле Premetheus.
type PrometheusMetrics struct {
	registry *prometheus.Registry
	mux      *http.ServeMux
	geo      string
	// Перечисление метрик.
}

// NewPrometheus создаёт объект для работы с метриками.
//
//nolint:funlen
func NewPrometheus(geo string) *PrometheusMetrics {
	m := &PrometheusMetrics{
		registry: prometheus.NewRegistry(),
		geo:      geo,
	}
	m.registerMetrics()

	return m
}

// Start настраивает ротер и запускает сервер.
func (m *PrometheusMetrics) Start() {
	m.mux = http.NewServeMux()
	m.configureRoutes()
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", DefaultPrometheusPort),
		ReadHeaderTimeout: time.Second,
		Handler:           m.mux,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil {
			zap.L().Error("cannot listen and serve prometheus endpoint", zap.Error(err))
		}
	}()
}

func (m *PrometheusMetrics) registerMetrics() {
	m.registry.MustRegister(
		collectors.NewGoCollector(
			collectors.WithGoCollectorRuntimeMetrics(),
		),
	// Перечисление метрик из структуры PrometheusMetrics
	)
}

func (m *PrometheusMetrics) configureRoutes() {
	handler := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
	handler = promhttp.InstrumentMetricHandler(m.registry, handler)
	m.mux.Handle("/metrics", handler)
	m.mux.HandleFunc("/debug/pprof/", pprof.Index)
	m.mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	m.mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	m.mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	m.mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
}
