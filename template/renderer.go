package template

import (
	"embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/a7d-corp/i3-config-generator-go/config"
	"github.com/a7d-corp/i3-config-generator-go/monitor"
)

const embeddedTemplateName = "i3.tmpl"

//go:embed i3.tmpl
var embeddedTemplate embed.FS

// TemplateData is the data that the template receives.
type TemplateData struct {
	I3                  config.I3Config
	Colors              config.ColorConfig
	Layout              ResolvedLayoutConfig
	Keybindings         map[string]string
	ApplicationBindings map[string]string
	StartupPrograms     []string
	WindowOverrides     []string
	DetectedMonitors    *monitor.DetectedMonitors
}

// ResolvedLayoutConfig is a layout with the monitor roles changed to output names.
type ResolvedLayoutConfig struct {
	GapsInner          int
	GapsOuter          int
	MoveWorkspace      map[string]string
	WorkspaceToDisplay map[string]string
}

// Renderer renders the i3 config template.
type Renderer struct {
	templatePath string
}

// NewRenderer creates a Renderer. An empty templatePath selects the embedded template.
func NewRenderer(templatePath string) *Renderer {
	return &Renderer{templatePath: templatePath}
}

// Render returns the i3 config for the layout and the detected monitors.
func (r *Renderer) Render(cfg *config.Config, layoutName string, monitors *monitor.DetectedMonitors) (string, error) {
	if monitors == nil {
		return "", errors.New("no detected monitors")
	}

	layout, err := cfg.GetLayout(layoutName)
	if err != nil {
		return "", err
	}

	resolved, err := resolveLayoutReferences(layout, monitors)
	if err != nil {
		return "", fmt.Errorf("failed to resolve layout %q: %w", layoutName, err)
	}

	tmpl, err := r.loadTemplate()
	if err != nil {
		return "", err
	}

	data := &TemplateData{
		I3:                  cfg.I3,
		Colors:              cfg.Colors,
		Layout:              *resolved,
		Keybindings:         cfg.Keybindings,
		ApplicationBindings: cfg.ApplicationBindings,
		StartupPrograms:     cfg.StartupPrograms,
		WindowOverrides:     cfg.WindowOverrides,
		DetectedMonitors:    monitors,
	}

	var out strings.Builder
	if err := tmpl.Execute(&out, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}
	return out.String(), nil
}

// loadTemplate parses the template file from templatePath, or the embedded template.
func (r *Renderer) loadTemplate() (*template.Template, error) {
	if r.templatePath != "" {
		tmpl, err := template.ParseFiles(r.templatePath)
		if err != nil {
			return nil, fmt.Errorf("failed to parse template %s: %w", r.templatePath, err)
		}
		return tmpl, nil
	}

	tmpl, err := template.ParseFS(embeddedTemplate, embeddedTemplateName)
	if err != nil {
		return nil, fmt.Errorf("failed to parse embedded template: %w", err)
	}
	return tmpl, nil
}

// resolveLayoutReferences changes the monitor roles in a layout to output names.
func resolveLayoutReferences(layout *config.LayoutConfig, monitors *monitor.DetectedMonitors) (*ResolvedLayoutConfig, error) {
	moveWorkspace, err := resolveRoles(layout.MoveWorkspace, monitors)
	if err != nil {
		return nil, err
	}
	workspaceToDisplay, err := resolveRoles(layout.WorkspaceToDisplay, monitors)
	if err != nil {
		return nil, err
	}

	return &ResolvedLayoutConfig{
		GapsInner:          layout.GapsInner,
		GapsOuter:          layout.GapsOuter,
		MoveWorkspace:      moveWorkspace,
		WorkspaceToDisplay: workspaceToDisplay,
	}, nil
}

func resolveRoles(roles map[string]string, monitors *monitor.DetectedMonitors) (map[string]string, error) {
	resolved := make(map[string]string, len(roles))
	for key, role := range roles {
		name := monitors.GetMonitorByRole(role)
		if name == "" {
			return nil, fmt.Errorf("unknown monitor role: %s", role)
		}
		resolved[key] = name
	}
	return resolved, nil
}

// WriteFile writes content to path. It creates the parent directory if necessary.
func WriteFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}
	return nil
}
