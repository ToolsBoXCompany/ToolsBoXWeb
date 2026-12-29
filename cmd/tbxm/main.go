package main

import (
	"log/slog"
	"net/http"
	"os"

	"tbxm/internal/config"
	"tbxm/internal/server"
	"tbxm/internal/web"
)

func main() {
	path, err := config.Path()
	var cfg config.Config
	if err == nil {
		cfg, err = config.Load(path)
	}
	if err == nil {
		reload := func() (config.Config, http.Handler, error) {
			cfg, err := config.Load(path)
			if err != nil {
				return config.Config{}, nil, err
			}
			return cfg, web.NewHandler(cfg), nil
		}
		err = server.Run(cfg, web.NewHandler(cfg), reload)
	}
	if err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
