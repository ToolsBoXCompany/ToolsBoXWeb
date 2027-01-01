package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"tbxm/internal/config"
	"tbxm/internal/server"
	"tbxm/internal/web"
)

const legacyConfigBanner = `
  !! LEGACY ENVIRONMENT CONFIGURATION IN USE !!
  TBXW is reading variables from the systemd environment instead of TBXWConfig.
  Please migrate to /opt/tbxm/TBXWConfig (chmod 755).
  Environment variable configuration will be removed in approximately 6 months.
  For longer environment variable support, use the Server Edition branch.
`

func main() {
	cfg, err := config.Load()
	if err == nil {
		if cfg.Source == config.SourceEnvironment {
			if cfg.FileError != "" {
				slog.Warn("configuration file unusable; using legacy environment variables",
					"path", config.Path(), "error", cfg.FileError)
			}
			fmt.Fprint(os.Stderr, legacyConfigBanner)
		}

		reload := func() (config.Config, http.Handler, error) {
			newCfg, err := config.Load()
			if err != nil {
				return config.Config{}, nil, err
			}
			if newCfg.Source == config.SourceEnvironment && newCfg.FileError != "" {
				slog.Warn("configuration file unusable; using legacy environment variables",
					"path", config.Path(), "error", newCfg.FileError)
			}
			return newCfg, web.NewHandler(newCfg), nil
		}
		err = server.Run(cfg, web.NewHandler(cfg), reload)
	}
	if err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
