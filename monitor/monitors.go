package monitor

import (
	"errors"
	"fmt"
)

// DetectedMonitors holds the connected outputs and the role of each one.
type DetectedMonitors struct {
	Primary string
	Left    string
	Right   string
	// All holds the connected outputs, in left-to-right order. It does not include dummies.
	All []string
}

// assignRoles gives the primary role to primary, then gives the left and right roles
// to the other outputs in the order of ordered. A dummy name fills each empty role.
// If primary is not in ordered, the first output becomes the primary.
func assignRoles(primary string, ordered []string, dummies []string) (*DetectedMonitors, error) {
	if len(ordered) == 0 {
		return nil, errors.New("no connected outputs found")
	}

	if !contains(ordered, primary) {
		primary = ordered[0]
	}

	var others []string
	for _, name := range ordered {
		if name != primary {
			others = append(others, name)
		}
	}

	return &DetectedMonitors{
		Primary: primary,
		Left:    nameOrDummy(others, dummies, 0),
		Right:   nameOrDummy(others, dummies, 1),
		All:     append([]string(nil), ordered...),
	}, nil
}

// nameOrDummy returns others[i]. If it does not exist, it returns the dummy name for that position.
func nameOrDummy(others, dummies []string, i int) string {
	if i < len(others) {
		return others[i]
	}
	if i < len(dummies) && dummies[i] != "" {
		return dummies[i]
	}
	return fmt.Sprintf("dummy%d", i+1)
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// GetMonitorByRole returns the output name for a role (primary_display, left_display, right_display).
// It returns an empty string for an unknown role.
func (dm *DetectedMonitors) GetMonitorByRole(role string) string {
	switch role {
	case "primary_display":
		return dm.Primary
	case "left_display":
		return dm.Left
	case "right_display":
		return dm.Right
	default:
		return ""
	}
}

// String returns a string representation of the detected monitors.
func (dm *DetectedMonitors) String() string {
	return fmt.Sprintf("Primary: %s, Left: %s, Right: %s, All: %v",
		dm.Primary, dm.Left, dm.Right, dm.All)
}
