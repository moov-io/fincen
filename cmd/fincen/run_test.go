// Copyright 2022 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/moov-io/fincen"
	"github.com/stretchr/testify/require"
)

func samplePath(name string) string {
	return filepath.Join("..", "..", "data", "samples", name)
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func writeTemp(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(body), 0600))
	return path
}

func TestRun_Main(t *testing.T) {
	t.Run("no arguments", func(t *testing.T) {
		code, stdout, _ := runCLI(t)
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Available commands:")
	})

	t.Run("version", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "-version")
		require.Equal(t, 0, code)
		require.Contains(t, stdout, "Version: "+fincen.Version)
	})

	t.Run("help", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "-h")
		require.Equal(t, 0, code)
		require.Contains(t, stdout, "Available commands:")
		require.Contains(t, stdout, "-version")
		require.Contains(t, stdout, "Exit codes:")
		require.Contains(t, stdout, "2: incorrect flag")
	})

	t.Run("unknown flag", func(t *testing.T) {
		code, _, stderr := runCLI(t, "-bogus")
		require.Equal(t, 2, code)
		require.Contains(t, stderr, "flag provided but not defined: -bogus")
	})

	t.Run("unknown command", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "bogus")
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "Unknown command: bogus")
		require.Contains(t, stdout, "Available commands:")
	})
}

func TestRun_Summary(t *testing.T) {
	t.Run("no files", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "summary")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Display financial report form summary.")
	})

	t.Run("help", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "summary", "-h")
		require.Equal(t, 0, code)
		require.Contains(t, stdout, "Display financial report form summary.")
	})

	t.Run("only flags", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "summary", "--")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Display financial report form summary.")
	})

	batches := map[string][]string{
		"8300_batch.xml": {"Report of Cash Payments Over $10,000 Received", "ActivityCount\t: 1", "PartyCount\t: "},
		"ctr_batch.xml":  {"FinCEN Currency Transaction Report", "ActivityCount\t: 1", "TotalAmount\t: "},
		"doep_batch.xml": {"FinCEN Designation of Exempt Person", "ActivityCount\t: 1", "PartyCount\t: "},
		"fbar_batch.xml": {"FinCEN Report of Foreign Bank and Financial Accounts", "ActivityCount\t: 1", "AccountCount\t: "},
		"sar_batch.xml":  {"FinCEN Suspicious Activity Report", "ActivityCount\t: 1", "AttachmentCount\t: 0"},
	}
	for name, want := range batches {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "summary", samplePath(name))
			require.Equal(t, 0, code, stderr)
			require.Contains(t, stdout, samplePath(name))
			for _, w := range want {
				require.Contains(t, stdout, w)
			}
		})
	}

	t.Run("SAR attachment counts", func(t *testing.T) {
		raw, err := os.ReadFile(samplePath("sar_batch.xml"))
		require.NoError(t, err)
		withAttachment := strings.NewReplacer(
			`ActivityAttachmentCount="0" AttachmentCount="0"`,
			`ActivityAttachmentCount="1" AttachmentCount="1"`,
			"</fc2:ActivityAssociation>",
			`</fc2:ActivityAssociation><fc2:ActivitySupportDocument SeqNum="3"><fc2:OriginalAttachmentFileName>FinCEN SAR_Attachment.csv</fc2:OriginalAttachmentFileName></fc2:ActivitySupportDocument>`,
		).Replace(string(raw))
		path := writeTemp(t, "sar_batch.xml", withAttachment)

		code, stdout, stderr := runCLI(t, "summary", path)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "\nActivityAttachmentCount\t: 1\n")
		require.Contains(t, stdout, "\nAttachmentCount\t: 1\n")
	})

	t.Run("acknowledgement", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "summary", samplePath("ctr_acknowledgement.xml"), samplePath("sar_acknowledgement.xml"))
		require.Equal(t, 0, code, stderr)
		require.Equal(t, 2, strings.Count(stdout, "Acknowledgement\n"))
		require.Contains(t, stdout, "BSAID\t: ")
	})

	t.Run("file is not a report", func(t *testing.T) {
		bad := writeTemp(t, "bad.xml", "not xml")
		code, _, stderr := runCLI(t, "summary", bad)
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "Failed to create report from file")
		require.NotContains(t, stderr, "Trying to summary")
	})

	t.Run("parsed file without a form type", func(t *testing.T) {
		empty := writeTemp(t, "empty.json", "{}")
		code, stdout, _ := runCLI(t, "summary", empty, samplePath("ctr_batch.xml"))
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Invalid form type code")
		// The other files are still summarized.
		require.Contains(t, stdout, "FinCEN Currency Transaction Report")
	})

	t.Run("missing file", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.xml")
		code, _, stderr := runCLI(t, "summary", missing)
		require.Equal(t, 1, code)
		require.Contains(t, stderr, "opening file")
	})

	t.Run("parse error names the file", func(t *testing.T) {
		// "input" is also a word in the parse error text.
		bad := writeTemp(t, "input", "not xml")
		code, _, stderr := runCLI(t, "summary", bad)
		require.Equal(t, 1, code)
		require.Contains(t, stderr, bad+": unable to parse file")
	})

	t.Run("missing file among valid files", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.xml")
		code, stdout, _ := runCLI(t, "summary", missing, samplePath("ctr_batch.xml"))
		require.Equal(t, 1, code)
		// The other files are still summarized.
		require.Contains(t, stdout, "FinCEN Currency Transaction Report")
	})
}

