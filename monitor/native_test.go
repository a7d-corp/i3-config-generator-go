package monitor

import (
	"reflect"
	"testing"
)

// DetectMonitors needs a running X server, so the tests cover the ordering logic only.

func TestOrderOutputs(t *testing.T) {
	tests := []struct {
		name    string
		outputs []output
		want    []string
	}{
		{
			name: "active outputs sort by position, not by name",
			outputs: []output{
				{name: "eDP-1", active: true, x: 3840},
				{name: "DP-2", active: true, x: 0},
				{name: "DP-1", active: true, x: 1920},
			},
			want: []string{"DP-2", "DP-1", "eDP-1"},
		},
		{
			name: "same x sorts by y",
			outputs: []output{
				{name: "A", active: true, x: 0, y: 1080},
				{name: "B", active: true, x: 0, y: 0},
			},
			want: []string{"B", "A"},
		},
		{
			name: "inactive outputs go last, sorted by name",
			outputs: []output{
				{name: "HDMI-2"},
				{name: "HDMI-1"},
				{name: "eDP-1", active: true, x: 0},
			},
			want: []string{"eDP-1", "HDMI-1", "HDMI-2"},
		},
		{
			name:    "no outputs",
			outputs: nil,
			want:    []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := orderOutputs(tt.outputs); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewNativeDetector_DefaultDisplay(t *testing.T) {
	if nd := NewNativeDetector("", nil); nd.display != ":0" {
		t.Errorf("got display %q, want \":0\"", nd.display)
	}
	if nd := NewNativeDetector(":1", nil); nd.display != ":1" {
		t.Errorf("got display %q, want \":1\"", nd.display)
	}
}

func TestPrimaryName(t *testing.T) {
	tests := []struct {
		name    string
		outputs []output
		want    string
	}{
		{
			name:    "active primary",
			outputs: []output{{name: "DP-1", active: true}, {name: "eDP-1", active: true, primary: true}},
			want:    "eDP-1",
		},
		{
			name:    "disabled primary (closed lid) is ignored",
			outputs: []output{{name: "DP-1", active: true}, {name: "eDP-1", primary: true}},
			want:    "",
		},
		{
			name:    "no primary",
			outputs: []output{{name: "DP-1", active: true}},
			want:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := primaryName(tt.outputs); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
