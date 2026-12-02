// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"encoding/xml"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/schema"
	"github.com/stretchr/testify/require"
)

// The example output must pass the field validation and the official
// FinCEN batch schema validation.
func TestExampleOutputPassesOfficialSchema(t *testing.T) {
	r := newReport()
	require.NoError(t, r.Validate())

	buf, err := xml.MarshalIndent(r, "", "  ")
	require.NoError(t, err)
	require.NoError(t, schema.ValidateForm(fincen.Report114, buf))
}
