package exporter

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/nullcroft/namecheap-domain-exporter/internal/namecheap"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestRefreshSetsExpirationMetric(t *testing.T) {
	expires := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	exp := newExporter(
		stubClient{domains: []namecheap.Domain{{Name: "example.com", Expires: expires}}},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	exp.refresh(context.Background())

	got := testutil.ToFloat64(exp.expiration.WithLabelValues("example.com"))
	if got != float64(expires.Unix()) {
		t.Fatalf("metric value = %f, want %d", got, expires.Unix())
	}
}

type stubClient struct {
	domains []namecheap.Domain
	err     error
}

func (s stubClient) Domains(ctx context.Context) ([]namecheap.Domain, error) {
	return s.domains, s.err
}
