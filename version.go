// Copyright 2020 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.
// generated-from:d28955deead6c8cf59d021e62f34f86d56882e554bf479fa2f5adf65a4efce42 DO NOT REMOVE, DO UPDATE

package fincen

import "runtime/debug"

// Version is the version of fincen. Release builds set it from the git tag with
//
//	-ldflags "-X github.com/moov-io/fincen.Version=vX.Y.Z"
//
// The value is "dev" for builds that do not set it.
var Version = "dev"

// GetVersion returns the version of fincen. When Version is "dev" and the
// binary has module information, for example a binary from
// "go install github.com/moov-io/fincen/cmd/fincen@vX.Y.Z", GetVersion returns
// the module version of fincen. A build from a source checkout returns the
// version that the Go toolchain records for the checkout.
func GetVersion() string {
	if Version != "dev" {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return Version
	}
	return versionFromBuildInfo(Version, info)
}

const modulePath = "github.com/moov-io/fincen"

// versionFromBuildInfo returns the module version of fincen from the build
// information. When the main module is not fincen, it uses the version of
// fincen in the dependencies.
func versionFromBuildInfo(version string, info *debug.BuildInfo) string {
	if version != "dev" || info == nil {
		return version
	}

	moduleVersion := ""
	if info.Main.Path == modulePath {
		moduleVersion = info.Main.Version
	} else {
		for _, dep := range info.Deps {
			if dep == nil {
				continue
			}
			if dep.Path == modulePath || (dep.Replace != nil && dep.Replace.Path == modulePath) {
				moduleVersion = dep.Version
				if dep.Replace != nil {
					// A replacement with a local directory has no version.
					moduleVersion = dep.Replace.Version
				}
				break
			}
		}
	}
	if moduleVersion == "" || moduleVersion == "(devel)" {
		return version
	}
	return moduleVersion
}
