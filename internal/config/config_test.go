package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	return Load(writeConfig(t, overrides))
}

func TestLoadMaintenance(t *testing.T) {
	cfg, err := loadWith(t, map[string]string{"TBXM_MAINTENANCE": "true"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Maintenance {
		t.Error("Maintenance = false; want true")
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

func TestLoadRequiresVariablesExceptAllowDotfiles(t *testing.T) {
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
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("Load() without TBXM_ALLOW_DOTFILES = %v; want success", err)
		}
		if len(cfg.AllowDotfiles) != 0 {
			t.Errorf("AllowDotfiles = %q; want empty", cfg.AllowDotfiles)
		}
	})

	for _, key := range []string{
		"TBXM_HOST",
		"TBXM_PORT",
		"TBXM_ROOT",
		"TBXM_COMPRESSION",
		"TBXM_MAINTENANCE",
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
			if _, err := Load(path); err == nil {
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

	cfg, err := Load(path)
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
			path := filepath.Join(t.TempDir(), "TBXWConfig")
			if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
				t.Fatal(err)
			}
			if _, err := Load(path); err == nil {
				t.Error("Load() succeeded; want an error")
			}
		})
	}
}

func TestLoadRejectsMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "TBXWConfig")); err == nil {
		t.Error("Load() succeeded; want an error for a missing file")
	}
}

func TestLoadIgnoresEnvironmentVariables(t *testing.T) {
	t.Setenv("TBXM_HOST", "0.0.0.0")
	t.Setenv("TBXM_MAINTENANCE", "true")

	cfg, err := loadWith(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Maintenance {
		t.Errorf("Load() picked up environment variables: %+v", cfg)
	}
}

func TestPath(t *testing.T) {
	for _, value := range []string{"", "   "} {
		t.Setenv("TBXM_CONFIG", value)
		if _, err := Path(); err == nil {
			t.Errorf("Path() with TBXM_CONFIG=%q succeeded; want an error", value)
		}
	}
	t.Setenv("TBXM_CONFIG", "/etc/tbxm/TBXWConfig")
	got, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if got != "/etc/tbxm/TBXWConfig" {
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
