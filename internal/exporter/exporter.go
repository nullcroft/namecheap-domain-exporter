package exporter

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/nullcroft/namecheap-domain-exporter/internal/namecheap"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Config struct {
	Address         string
	MetricsPath     string
	RefreshInterval time.Duration
}

type DomainClient interface {
	Domains(ctx context.Context) ([]namecheap.Domain, error)
}

type exporter struct {
	client      DomainClient
	logger      *slog.Logger
	expiration  *prometheus.GaugeVec
	lastDomains map[string]struct{}
}

func Run(ctx context.Context, client DomainClient, cfg Config, logger *slog.Logger) error {
	exp := newExporter(client, logger)
	registry := prometheus.NewRegistry()
	registry.MustRegister(exp.expiration)

	mux := http.NewServeMux()
	mux.Handle(cfg.MetricsPath, promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go exp.start(ctx, cfg.RefreshInterval)
	go shutdownServer(ctx, server, logger)

	logger.Info("starting prometheus exporter", "address", cfg.Address, "metrics_path", cfg.MetricsPath)
	err := server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func shutdownServer(ctx context.Context, server *http.Server, logger *slog.Logger) {
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shut down server", "error", err)
	}
}

func newExporter(client DomainClient, logger *slog.Logger) *exporter {
	return &exporter{
		client: client,
		logger: logger,
		expiration: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "namecheap_domain_expiration_timestamp_seconds",
				Help: "Namecheap domain expiration date as a Unix timestamp.",
			},
			[]string{"domain"},
		),
		lastDomains: map[string]struct{}{},
	}
}

func (e *exporter) start(ctx context.Context, interval time.Duration) {
	e.refresh(ctx)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.refresh(ctx)
		}
	}
}

func (e *exporter) refresh(ctx context.Context) {
	domains, err := e.client.Domains(ctx)
	if err != nil {
		e.logger.Error("failed to refresh domains", "error", err)
		return
	}

	nextDomains := make(map[string]struct{}, len(domains))
	for _, d := range domains {
		nextDomains[d.Name] = struct{}{}
		e.expiration.WithLabelValues(d.Name).Set(float64(d.Expires.Unix()))
	}

	for name := range e.lastDomains {
		if _, ok := nextDomains[name]; !ok {
			e.expiration.DeleteLabelValues(name)
		}
	}

	e.lastDomains = nextDomains
	e.logger.Info("refreshed domains", "count", len(domains))
}
