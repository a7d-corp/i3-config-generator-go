package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a7d-corp/i3-config-generator-go/monitor"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", path, err)
	}
}

func TestLoader_findConfigFile(t *testing.T) {
	dir := t.TempDir()
	loader := NewLoader(dir)

	if _, err := loader.findConfigFile(); err == nil {
		t.Error("expected error when no config file exists")
	}

	ymlPath := filepath.Join(dir, ConfigFileYML)
	writeFile(t, ymlPath, "test")
	if got, err := loader.findConfigFile(); err != nil || got != ymlPath {
		t.Errorf("got %q, %v; want %q", got, err, ymlPath)
	}

	yamlPath := filepath.Join(dir, ConfigFileYAML)
	writeFile(t, yamlPath, "test")
	if got, err := loader.findConfigFile(); err != nil || got != yamlPath {
		t.Errorf(".yaml must have priority over .yml: got %q, %v", got, err)
	}
}

func TestLoader_LoadFromFile(t *testing.T) {
	dir := t.TempDir()
	loader := NewLoader(dir)

	validConfig := `
i3:
  mod_key: "Mod4"

monitor_detection:
  detection_command: "echo eDP-1"
  dummy_monitors: ["dummy1", "dummy2"]

layouts:
  two_mon:
    gaps_inner: 20
    move_workspace:
      "Ctrl+Shift+1": "left_display"
    workspace_to_display:
      "1": "left_display"

keybindings:
  "XF86Search": "exec /usr/bin/pavucontrol"

application_bindings:
  "[class=\"^Firefox$\"]": "1"

colors:
  base00: "#1B2B34"
`
	path := filepath.Join(dir, "config.yaml")
	writeFile(t, path, validConfig)

	cfg, err := loader.LoadFromFile(path)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if cfg.I3.ModKey != "Mod4" {
		t.Errorf("got ModKey %q, want Mod4", cfg.I3.ModKey)
	}
	if cfg.Layouts["two_mon"].GapsInner != 20 {
		t.Errorf("got GapsInner %d, want 20", cfg.Layouts["two_mon"].GapsInner)
	}
	if got := cfg.Keybindings["XF86Search"]; got != "exec /usr/bin/pavucontrol" {
		t.Errorf("got keybinding %q", got)
	}

	invalidPath := filepath.Join(dir, "invalid.yaml")
	writeFile(t, invalidPath, "invalid: yaml: [")
	if _, err := loader.LoadFromFile(invalidPath); err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestLoader_Load(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ConfigFileYAML), "i3:\n  mod_key: Mod4\nmonitor_detection:\n  use_native: true\n")

	cfg, err := NewLoader(dir).Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.I3.ModKey != "Mod4" {
		t.Errorf("got ModKey %q, want Mod4", cfg.I3.ModKey)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{
			name:   "native detection",
			config: Config{I3: I3Config{ModKey: "Mod4"}, MonitorDetection: MonitorConfig{UseNative: true}},
		},
		{
			name:   "shell detection",
			config: Config{I3: I3Config{ModKey: "Mod4"}, MonitorDetection: MonitorConfig{DetectionCommand: "echo eDP-1"}},
		},
		{
			name:    "missing mod key",
			config:  Config{MonitorDetection: MonitorConfig{UseNative: true}},
			wantErr: true,
		},
		{
			name:    "no detection method",
			config:  Config{I3: I3Config{ModKey: "Mod4"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.config.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_GetLayout(t *testing.T) {
	cfg := Config{Layouts: map[string]LayoutConfig{
		"two_mon":   {GapsInner: 20},
		"one_mon":   {},
		"three_mon": {},
	}}

	layout, err := cfg.GetLayout("two_mon")
	if err != nil || layout.GapsInner != 20 {
		t.Errorf("got %+v, %v", layout, err)
	}

	_, err = cfg.GetLayout("nonexistent")
	if err == nil {
		t.Fatal("expected error for unknown layout")
	}
	if !strings.Contains(err.Error(), "one_mon, three_mon, two_mon") {
		t.Errorf("error must list the available layouts, got: %v", err)
	}
}

func TestConfig_CreateDetector(t *testing.T) {
	native := Config{MonitorDetection: MonitorConfig{UseNative: true, DetectionCommand: "echo x"}}
	if _, ok := native.CreateDetector().(*monitor.NativeDetector); !ok {
		t.Error("use_native must have priority over detection_command")
	}

	shell := Config{MonitorDetection: MonitorConfig{DetectionCommand: "echo x"}}
	if _, ok := shell.CreateDetector().(*monitor.ShellDetector); !ok {
		t.Error("expected a ShellDetector")
	}
}
