package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/nullcroft/namecheap-domain-exporter/internal/config"
	"github.com/nullcroft/namecheap-domain-exporter/internal/exporter"
	"github.com/nullcroft/namecheap-domain-exporter/internal/namecheap"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client := namecheap.NewClient(cfg.Namecheap)
	server := exporter.Config{
		Address:         cfg.Server.Address,
		MetricsPath:     cfg.Server.MetricsPath,
		RefreshInterval: cfg.RefreshInterval,
	}

	if err := exporter.Run(ctx, client, server, logger); err != nil {
		logger.Error("exporter stopped", "error", err)
		os.Exit(1)
	}
}