func TestRun_Validate(t *testing.T) {
	t.Run("no files", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "validate")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Validate financial report form.")
	})

	t.Run("flag but no file", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "validate", "-xsd")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Validate financial report form.")
	})

	t.Run("help", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "validate", "-h")
		require.Equal(t, 0, code)
		require.Contains(t, stdout, "Validate financial report form.")
		require.Contains(t, stdout, "-xsd")
		require.Contains(t, stdout, "Exit codes:")
		require.Empty(t, stderr)
	})

	t.Run("unknown flag", func(t *testing.T) {
		code, _, stderr := runCLI(t, "validate", "-bogus", samplePath("ctr_batch.xml"))
		require.Equal(t, 2, code)
		require.Contains(t, stderr, "flag provided but not defined: -bogus")
	})

	for _, name := range []string{"8300_batch.xml", "ctr_batch.xml", "doep_batch.xml", "fbar_batch.xml", "sar_batch.xml"} {
		t.Run(name, func(t *testing.T) {
			code, stdout, stderr := runCLI(t, "validate", samplePath(name))
			require.Equal(t, 0, code, stderr)
			require.Contains(t, stdout, "Valid report file: "+samplePath(name))
			require.NotContains(t, stdout, "Validating report file")
			require.Contains(t, stderr, "Validating report file")

			code, stdout, stderr = runCLI(t, "validate", "-xsd", samplePath(name))
			require.Equal(t, 0, code, stderr)
			require.Contains(t, stdout, "Valid report file: "+samplePath(name))
			require.Contains(t, stderr, "official FinCEN batch schema")
		})
	}

	t.Run("missing file", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.xml")
		code, stdout, stderr := runCLI(t, "validate", missing)
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "Error validating file: opening file")
	})

	t.Run("file is not a report", func(t *testing.T) {
		bad := writeTemp(t, "bad.xml", "not xml")
		code, stdout, stderr := runCLI(t, "validate", bad)
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "unable to parse file")
	})

	t.Run("schema failure", func(t *testing.T) {
		raw, err := os.ReadFile(samplePath("sar_batch.xml"))
		require.NoError(t, err)
		bad := writeTemp(t, "sar_batch.xml", strings.Replace(string(raw), ` ActivityAttachmentCount="0"`, "", 1))

		code, _, stderr := runCLI(t, "validate", bad)
		require.Equal(t, 0, code, stderr)

		code, stdout, stderr := runCLI(t, "validate", "-xsd", bad)
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "official schema validation failed")
	})
}

func TestRun_Reformat(t *testing.T) {
	t.Run("no files", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "reformat")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Reformat financial report form.")
	})

	t.Run("flag but no file", func(t *testing.T) {
		code, stdout, _ := runCLI(t, "reformat", "-format", "json")
		require.Equal(t, 1, code)
		require.Contains(t, stdout, "Reformat financial report form.")
	})

	t.Run("help", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "reformat", "-h")
		require.Equal(t, 0, code)
		require.Contains(t, stdout, "Reformat financial report form.")
		require.Contains(t, stdout, "-generate-attrs")
		require.Contains(t, stdout, "-format")
		require.Contains(t, stdout, "does not have the root SeqNum attribute")
		require.Contains(t, stdout, "Exit codes:")
		require.Empty(t, stderr)
	})

	t.Run("unknown flag", func(t *testing.T) {
		code, _, stderr := runCLI(t, "reformat", "-bogus", samplePath("ctr_batch.xml"))
		require.Equal(t, 2, code)
		require.Contains(t, stderr, "flag provided but not defined: -bogus")
	})

	t.Run("xml", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "reformat", samplePath("ctr_batch.xml"))
		require.Equal(t, 0, code, stderr)
		require.True(t, strings.HasPrefix(stdout, "<fc2:EFilingBatchXML"), stdout)
		require.Contains(t, stderr, "Formatting report file")
	})

	t.Run("json with generated attributes", func(t *testing.T) {
		code, stdout, stderr := runCLI(t, "reformat", "-generate-attrs", "-format", "json", samplePath("fbar_batch.xml"))
		require.Equal(t, 0, code, stderr)

		var got map[string]any
		require.NoError(t, json.Unmarshal([]byte(stdout), &got))
		require.Equal(t, "FBARX", got["FormTypeCode"])
		require.EqualValues(t, 1, got["ActivityCount"])
	})

	t.Run("missing file", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.xml")
		code, stdout, stderr := runCLI(t, "reformat", missing)
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "Failed formatting file")
	})
}

func TestRun_VersionUsesBuildInfo(t *testing.T) {
	code, stdout, _ := runCLI(t, "-version")
	require.Equal(t, 0, code)
	require.Equal(t, "Version: "+fincen.GetVersion()+"\n\n", stdout)
}
