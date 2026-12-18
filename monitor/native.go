package monitor

import (
	"fmt"
	"sort"

	"github.com/BurntSushi/xgb"
	"github.com/BurntSushi/xgb/randr"
	"github.com/BurntSushi/xgb/xproto"
)

// NativeDetector finds monitors with the X11 RandR extension.
type NativeDetector struct {
	display string
	dummies []string
}

// output is a connected RandR output. An output is active when it has a CRTC.
type output struct {
	name    string
	active  bool
	primary bool
	x, y    int16
}

// NewNativeDetector creates a NativeDetector. An empty display means ":0".
func NewNativeDetector(display string, dummies []string) *NativeDetector {
	if display == "" {
		display = ":0"
	}
	return &NativeDetector{display: display, dummies: dummies}
}

// DetectMonitors reads the connected outputs from the X server and assigns the roles.
func (nd *NativeDetector) DetectMonitors() (*DetectedMonitors, error) {
	conn, err := xgb.NewConnDisplay(nd.display)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to X display %s: %w", nd.display, err)
	}
	defer conn.Close()

	if err := randr.Init(conn); err != nil {
		return nil, fmt.Errorf("failed to initialize RandR extension: %w", err)
	}

	root := xproto.Setup(conn).DefaultScreen(conn).Root

	resources, err := randr.GetScreenResources(conn, root).Reply()
	if err != nil {
		return nil, fmt.Errorf("failed to get screen resources: %w", err)
	}

	primary, err := randr.GetOutputPrimary(conn, root).Reply()
	if err != nil {
		return nil, fmt.Errorf("failed to get primary output: %w", err)
	}

	var outputs []output

	for _, id := range resources.Outputs {
		info, err := randr.GetOutputInfo(conn, id, resources.ConfigTimestamp).Reply()
		if err != nil {
			return nil, fmt.Errorf("failed to get output info: %w", err)
		}
		if info.Connection != randr.ConnectionConnected {
			continue
		}

		out := output{name: string(info.Name)}
		if info.Crtc != 0 {
			crtc, err := randr.GetCrtcInfo(conn, info.Crtc, resources.ConfigTimestamp).Reply()
			if err != nil {
				return nil, fmt.Errorf("failed to get CRTC info for %s: %w", out.name, err)
			}
			out.active, out.x, out.y = true, crtc.X, crtc.Y
		}
		out.primary = id == primary.Output
		outputs = append(outputs, out)
	}

	return assignRoles(primaryName(outputs), orderOutputs(outputs), nd.dummies)
}

// primaryName returns the name of the RandR primary output. It returns an empty string
// if the primary output is not active, because X keeps the primary flag on a disabled output.
func primaryName(outputs []output) string {
	for _, o := range outputs {
		if o.primary && o.active {
			return o.name
		}
	}
	return ""
}

// orderOutputs returns the output names in left-to-right order. Active outputs come first,
// sorted by x, then y. Inactive outputs come last, sorted by name.
func orderOutputs(outputs []output) []string {
	sorted := append([]output(nil), outputs...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.active != b.active {
			return a.active
		}
		if a.active && a.x != b.x {
			return a.x < b.x
		}
		if a.active && a.y != b.y {
			return a.y < b.y
		}
		return a.name < b.name
	})

	names := make([]string, 0, len(sorted))
	for _, o := range sorted {
		names = append(names, o.name)
	}
	return names
}
