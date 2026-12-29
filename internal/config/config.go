package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// RecommendedPath is the recommended location for the configuration file.
	RecommendedPath = "/opt/tbxm/TBXWConfig"

	envConfigPath = "TBXM_CONFIG"
)

var knownKeys = map[string]bool{
	"TBXM_HOST":           true,
	"TBXM_PORT":           true,
	"TBXM_ROOT":           true,
	"TBXM_ALLOW_DOTFILES": true,
	"TBXM_COMPRESSION":    true,
	"TBXM_MAINTENANCE":    true,
}

type Config struct {
	Host string
	Port string
	Root string

	AllowDotfiles []string

	Compression bool

	Maintenance bool
}

// Path returns the configuration file path from TBXM_CONFIG. It returns an
// error when TBXM_CONFIG is unset or empty.
func Path() (string, error) {
	path := strings.TrimSpace(os.Getenv(envConfigPath))
	if path == "" {
		return "", errors.New("TBXM_CONFIG must be set")
	}
	return path, nil
}

// Load reads and validates the configuration file at path. Only the values in
// the file are used; other TBXM_* environment variables are ignored.
func Load(path string) (Config, error) {
	values, err := readFile(path)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{}

	if cfg.Host, err = requiredValue(values, "TBXM_HOST"); err != nil {
		return Config{}, err
	}
	if cfg.Port, err = requiredValue(values, "TBXM_PORT"); err != nil {
		return Config{}, err
	}
	port, err := strconv.ParseUint(cfg.Port, 10, 16)
	if err != nil || port == 0 {
		return Config{}, errors.New("TBXM_PORT must be an integer between 1 and 65535")
	}
	cfg.Port = strconv.FormatUint(port, 10)
	if cfg.Root, err = requiredValue(values, "TBXM_ROOT"); err != nil {
		return Config{}, err
	}

	info, err := os.Stat(cfg.Root)
	if err != nil || !info.IsDir() {
		return Config{}, errors.New("TBXM_ROOT must point to an existing directory")
	}

	if isFilesystemRoot(cfg.Root) {
		return Config{}, errors.New("TBXM_ROOT must not be the filesystem root")
	}

	cfg.AllowDotfiles, err = dotfilesFromValue("TBXM_ALLOW_DOTFILES", values["TBXM_ALLOW_DOTFILES"])
	if err != nil {
		return Config{}, err
	}
	if cfg.Compression, err = requiredBool(values, "TBXM_COMPRESSION"); err != nil {
		return Config{}, err
	}
	if cfg.Maintenance, err = requiredBool(values, "TBXM_MAINTENANCE"); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func readFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read configuration file %s: %w", path, err)
	}

	values := make(map[string]string)
	for i, raw := range strings.Split(string(data), "\n") {
		lineNo := i + 1
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("%s:%d: expected KEY=VALUE", path, lineNo)
		}
		key = strings.TrimSpace(key)
		if key == "" || strings.ContainsAny(key, " \t") {
			return nil, fmt.Errorf("%s:%d: invalid setting name %q", path, lineNo, key)
		}
		if !knownKeys[key] {
			return nil, fmt.Errorf("%s:%d: unknown setting %q", path, lineNo, key)
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		values[key] = value
	}
	return values, nil
}

// isFilesystemRoot also catches relative paths and symlinks leading to "/".
func isFilesystemRoot(dir string) bool {
	resolved, err := filepath.Abs(dir)
	if err == nil {
		resolved, err = filepath.EvalSymlinks(resolved)
	}
	return err == nil && filepath.Dir(resolved) == resolved
}

func requiredValue(values map[string]string, key string) (string, error) {
	value := values[key]
	if value == "" {
		return "", fmt.Errorf("%s must be set", key)
	}
	return value, nil
}

func requiredBool(values map[string]string, key string) (bool, error) {
	value, err := requiredValue(values, key)
	if err != nil {
		return false, err
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be true or false", key)
	}
	return parsed, nil
}

func dotfilesFromValue(key, value string) ([]string, error) {
	var names []string
	for _, name := range strings.Split(value, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\") || name == "." || name == ".." {
			return nil, fmt.Errorf("%s entries must be dot-prefixed names without slashes, got %q", key, name)
		}
		if strings.HasPrefix(strings.ToLower(name), ".ht") {
			return nil, fmt.Errorf("%s cannot allow .ht* files, got %q", key, name)
		}
		names = append(names, name)
	}
	return names, nil
}
