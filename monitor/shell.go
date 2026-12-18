package monitor

import (
	"fmt"
	"os/exec"
	"strings"
)

// ShellDetector finds monitors with a shell command. The command prints one output name
// on each line. The first line is the primary output. The other lines are in left-to-right order.
type ShellDetector struct {
	command string
	dummies []string
}

// NewShellDetector creates a ShellDetector.
func NewShellDetector(command string, dummies []string) *ShellDetector {
	return &ShellDetector{command: command, dummies: dummies}
}

// DetectMonitors runs the command and assigns the roles.
func (d *ShellDetector) DetectMonitors() (*DetectedMonitors, error) {
	out, err := exec.Command("sh", "-c", d.command).Output()
	if err != nil {
		return nil, fmt.Errorf("detection command failed: %w", err)
	}

	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}

	if len(names) == 0 {
		return nil, fmt.Errorf("detection command printed no output names")
	}

	return assignRoles(names[0], names, d.dummies)
}
