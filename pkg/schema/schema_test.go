// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package schema_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/batch"
	"github.com/moov-io/fincen/pkg/schema"
	"github.com/stretchr/testify/require"
)

func readBatchSample(t *testing.T, name string) []byte {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("..", "..", "data", "samples", name))
	require.NoError(t, err)
	return bs
}

type batchSample struct {
	file   string
	form   string
	schema string
}

// batchSamples are the batch files in data/samples and the official schema for each file.
var batchSamples = []batchSample{
	{file: "8300_batch.xml", form: fincen.Form8300, schema: "EFL_8300XBatchSchema.xsd"},
	{file: "ctr_batch.xml", form: fincen.Report112, schema: "EFL_CTRXBatchSchema.xsd"},
	{file: "doep_batch.xml", form: fincen.Report110, schema: "EFL_DOEPXBatchSchema.xsd"},
	{file: "fbar_batch.xml", form: fincen.Report114, schema: "EFL_FBARXBatchSchema.xsd"},
	{file: "sar_batch.xml", form: fincen.Report111, schema: "EFL_SARXBatchSchema.xsd"},
}

// Each official-shaped sample must pass validation against its bundled batch schema.
func TestValidateForm_Samples(t *testing.T) {
	for _, s := range batchSamples {
		t.Run(s.file, func(t *testing.T) {
			require.NoError(t, schema.ValidateForm(s.form, readBatchSample(t, s.file)))
		})
	}
}

// Known schema failures must return schema.Errors with a useful message.
func TestValidateForm_Rejects(t *testing.T) {
	sar := string(readBatchSample(t, "sar_batch.xml"))
	ctr := string(readBatchSample(t, "ctr_batch.xml"))

	cases := []struct {
		name    string
		form    string
		doc     string
		message string
	}{
		{
			name:    "missing fc2 prefix",
			form:    fincen.Report112,
			doc:     strings.ReplaceAll(ctr, "fc2:", ""),
			message: "not a global element",
		},
		{
			name:    "missing SAR ActivityAttachmentCount",
			form:    fincen.Report111,
			doc:     strings.Replace(sar, ` ActivityAttachmentCount="0"`, "", 1),
			message: "ActivityAttachmentCount",
		},
		{
			name:    "unknown element",
			form:    fincen.Report112,
			doc:     strings.Replace(ctr, "<fc2:Party ", "<fc2:Unknown>1</fc2:Unknown><fc2:Party ", 1),
			message: "Unknown",
		},
		{
			name:    "bad date",
			form:    fincen.Report111,
			doc:     regexp.MustCompile(`<fc2:FilingDateText>\d+`).ReplaceAllString(sar, "<fc2:FilingDateText>2020-13-45"),
			message: "FilingDateText",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := schema.ValidateForm(tc.form, []byte(tc.doc))
			require.Error(t, err)

			var xsdErrs schema.Errors
			require.ErrorAs(t, err, &xsdErrs)
			require.NotEmpty(t, xsdErrs)
			require.Contains(t, err.Error(), tc.message)
			require.Contains(t, err.Error(), "official schema validation failed")
		})
	}
}

// A CTR file must not pass the SAR schema.
func TestValidateForm_WrongForm(t *testing.T) {
	err := schema.ValidateForm(fincen.Report111, readBatchSample(t, "ctr_batch.xml"))
	var xsdErrs schema.Errors
	require.ErrorAs(t, err, &xsdErrs)
}

func TestValidateForm_InvalidInput(t *testing.T) {
	err := schema.ValidateForm(fincen.Report112, []byte(`{"FormTypeCode":"CTRX"}`))
	require.ErrorIs(t, err, schema.ErrNotXML)

	err = schema.ValidateForm("UNKNOWN", readBatchSample(t, "ctr_batch.xml"))
	require.ErrorIs(t, err, schema.ErrUnknownForm)

	err = schema.ValidateForm(fincen.Report112, []byte("<fc2:EFilingBatchXML"))
	require.Error(t, err)
}

