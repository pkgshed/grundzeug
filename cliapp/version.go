package cliapp

import (
	"runtime/debug"
	"strings"
)

// Version returns the version of a build of a program. linked is the
// version that a release build sets through the linker, and wins when it
// is set. Otherwise the version is the one that "go install" records in
// the build information, without its "v", or "dev" for a build from a
// checkout.
func Version(linked string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return versionOf(linked, "")
	}

	return versionOf(linked, info.Main.Version)
}

// versionOf picks the version from what the linker set and what the build
// information records.
func versionOf(linked, recorded string) string {
	if linked != "" {
		return linked
	}

	if recorded == "" || recorded == "(devel)" {
		return "dev"
	}

	return strings.TrimPrefix(recorded, "v")
}
