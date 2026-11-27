// Package compat records which versions of the Cosmos stack the framework
// is built and tested against, and lets modules and chains check themselves
// against that matrix.
package compat

import (
	"fmt"
	"strings"

	"golang.org/x/mod/semver"
)

// Names of the components in the matrix.
const (
	CosmosSDK = "cosmos-sdk"
	CometBFT  = "cometbft"
	IBCGo     = "ibc-go"
	Ignite    = "ignite"
	Go        = "go"
)

// Entry describes one component of the supported stack.
type Entry struct {
	// Name is the component name, one of the constants above.
	Name string
	// Tested is the exact version the framework's tests run against.
	Tested string
	// Line is the major.minor line that is supported, for example "v0.53".
	// Any patch release on this line is accepted.
	Line string
}

// Matrix is the list of supported components. Every module and chain of the
// framework is built against exactly this stack.
var Matrix = []Entry{
	{Name: CosmosSDK, Tested: "v0.53.6", Line: "v0.53"},
	{Name: CometBFT, Tested: "v0.38.21", Line: "v0.38"},
	{Name: IBCGo, Tested: "v10.4.0", Line: "v10.4"},
	{Name: Ignite, Tested: "v30.0.0-rc.2", Line: "v30.0"},
	{Name: Go, Tested: "v1.26.7", Line: "v1.26"},
}

// Lookup returns the matrix entry for a component.
func Lookup(name string) (Entry, bool) {
	for _, e := range Matrix {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

// Check reports whether a version of a component is supported. The version
// may be written with or without the leading "v", and a Go toolchain version
// such as "go1.26.7" is accepted for the Go component.
func Check(name, version string) error {
	e, ok := Lookup(name)
	if !ok {
		return fmt.Errorf("compat: unknown component %q", name)
	}
	v := normalize(name, version)
	if !semver.IsValid(v) {
		return fmt.Errorf("compat: %s version %q is not a valid version", name, version)
	}
	if got := semver.MajorMinor(v); got != e.Line {
		return fmt.Errorf("compat: %s %s is not supported, use the %s line (tested with %s)",
			name, version, e.Line, e.Tested)
	}
	return nil
}

// IsSupported is Check as a boolean.
func IsSupported(name, version string) bool {
	return Check(name, version) == nil
}

func normalize(name, version string) string {
	v := strings.TrimSpace(version)
	if name == Go {
		v = strings.TrimPrefix(v, "go")
	}
	if v != "" && !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	// "go1.26" style versions have no patch part; semver needs one.
	if name == Go && strings.Count(v, ".") == 1 {
		v += ".0"
	}
	return v
}
