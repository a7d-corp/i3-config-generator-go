package monitor

import (
	"reflect"
	"testing"
)

func TestShellDetector_DetectMonitors(t *testing.T) {
	detector := NewShellDetector("printf 'eDP-1\\n\\n  HDMI-1  \\nDP-1\\n'", []string{"dummy1", "dummy2"})

	got, err := detector.DetectMonitors()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := DetectedMonitors{
		Primary: "eDP-1",
		Left:    "HDMI-1",
		Right:   "DP-1",
		All:     []string{"eDP-1", "HDMI-1", "DP-1"},
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

func TestShellDetector_DetectMonitors_Errors(t *testing.T) {
	tests := []struct {
		name    string
		command string
	}{
		{"command fails", "exit 1"},
		{"no output", "true"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewShellDetector(tt.command, nil).DetectMonitors(); err == nil {
				t.Error("expected error")
			}
		})
	}
}
