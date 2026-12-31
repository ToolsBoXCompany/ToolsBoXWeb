package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"tbxm/internal/config"
)

const (
	maxConnections = 1024
	maxHeaderBytes = 16 << 10
)

// ReloadFunc loads the new configuration and builds the handler that serves it.
type ReloadFunc func() (config.Config, http.Handler, error)

func Run(initialCfg config.Config, initialHandler http.Handler, reload ReloadFunc) error {
	var currentHandler atomic.Value
	currentHandler.Store(initialHandler)

	addr := net.JoinHostPort(initialCfg.Host, initialCfg.Port)
	srv := &http.Server{
		Addr: addr,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			currentHandler.Load().(http.Handler).ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    maxHeaderBytes,
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	reloadCh := make(chan os.Signal, 1)
	signal.Notify(reloadCh, syscall.SIGHUP)
	defer signal.Stop(reloadCh)

	serverErr := make(chan error, 1)
	serve := func(l net.Listener) {
		go func() {
			serverErr <- srv.Serve(limitListener(l, maxConnections))
		}()
	}
	serve(listener)

	slog.Info("server started", "address", addr)
	for {
		select {
		case err := <-serverErr:
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		case <-reloadCh:
			if reload == nil {
				continue
			}
			cfg, handler, err := reload()
			if err != nil {
				slog.Error("configuration reload failed", "error", err)
				continue
			}
			newAddr := net.JoinHostPort(cfg.Host, cfg.Port)
			if newAddr != addr {
				newListener, err := net.Listen("tcp", newAddr)
				if err != nil {
					slog.Error("configuration reload: cannot bind new address", "address", newAddr, "error", err)
				} else {
					_ = listener.Close()
					<-serverErr
					listener = newListener
					addr = newAddr
					serve(listener)
				}
			}
			currentHandler.Store(handler)
			slog.Info("configuration reloaded", "address", addr, "source", cfg.Source)
		case <-ctx.Done():
			slog.Info("shutdown requested")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := srv.Shutdown(shutdownCtx); err != nil {
				return err
			}
			return nil
		}
	}
}