// The Go validator must agree with xmllint (libxml2) on the samples and on
// changed copies of them. The test is skipped when xmllint is not installed.
func TestValidateForm_MatchesXmllint(t *testing.T) {
	bin := xmllint(t)

	changes := map[string]func(string) string{
		"original":      func(s string) string { return s },
		"no prefix":     func(s string) string { return strings.ReplaceAll(s, "fc2:", "") },
		"no PartyCount": func(s string) string { return regexp.MustCompile(` PartyCount="\d+"`).ReplaceAllString(s, "") },
		"long city": func(s string) string {
			return regexp.MustCompile(`<fc2:RawCityText>[^<]*`).ReplaceAllString(s, "<fc2:RawCityText>"+strings.Repeat("A", 80))
		},
		"bad party type": func(s string) string {
			return regexp.MustCompile(`<fc2:ActivityPartyTypeCode>\d+`).ReplaceAllString(s, "<fc2:ActivityPartyTypeCode>999")
		},
		"bad SeqNum": func(s string) string { return strings.Replace(s, `<fc2:Party SeqNum="`, `<fc2:Party SeqNum="x`, 1) },
	}

	for _, s := range batchSamples {
		orig := string(readBatchSample(t, s.file))
		for name, change := range changes {
			doc := change(orig)
			if name != "original" && doc == orig {
				continue
			}
			t.Run(s.file+"/"+name, func(t *testing.T) {
				path := filepath.Join(t.TempDir(), s.file)
				require.NoError(t, os.WriteFile(path, []byte(doc), 0600))

				out, lintErr := runXmllint(t, bin, s.schema, path)
				goErr := schema.ValidateForm(s.form, []byte(doc))
				require.Equal(t, lintErr == nil, goErr == nil, "xmllint: %s\nGo: %v", out, goErr)
			})
		}
	}
}

func TestValidate(t *testing.T) {
	for _, s := range batchSamples {
		t.Run(s.file, func(t *testing.T) {
			raw := readBatchSample(t, s.file)
			require.NoError(t, schema.Validate(raw))

			// The default Validate() method does not check the schema, so it
			// accepts a file without the fc2 prefix. schema.Validate rejects it.
			bad := []byte(strings.ReplaceAll(string(raw), "fc2:", ""))
			r, err := batch.CreateReportWithBuffer(bad)
			require.NoError(t, err)
			require.NoError(t, r.Validate())

			var xsdErrs schema.Errors
			require.ErrorAs(t, schema.Validate(bad), &xsdErrs)
		})
	}
}

func TestValidate_NotBatch(t *testing.T) {
	require.ErrorIs(t, schema.Validate(readBatchSample(t, "ctr_acknowledgement.xml")), schema.ErrAcknowledgement)
	require.ErrorIs(t, schema.Validate([]byte(`{"FormTypeCode":"CTRX"}`)), schema.ErrNotXML)

	err := schema.Validate([]byte(`<fc2:EFilingBatchXML xmlns:fc2="www.fincen.gov/base"><fc2:FormTypeCode>ZZZ</fc2:FormTypeCode></fc2:EFilingBatchXML>`))
	require.ErrorIs(t, err, schema.ErrUnknownForm)
}

func xmllint(t *testing.T) string {
	t.Helper()

	bin, err := exec.LookPath("xmllint")
	if err != nil {
		t.Skip("xmllint is not installed")
	}
	return bin
}

func runXmllint(t *testing.T, bin, schemaFile, file string) (string, error) {
	t.Helper()

	dir, err := filepath.Abs(filepath.Join("..", "..", "data", "xsd"))
	require.NoError(t, err)

	cmd := exec.Command(bin, "--nonet", "--noout", "--schema", filepath.Join(dir, schemaFile), file)
	cmd.Env = append(os.Environ(), "XML_CATALOG_FILES="+filepath.Join(dir, "catalog.xml"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}
