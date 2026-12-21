package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a7d-corp/i3-config-generator-go/config"
	"github.com/a7d-corp/i3-config-generator-go/monitor"
)

var testMonitors = &monitor.DetectedMonitors{
	Primary: "eDP-1",
	Left:    "HDMI-1",
	Right:   "DP-1",
	All:     []string{"HDMI-1", "eDP-1", "DP-1"},
}

func testConfig() *config.Config {
	return &config.Config{
		I3: config.I3Config{ModKey: "Mod4"},
		Layouts: map[string]config.LayoutConfig{
			"two_mon": {
				GapsInner:          20,
				MoveWorkspace:      map[string]string{"Ctrl+Shift+1": "left_display"},
				WorkspaceToDisplay: map[string]string{"1": "left_display", "4": "primary_display", "5": "right_display"},
			},
			"no_mon": {},
		},
		Keybindings:         map[string]string{"XF86Search": "exec /usr/bin/pavucontrol"},
		ApplicationBindings: map[string]string{`[class="^Firefox$"]`: "1"},
		StartupPrograms:     []string{"/usr/bin/numlockx on"},
		WindowOverrides:     []string{`[window_role="pop-up"] floating enable`},
		Colors:              config.ColorConfig{Base00: "#1B2B34"},
	}
}

func assertContains(t *testing.T, out string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(out, w) {
			t.Errorf("output does not contain %q", w)
		}
	}
}

func TestResolveLayoutReferences(t *testing.T) {
	layout := &config.LayoutConfig{
		GapsInner:          20,
		MoveWorkspace:      map[string]string{"Ctrl+Shift+1": "left_display", "Ctrl+Shift+2": "right_display", "Ctrl+Shift+3": "primary_display"},
		WorkspaceToDisplay: map[string]string{"1": "left_display", "3": "right_display", "4": "primary_display"},
	}

	resolved, err := resolveLayoutReferences(layout, testMonitors)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved.GapsInner != 20 {
		t.Errorf("got GapsInner %d, want 20", resolved.GapsInner)
	}

	wantMove := map[string]string{"Ctrl+Shift+1": "HDMI-1", "Ctrl+Shift+2": "DP-1", "Ctrl+Shift+3": "eDP-1"}
	for k, v := range wantMove {
		if resolved.MoveWorkspace[k] != v {
			t.Errorf("MoveWorkspace[%s] = %s, want %s", k, resolved.MoveWorkspace[k], v)
		}
	}
	wantWS := map[string]string{"1": "HDMI-1", "3": "DP-1", "4": "eDP-1"}
	for k, v := range wantWS {
		if resolved.WorkspaceToDisplay[k] != v {
			t.Errorf("WorkspaceToDisplay[%s] = %s, want %s", k, resolved.WorkspaceToDisplay[k], v)
		}
	}
}

func TestResolveLayoutReferences_InvalidRole(t *testing.T) {
	layout := &config.LayoutConfig{MoveWorkspace: map[string]string{"Ctrl+Shift+1": "invalid_role"}}

	_, err := resolveLayoutReferences(layout, testMonitors)
	if err == nil || !strings.Contains(err.Error(), "unknown monitor role") {
		t.Errorf("expected unknown monitor role error, got: %v", err)
	}
}

func TestRender_EmbeddedTemplate(t *testing.T) {
	out, err := NewRenderer("").Render(testConfig(), "two_mon", testMonitors)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertContains(t, out,
		"set $mod Mod4",
		"set $base00 #1B2B34",
		"bindsym Ctrl+Shift+1 move workspace to output HDMI-1",
		"workspace 1 output HDMI-1",
		"workspace 4 output eDP-1",
		"workspace 5 output DP-1",
		"bindsym XF86Search exec /usr/bin/pavucontrol",
		`assign [class="^Firefox$"] 1`,
		"exec --no-startup-id xrandr --output eDP-1 --primary",
		"exec --no-startup-id /usr/bin/numlockx on",
		`for_window [window_role="pop-up"] floating enable`,
		"gaps inner 20",
		"gaps outer 0",
	)
}

