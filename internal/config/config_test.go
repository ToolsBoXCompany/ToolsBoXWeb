package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("TBXM_CONFIG", filepath.Join(t.TempDir(), "TBXWConfig"))
	t.Setenv("TBXM_HOST", "127.0.0.1")
	t.Setenv("TBXM_PORT", "8080")
	t.Setenv("TBXM_ROOT", t.TempDir())
	t.Setenv("TBXM_COMPRESSION", "true")
	t.Setenv("TBXM_MAINTENANCE", "false")
	t.Setenv("TBXM_HEALTHZ", "")
}

func clearRequiredEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"TBXM_HOST",
		"TBXM_PORT",
		"TBXM_ROOT",
		"TBXM_ALLOW_DOTFILES",
		"TBXM_COMPRESSION",
		"TBXM_MAINTENANCE",
		"TBXM_HEALTHZ",
	} {
		t.Setenv(key, "")
	}
}

func writeConfig(t *testing.T, overrides map[string]string) string {
	t.Helper()
	values := map[string]string{
		"TBXM_HOST":           "127.0.0.1",
		"TBXM_PORT":           "8080",
		"TBXM_ROOT":           t.TempDir(),
		"TBXM_COMPRESSION":    "true",
		"TBXM_MAINTENANCE":    "false",
		"TBXM_ALLOW_DOTFILES": "",
	}
	for key, value := range overrides {
		values[key] = value
	}
	var b strings.Builder
	b.WriteString("# TBXM configuration\n\n")
	for _, key := range []string{
		"TBXM_HOST",
		"TBXM_PORT",
		"TBXM_ROOT",
		"TBXM_ALLOW_DOTFILES",
		"TBXM_COMPRESSION",
		"TBXM_MAINTENANCE",
		"TBXM_HEALTHZ",
	} {
		if value, ok := values[key]; ok {
			b.WriteString(key + "=" + value + "\n")
		}
	}
	path := filepath.Join(t.TempDir(), "TBXWConfig")
	if err := os.WriteFile(path, []byte(b.String()), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func loadWith(t *testing.T, overrides map[string]string) (Config, error) {
	t.Helper()
	t.Setenv("TBXM_CONFIG", writeConfig(t, overrides))
	return Load()
}

func TestLoadMaintenance(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{"TBXM_MAINTENANCE": "true"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Maintenance {
		t.Error("Maintenance = false; want true")
	}
	if cfg.Source != SourceFile {
		t.Errorf("Source = %q; want %q", cfg.Source, SourceFile)
	}
}

func TestLoadMaintenanceFalse(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Maintenance {
		t.Error("Maintenance = true; want false")
	}
}

func TestLoadMaintenanceRejectsInvalidValue(t *testing.T) {
	if _, err := loadWith(t, map[string]string{"TBXM_MAINTENANCE": "yes"}); err == nil {
		t.Error("Load() succeeded; want an error for an invalid boolean")
	}
}

func TestLoadHealthzOptional(t *testing.T) {
	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Healthz {
		t.Error("Healthz = true; want false when TBXM_HEALTHZ is omitted")
	}

	cfg, err = loadWith(t, map[string]string{"TBXM_HEALTHZ": "true"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Healthz {
		t.Error("Healthz = false; want true")
	}

	cfg, err = loadWith(t, map[string]string{"TBXM_HEALTHZ": "false"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Healthz {
		t.Error("Healthz = true; want false")
	}
}

func TestLoadHealthzRejectsInvalidValue(t *testing.T) {
	if _, err := loadWith(t, map[string]string{"TBXM_HEALTHZ": "yes"}); err == nil {
		t.Error("Load() succeeded; want an error for an invalid boolean")
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, value := range []string{"0", "65536", "-1", "abc", "80a", "+80"} {
		t.Run(value, func(t *testing.T) {
			if _, err := loadWith(t, map[string]string{"TBXM_PORT": value}); err == nil {
				t.Errorf("Load() with TBXM_PORT=%q succeeded; want an error", value)
			}
		})
	}
}

func TestLoadAcceptsValidPorts(t *testing.T) {
	for _, value := range []string{"1", "8000", "65535"} {
		t.Run(value, func(t *testing.T) {
			cfg, err := loadWith(t, map[string]string{"TBXM_PORT": value})
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Port != value {
				t.Errorf("Port = %q; want %q", cfg.Port, value)
			}
		})
	}
}

func TestLoadRequiresVariablesExceptOptionalOnes(t *testing.T) {
	if _, err := loadWith(t, map[string]string{"TBXM_ALLOW_DOTFILES": ""}); err != nil {
		t.Errorf("Load() with empty TBXM_ALLOW_DOTFILES = %v; want success", err)
	}

	t.Run("TBXM_ALLOW_DOTFILES omitted", func(t *testing.T) {
		root := t.TempDir()
		content := "TBXM_HOST=127.0.0.1\nTBXM_PORT=8080\nTBXM_ROOT=" + root +
			"\nTBXM_COMPRESSION=true\nTBXM_MAINTENANCE=false\n"
		path := filepath.Join(t.TempDir(), "TBXWConfig")
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TBXM_CONFIG", path)
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() without TBXM_ALLOW_DOTFILES = %v; want success", err)
		}
		if len(cfg.AllowDotfiles) != 0 {
			t.Errorf("AllowDotfiles = %q; want empty", cfg.AllowDotfiles)
		}
	})

	t.Run("TBXM_MAINTENANCE omitted", func(t *testing.T) {
		root := t.TempDir()
		content := "TBXM_HOST=127.0.0.1\nTBXM_PORT=8080\nTBXM_ROOT=" + root +
			"\nTBXM_COMPRESSION=true\n"
		path := filepath.Join(t.TempDir(), "TBXWConfig")
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TBXM_CONFIG", path)
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() without TBXM_MAINTENANCE = %v; want success", err)
		}
		if cfg.Maintenance {
			t.Error("Maintenance = true; want false when omitted")
		}
	})

	for _, key := range []string{
		"TBXM_HOST",
		"TBXM_PORT",
		"TBXM_ROOT",
		"TBXM_COMPRESSION",
	} {
		t.Run(key, func(t *testing.T) {
			path := writeConfig(t, nil)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var lines []string
			for _, line := range strings.Split(string(data), "\n") {
				if !strings.HasPrefix(line, key+"=") {
					lines = append(lines, line)
				}
			}
			if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("TBXM_CONFIG", path)
			if _, err := Load(); err == nil {
				t.Errorf("Load() without %s succeeded; want an error", key)
			}
		})
	}
}

func TestLoadAllowsCommentsBlankLinesAndQuotes(t *testing.T) {
	root := t.TempDir()
	content := strings.Join([]string{
		"# comment",
		"",
		"TBXM_HOST = \"127.0.0.1\"",
		"TBXM_PORT=8000",
		"TBXM_ROOT='" + root + "'",
		"TBXM_ALLOW_DOTFILES=.nojekyll",
		"TBXM_COMPRESSION=true",
		"TBXM_MAINTENANCE=false",
	}, "\n")
	path := filepath.Join(t.TempDir(), "TBXWConfig")
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TBXM_CONFIG", path)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Root != root || len(cfg.AllowDotfiles) != 1 || cfg.AllowDotfiles[0] != ".nojekyll" {
		t.Errorf("Load() = %+v; unexpected parsed values", cfg)
	}
}

func TestLoadRejectsMalformedAndUnknownSettings(t *testing.T) {
	for name, content := range map[string]string{
		"missing equals": "TBXM_HOST 127.0.0.1\n",
		"unknown key":    "TBXM_UNKNOWN=true\n",
		"invalid name":   "=value\n",
	} {
		t.Run(name, func(t *testing.T) {
			clearRequiredEnv(t)
			path := filepath.Join(t.TempDir(), "TBXWConfig")
			if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("TBXM_CONFIG", path)
			if _, err := Load(); err == nil {
				t.Error("Load() succeeded; want an error")
			}
		})
	}
}

func TestLoadFileTakesPrecedenceOverEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TBXM_MAINTENANCE", "false")
	path := writeConfig(t, map[string]string{
		"TBXM_PORT":        "9090",
		"TBXM_MAINTENANCE": "true",
	})
	t.Setenv("TBXM_CONFIG", path)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Source != SourceFile {
		t.Errorf("Source = %q; want %q", cfg.Source, SourceFile)
	}
	if cfg.Port != "9090" || !cfg.Maintenance {
		t.Errorf("Load() = %+v; want values from configuration file", cfg)
	}
	if cfg.FileError != "" {
		t.Errorf("FileError = %q; want empty", cfg.FileError)
	}
}

func TestLoadFallsBackToEnvironment(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("TBXM_MAINTENANCE", "true")
	t.Setenv("TBXM_HEALTHZ", "true")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Source != SourceEnvironment {
		t.Errorf("Source = %q; want %q", cfg.Source, SourceEnvironment)
	}
	if !cfg.Maintenance {
		t.Error("Maintenance = false; want true from environment")
	}
	if !cfg.Healthz {
		t.Error("Healthz = false; want true from environment")
	}
	if cfg.FileError == "" {
		t.Error("FileError = empty; want the missing file error")
	}
}

func TestLoadInvalidFileFallsBackToEnvironment(t *testing.T) {
	setRequiredEnv(t)
	for name, content := range map[string]string{
		"unknown key":   "TBXM_HOST=127.0.0.1\nTBXM_UNKNOWN=true\n",
		"missing value": "TBXM_HOST=127.0.0.1\n",
		"malformed":     "not a setting\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "TBXWConfig")
			if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("TBXM_CONFIG", path)

			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Source != SourceEnvironment {
				t.Errorf("Source = %q; want %q", cfg.Source, SourceEnvironment)
			}
			if cfg.FileError == "" {
				t.Error("FileError = empty; want the file error")
			}
		})
	}
}

func TestLoadFailsWithoutFileOrEnvironment(t *testing.T) {
	clearRequiredEnv(t)
	t.Setenv("TBXM_CONFIG", filepath.Join(t.TempDir(), "TBXWConfig"))

	if _, err := Load(); err == nil {
		t.Error("Load() succeeded; want an error")
	}
}

func TestLoadFileReloadSeesChanges(t *testing.T) {
	path := writeConfig(t, map[string]string{"TBXM_MAINTENANCE": "false"})
	t.Setenv("TBXM_CONFIG", path)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Maintenance {
		t.Fatal("Maintenance = true; want false")
	}

	if err := os.WriteFile(path, []byte(strings.Replace(string(mustRead(t, path)), "TBXM_MAINTENANCE=false", "TBXM_MAINTENANCE=true", 1)), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Maintenance {
		t.Error("Maintenance = false after reload; want true")
	}
}

func TestPath(t *testing.T) {
	t.Setenv("TBXM_CONFIG", "")
	if got := Path(); got != RecommendedPath {
		t.Errorf("Path() = %q; want %q", got, RecommendedPath)
	}
	t.Setenv("TBXM_CONFIG", "   ")
	if got := Path(); got != RecommendedPath {
		t.Errorf("Path() = %q; want %q", got, RecommendedPath)
	}
	t.Setenv("TBXM_CONFIG", "/etc/tbxm/TBXWConfig")
	if got := Path(); got != "/etc/tbxm/TBXWConfig" {
		t.Errorf("Path() = %q; want /etc/tbxm/TBXWConfig", got)
	}
}

func TestLoadRejectsApacheFiles(t *testing.T) {
	for _, value := range []string{".htaccess", ".htpasswd", ".nojekyll,.HTPasswd"} {
		t.Run(value, func(t *testing.T) {
			if _, err := loadWith(t, map[string]string{"TBXM_ALLOW_DOTFILES": value}); err == nil {
				t.Errorf("Load() with TBXM_ALLOW_DOTFILES=%q succeeded; want an error", value)
			}
		})
	}
}

func TestLoadRejectsFilesystemRoot(t *testing.T) {
	link := filepath.Join(t.TempDir(), "root")
	if err := os.Symlink("/", link); err != nil {
		t.Skip(err)
	}
	for _, value := range []string{"/", "//", "/..", link} {
		t.Run(value, func(t *testing.T) {
			if _, err := loadWith(t, map[string]string{"TBXM_ROOT": value}); err == nil {
				t.Errorf("Load() with TBXM_ROOT=%q succeeded; want an error", value)
			}
		})
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
