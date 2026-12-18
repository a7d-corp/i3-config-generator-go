package monitor

import (
	"reflect"
	"testing"
)

func TestAssignRoles(t *testing.T) {
	dummies := []string{"dummy1", "dummy2"}

	tests := []struct {
		name    string
		primary string
		ordered []string
		dummies []string
		want    DetectedMonitors
	}{
		{
			name:    "laptop only",
			primary: "eDP-1",
			ordered: []string{"eDP-1"},
			dummies: dummies,
			want:    DetectedMonitors{Primary: "eDP-1", Left: "dummy1", Right: "dummy2", All: []string{"eDP-1"}},
		},
		{
			name:    "laptop and one external",
			primary: "eDP-1",
			ordered: []string{"eDP-1", "HDMI-1"},
			dummies: dummies,
			want:    DetectedMonitors{Primary: "eDP-1", Left: "HDMI-1", Right: "dummy2", All: []string{"eDP-1", "HDMI-1"}},
		},
		{
			name:    "primary is not a candidate for left or right",
			primary: "eDP-1",
			ordered: []string{"DP-1", "DP-2", "eDP-1"},
			dummies: dummies,
			want:    DetectedMonitors{Primary: "eDP-1", Left: "DP-1", Right: "DP-2", All: []string{"DP-1", "DP-2", "eDP-1"}},
		},
		{
			name:    "primary in the middle",
			primary: "eDP-1",
			ordered: []string{"DP-2", "eDP-1", "DP-1"},
			dummies: dummies,
			want:    DetectedMonitors{Primary: "eDP-1", Left: "DP-2", Right: "DP-1", All: []string{"DP-2", "eDP-1", "DP-1"}},
		},
		{
			name:    "unknown primary falls back to first output",
			primary: "",
			ordered: []string{"DP-1", "DP-2"},
			dummies: dummies,
			want:    DetectedMonitors{Primary: "DP-1", Left: "DP-2", Right: "dummy2", All: []string{"DP-1", "DP-2"}},
		},
		{
			name:    "primary not in list falls back to first output",
			primary: "HDMI-9",
			ordered: []string{"DP-1"},
			dummies: dummies,
			want:    DetectedMonitors{Primary: "DP-1", Left: "dummy1", Right: "dummy2", All: []string{"DP-1"}},
		},
		{
			name:    "empty dummy names use the defaults",
			primary: "eDP-1",
			ordered: []string{"eDP-1"},
			dummies: []string{"", ""},
			want:    DetectedMonitors{Primary: "eDP-1", Left: "dummy1", Right: "dummy2", All: []string{"eDP-1"}},
		},
		{
			name:    "default dummy names when none are configured",
			primary: "eDP-1",
			ordered: []string{"eDP-1"},
			dummies: nil,
			want:    DetectedMonitors{Primary: "eDP-1", Left: "dummy1", Right: "dummy2", All: []string{"eDP-1"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := assignRoles(tt.primary, tt.ordered, tt.dummies)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(*got, tt.want) {
				t.Errorf("got %+v, want %+v", *got, tt.want)
			}
		})
	}
}

func TestAssignRoles_NoOutputs(t *testing.T) {
	if _, err := assignRoles("", nil, nil); err == nil {
		t.Error("expected error when no outputs are connected")
	}
}

func TestDetectedMonitors_GetMonitorByRole(t *testing.T) {
	monitors := &DetectedMonitors{Primary: "eDP-1", Left: "HDMI-1", Right: "DP-1"}

	tests := []struct {
		role string
		want string
	}{
		{"primary_display", "eDP-1"},
		{"left_display", "HDMI-1"},
		{"right_display", "DP-1"},
		{"invalid_role", ""},
	}

	for _, tt := range tests {
		t.Run(tt.role, func(t *testing.T) {
			if got := monitors.GetMonitorByRole(tt.role); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}
