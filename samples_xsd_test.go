// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package fincen_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/batch"
	"github.com/stretchr/testify/require"
)

const fincenBaseNamespace = "www.fincen.gov/base"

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

// requiredRootAttributes returns the EFilingBatchXML attributes that the batch schema declares.
func requiredRootAttributes(t *testing.T, schema string) []string {
	t.Helper()

	bs, err := os.ReadFile(filepath.Join("data", "xsd", schema))
	require.NoError(t, err)

	var out []string
	var depth, rootDepth int
	dec := xml.NewDecoder(bytes.NewReader(bs))
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		require.NoError(t, err)

		switch el := tok.(type) {
		case xml.StartElement:
			depth++
			if el.Name.Local == "element" && attrValue(el, "name") == "EFilingBatchXML" {
				rootDepth = depth
			}
			if rootDepth > 0 && el.Name.Local == "attribute" {
				out = append(out, attrValue(el, "name"))
			}
		case xml.EndElement:
			if depth == rootDepth {
				rootDepth = 0
			}
			depth--
		}
	}
	sort.Strings(out)
	return out
}

func attrValue(el xml.StartElement, name string) string {
	for _, a := range el.Attr {
		if a.Name.Space == "" && a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

// The samples must have the official shape: the fc2 prefix on each element, FormTypeCode as
// the first child, the root attributes that the batch schema declares, and the official
// xsi:schemaLocation. This test does not need external tools.
func TestSamples_OfficialShape(t *testing.T) {
	for _, s := range batchSamples {
		t.Run(s.file, func(t *testing.T) {
			bs, err := os.ReadFile(filepath.Join("data", "samples", s.file))
			require.NoError(t, err)

			// Each element tag must use the fc2 prefix.
			tags := regexp.MustCompile(`</?([A-Za-z][\w.-]*(:[\w.-]+)?)`).FindAllSubmatch(bs, -1)
			require.NotEmpty(t, tags)
			for _, m := range tags {
				require.True(t, strings.HasPrefix(string(m[1]), "fc2:"), "element <%s> must use the fc2 prefix", m[1])
			}

			dec := xml.NewDecoder(bytes.NewReader(bs))
			var root *xml.StartElement
			var firstChild *xml.StartElement
			for {
				tok, err := dec.Token()
				if errors.Is(err, io.EOF) {
					break
				}
				require.NoError(t, err)

				el, ok := tok.(xml.StartElement)
				if !ok {
					continue
				}
				require.Equal(t, fincenBaseNamespace, el.Name.Space, el.Name.Local)
				if root == nil {
					root = &el
				} else if firstChild == nil {
					firstChild = &el
					var code string
					require.NoError(t, dec.DecodeElement(&code, &el))
					require.Equal(t, "FormTypeCode", el.Name.Local)
					require.Equal(t, s.form, code)
				}
			}
			require.NotNil(t, root)
			require.Equal(t, "EFilingBatchXML", root.Name.Local)

			var attrs []string
			var schemaLocation string
			for _, a := range root.Attr {
				switch {
				case a.Name.Space == "":
					attrs = append(attrs, a.Name.Local)
				case a.Name.Local == "schemaLocation":
					schemaLocation = a.Value
				}
			}
			sort.Strings(attrs)
			require.Equal(t, requiredRootAttributes(t, s.schema), attrs)
			require.Equal(t, batch.SchemaLocation(s.form), schemaLocation)

			// The library must read and validate the sample.
			r, err := batch.CreateReportWithBuffer(bs)
			require.NoError(t, err)
			require.Equal(t, s.form, r.FormTypeCode)
			require.NoError(t, r.Validate())
		})
	}
}

func xmllint(t *testing.T) string {
	t.Helper()

	bin, err := exec.LookPath("xmllint")
	if err != nil {
		t.Skip("xmllint is not installed")
	}
	return bin
}

func runXmllint(t *testing.T, bin, schema, file string) (string, error) {
	t.Helper()

	catalog, err := filepath.Abs(filepath.Join("data", "xsd", "catalog.xml"))
	require.NoError(t, err)

	cmd := exec.Command(bin, "--nonet", "--noout", "--schema", filepath.Join("data", "xsd", schema), file)
	cmd.Env = append(os.Environ(), "XML_CATALOG_FILES="+catalog)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Each sample must validate against the official batch schema for its form.
// The test uses xmllint (libxml2) and the catalog in data/xsd, so it runs offline.
// The test is skipped when xmllint is not installed.
func TestSamples_ValidateAgainstOfficialXSD(t *testing.T) {
	bin := xmllint(t)

	for _, s := range batchSamples {
		t.Run(s.file, func(t *testing.T) {
			out, err := runXmllint(t, bin, s.schema, filepath.Join("data", "samples", s.file))
			require.NoError(t, err, out)
			require.Contains(t, out, "validates")
		})
	}
}

// A file without the fc2 namespace must fail, so the test above can find errors.
func TestSamples_ValidateAgainstOfficialXSD_Rejects(t *testing.T) {
	bin := xmllint(t)

	bs, err := os.ReadFile(filepath.Join("data", "samples", "ctr_batch.xml"))
	require.NoError(t, err)

	bad := strings.ReplaceAll(string(bs), "fc2:", "")

	path := filepath.Join(t.TempDir(), "ctr_batch.xml")
	require.NoError(t, os.WriteFile(path, []byte(bad), 0600))

	out, err := runXmllint(t, bin, "EFL_CTRXBatchSchema.xsd", path)
	require.Error(t, err, out)
	require.Contains(t, out, "fails to validate")
}
