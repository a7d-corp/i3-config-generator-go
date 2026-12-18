package monitor

// MonitorDetector finds the connected monitors and assigns their roles.
type MonitorDetector interface {
	DetectMonitors() (*DetectedMonitors, error)
}

var (
	_ MonitorDetector = (*ShellDetector)(nil)
	_ MonitorDetector = (*NativeDetector)(nil)
)
