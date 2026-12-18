package config

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/a7d-corp/i3-config-generator-go/monitor"
)

type Config struct {
	I3                  I3Config                `yaml:"i3"`
	MonitorDetection    MonitorConfig           `yaml:"monitor_detection"`
	Layouts             map[string]LayoutConfig `yaml:"layouts"`
	Keybindings         map[string]string       `yaml:"keybindings"`
	ApplicationBindings map[string]string       `yaml:"application_bindings"`
	StartupPrograms     []string                `yaml:"startup_programs"`
	WindowOverrides     []string                `yaml:"window_overrides"`
	Colors              ColorConfig             `yaml:"colors"`
}

type I3Config struct {
	ModKey  string `yaml:"mod_key"`
	BarFont string `yaml:"bar_font"`
}

type MonitorConfig struct {
	// UseNative selects X11 RandR detection. It has priority over DetectionCommand.
	UseNative bool   `yaml:"use_native"`
	Display   string `yaml:"display"`

	// DetectionCommand prints one output name on each line: the primary first,
	// then the others in left-to-right order.
	DetectionCommand string `yaml:"detection_command"`

	// DummyMonitors are the names for the left and right roles when those monitors are not connected.
	DummyMonitors []string `yaml:"dummy_monitors"`
}

type LayoutConfig struct {
	GapsInner          int               `yaml:"gaps_inner"`
	GapsOuter          int               `yaml:"gaps_outer"`
	MoveWorkspace      map[string]string `yaml:"move_workspace"`
	WorkspaceToDisplay map[string]string `yaml:"workspace_to_display"`
}

type ColorConfig struct {
	Base00 string `yaml:"base00"`
	Base01 string `yaml:"base01"`
	Base02 string `yaml:"base02"`
	Base03 string `yaml:"base03"`
	Base04 string `yaml:"base04"`
	Base05 string `yaml:"base05"`
	Base06 string `yaml:"base06"`
	Base07 string `yaml:"base07"`
	Base08 string `yaml:"base08"`
	Base09 string `yaml:"base09"`
	Base0A string `yaml:"base0A"`
	Base0B string `yaml:"base0B"`
	Base0C string `yaml:"base0C"`
	Base0D string `yaml:"base0D"`
	Base0E string `yaml:"base0E"`
	Base0F string `yaml:"base0F"`
}

// Validate checks if the configuration is valid.
func (c *Config) Validate() error {
	if c.I3.ModKey == "" {
		return errors.New("i3.mod_key is required")
	}
	if !c.MonitorDetection.UseNative && c.MonitorDetection.DetectionCommand == "" {
		return errors.New("monitor_detection needs use_native: true or a detection_command")
	}
	return nil
}

// GetLayout returns the layout with the given name.
func (c *Config) GetLayout(name string) (*LayoutConfig, error) {
	layout, ok := c.Layouts[name]
	if !ok {
		names := make([]string, 0, len(c.Layouts))
		for n := range c.Layouts {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("layout %q not found in config (available: %s)", name, strings.Join(names, ", "))
	}
	return &layout, nil
}

// CreateDetector returns the monitor detector that the configuration selects.
// Call it only on a configuration that passed Validate.
func (c *Config) CreateDetector() monitor.MonitorDetector {
	md := c.MonitorDetection
	if md.UseNative {
		return monitor.NewNativeDetector(md.Display, md.DummyMonitors)
	}
	return monitor.NewShellDetector(md.DetectionCommand, md.DummyMonitors)
}
