// Package buildinfo reports the version of the running floatilla-core binary.
package buildinfo

import "runtime/debug"

// version is set at link time with
// -ldflags "-X github.com/squash-box/floatilla-core/internal/buildinfo.version=<v>".
var version string

// Version returns the linker-set version, else the module version recorded
// by the Go toolchain, else "devel".
func Version() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "devel"
}
