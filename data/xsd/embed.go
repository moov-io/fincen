// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

// Package xsd holds the official FinCEN BSA XML 2.0 schema files.
// See README.md in this directory for the source and the version of each file.
// Package github.com/moov-io/fincen/pkg/schema uses these files to validate batch files.
package xsd

import "embed"

// FS holds the schema files (*.xsd and Schema/) with the same layout as this directory.
//
//go:embed *.xsd Schema
var FS embed.FS
