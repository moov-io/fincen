// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package batch

import (
	"bytes"
	"encoding/xml"
	"os"
	"path"
	"sort"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/financial_accounts"
	"github.com/moov-io/fincen/pkg/schema"
	"github.com/stretchr/testify/require"
)

var batchSampleForms = map[string]string{
	"8300_batch.xml": fincen.Form8300,
	"doep_batch.xml": fincen.Report110,
	"sar_batch.xml":  fincen.Report111,
	"ctr_batch.xml":  fincen.Report112,
	"fbar_batch.xml": fincen.Report114,
}

// rootCountAttrs returns the names of the count attributes on the root element of buf.
func rootCountAttrs(t *testing.T, buf []byte) []string {
	t.Helper()

	dec := xml.NewDecoder(bytes.NewReader(buf))
	for {
		tok, err := dec.Token()
		require.NoError(t, err)

		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		var names []string
		for _, attr := range start.Attr {
			if isRootCountAttr(attr.Name.Local) {
				names = append(names, attr.Name.Local)
			}
		}
		sort.Strings(names)
		return names
	}
}

func sortedCopy(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

func TestMarshalWritesSchemaRootAttrs(t *testing.T) {
	for form, want := range rootAttrNames {
		t.Run(form, func(t *testing.T) {
			// All attributes are required, also when the value is 0.
			out, err := xml.Marshal(NewReport(form))
			require.NoError(t, err)
			require.Equal(t, sortedCopy(want), rootCountAttrs(t, out))
		})
	}
}

// Reformat (read, then write) of each sample must give a file that passes
// the official schema validation, with the root attributes of its schema.
func TestReformatSamplesPassOfficialSchema(t *testing.T) {
	for name, form := range batchSampleForms {
		t.Run(name, func(t *testing.T) {
			buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", name))
			require.NoError(t, err)

			r, err := CreateReportWithBuffer(buf)
			require.NoError(t, err)
			require.NoError(t, r.GenerateAttrs())
			require.NoError(t, r.Validate())

			out, err := xml.MarshalIndent(r, "", "  ")
			require.NoError(t, err)

			require.Equal(t, sortedCopy(rootAttrNames[form]), rootCountAttrs(t, out))
			require.NoError(t, schema.ValidateForm(form, out))
		})
	}
}

func TestMarshalAcknowledgementKeepsRootAttrs(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "ctr_acknowledgement.xml"))
	require.NoError(t, err)

	r, err := CreateReportWithBuffer(buf)
	require.NoError(t, err)

	out, err := xml.Marshal(r)
	require.NoError(t, err)
	require.Contains(t, string(out), `StatusCode="A"`)
	require.NotContains(t, string(out), "fc2:")
}

func fbarAccount(codes ...string) *financial_accounts.AccountType {
	account := &financial_accounts.AccountType{}
	for _, code := range codes {
		account.Party = append(account.Party, &financial_accounts.AccountPartyType{
			ActivityPartyTypeCode: financial_accounts.ValidateAccountPartyCodeType(code),
		})
	}
	return account
}

func TestGenerateAttrsCountsFBARAccountParties(t *testing.T) {
	buf, err := os.ReadFile(path.Join("..", "..", "data", "samples", "fbar_batch.xml"))
	require.NoError(t, err)

	r, err := CreateReportWithBuffer(buf)
	require.NoError(t, err)
	require.Len(t, r.Activity, 1)

	first, ok := r.Activity[0].(*financial_accounts.ActivityType)
	require.True(t, ok)
	first.Account = []*financial_accounts.AccountType{
		fbarAccount("41"),
		fbarAccount("41", "42", "42"),
	}

	second := *first
	second.Account = []*financial_accounts.AccountType{
		fbarAccount("41", "43"),
		fbarAccount("44"),
		fbarAccount("44"),
	}
	r.Activity = append(r.Activity, &second)

	require.NoError(t, r.GenerateAttrs())
	require.Equal(t, int64(2), r.ActivityCount)
	require.Equal(t, int64(5), r.AccountCount)
	require.Equal(t, int64(3), r.PartyCount)
	require.Equal(t, int64(2), r.JointlyOwnedOwnerCount)
	require.Equal(t, int64(1), r.NoFIOwnerCount)
	require.Equal(t, int64(2), r.ConsolidatedOwnerCount)
	require.NoError(t, r.validateAttrs())

	// A wrong count must fail.
	r.ConsolidatedOwnerCount = 0
	require.Error(t, r.validateAttrs())
	r.ConsolidatedOwnerCount = 2
	r.AccountCount = 2
	require.Error(t, r.validateAttrs())

	r.AccountCount = 5
	out, err := xml.Marshal(r)
	require.NoError(t, err)
	for _, attr := range []string{
		`ActivityCount="2"`, `PartyCount="3"`, `AccountCount="5"`,
		`JointlyOwnedOwnerCount="2"`, `NoFIOwnerCount="1"`, `ConsolidatedOwnerCount="2"`,
	} {
		require.Contains(t, string(out), attr)
	}
	require.NotContains(t, string(out), "TotalAmount=")
}
