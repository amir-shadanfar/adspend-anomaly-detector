// Package buildinfo exposes metadata embedded in the binary at build time.
package buildinfo

import "runtime/debug"

const unknownVersion = "unknown"

// Version returns the main module version recorded by the Go toolchain,
// or "unknown" if the binary carries no build information.
func Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return unknownVersion
	}
	return info.Main.Version
}