func TestRender_TemplatedItemsHaveNoBlankLines(t *testing.T) {
	out, err := NewRenderer("").Render(testConfig(), "two_mon", testMonitors)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertContains(t, out,
		"workspace 10\n\n# move workspace to display\nbindsym Ctrl+Shift+1 move workspace to output HDMI-1\n\n# assign workspaces to displays\n",
		"# assign workspaces to displays\nworkspace 1 output HDMI-1\nworkspace 4 output eDP-1\nworkspace 5 output DP-1\n\n# -- per-application config -- #",
		"# bind programs to workspaces\nassign [class=\"^Firefox$\"] 1\n\n# -- miscellaneous config -- #",
		"--primary\nexec --no-startup-id /usr/bin/numlockx on\n\n# -- hotkey config -- #",
		"# -- hotkey config -- #\n\nbindsym XF86Search exec /usr/bin/pavucontrol\n\n# -- specific application config -- #",
		"# always floating\nfor_window [window_role=\"pop-up\"] floating enable\n\n# -- gaps-specific config -- #",
	)
}

func TestRender_EmptyLayoutHasNoBlankLines(t *testing.T) {
	out, err := NewRenderer("").Render(testConfig(), "no_mon", testMonitors)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertContains(t, out, "workspace 10\n\n# -- per-application config -- #")
}

func TestEmbeddedTemplate_HasNoHardcodedKeybindings(t *testing.T) {
	tmpl, err := embeddedTemplate.ReadFile(embeddedTemplateName)
	if err != nil {
		t.Fatalf("failed to read embedded template: %v", err)
	}
	for _, s := range []string{"# -- set custom keybindings -- #", "pamixer", "brillo", "playerctl", "floating-resize.sh", "todoist"} {
		if strings.Contains(string(tmpl), s) {
			t.Errorf("embedded template must not contain %q; put custom bindings in the keybindings config", s)
		}
	}
}

func TestEmbeddedTemplate_HasNoCredentials(t *testing.T) {
	tmpl, err := embeddedTemplate.ReadFile(embeddedTemplateName)
	if err != nil {
		t.Fatalf("failed to read embedded template: %v", err)
	}
	for _, s := range []string{"webhook", "curl", "/home/"} {
		if strings.Contains(string(tmpl), s) {
			t.Errorf("embedded template must not contain %q; put personal bindings in the keybindings config", s)
		}
	}
}

func TestRender_EmptyLayout(t *testing.T) {
	out, err := NewRenderer("").Render(testConfig(), "no_mon", testMonitors)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(out, "move workspace to output") || strings.Contains(out, "\nworkspace 1 output") {
		t.Error("an empty layout must not produce output bindings")
	}
}

func TestRender_CustomTemplate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom.tmpl")
	if err := os.WriteFile(path, []byte("mod={{.I3.ModKey}} primary={{.DetectedMonitors.Primary}}"), 0644); err != nil {
		t.Fatal(err)
	}

	out, err := NewRenderer(path).Render(testConfig(), "two_mon", testMonitors)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "mod=Mod4 primary=eDP-1" {
		t.Errorf("got %q", out)
	}
}

func TestRender_Errors(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.tmpl")

	tests := []struct {
		name     string
		renderer *Renderer
		layout   string
		monitors *monitor.DetectedMonitors
		wantErr  string
	}{
		{"missing custom template", NewRenderer(missing), "two_mon", testMonitors, missing},
		{"unknown layout", NewRenderer(""), "nope", testMonitors, "layout \"nope\" not found"},
		{"no monitors", NewRenderer(""), "two_mon", nil, "no detected monitors"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.renderer.Render(testConfig(), tt.layout, tt.monitors)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got: %v", tt.wantErr, err)
			}
		})
	}
}

func TestWriteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dir", "config")

	if err := WriteFile(path, "content"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "content" {
		t.Errorf("got %q, %v", got, err)
	}
}
