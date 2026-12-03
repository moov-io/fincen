// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package service

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

type openAPIExample struct {
	Summary string      `yaml:"summary"`
	Value   interface{} `yaml:"value"`
}

type openAPIMediaType struct {
	Examples map[string]openAPIExample `yaml:"examples"`
}

type openAPIOperation struct {
	RequestBody struct {
		Content map[string]openAPIMediaType `yaml:"content"`
	} `yaml:"requestBody"`
	Responses map[string]struct {
		Content map[string]openAPIMediaType `yaml:"content"`
	} `yaml:"responses"`
}

func readOpenAPIOperations(t *testing.T) map[string]openAPIOperation {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("..", "..", "openapi.yaml"))
	require.NoError(t, err)

	var doc struct {
		Paths map[string]struct {
			Post openAPIOperation `yaml:"post"`
		} `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	ops := make(map[string]openAPIOperation)
	for path, item := range doc.Paths {
		ops[path] = item.Post
	}
	return ops
}

// The request examples in openapi.yaml are the sample files, and the server accepts them.
func TestOpenAPIRequestExamples(t *testing.T) {
	ops := readOpenAPIOperations(t)
	samples := map[string]string{
		"batch":           "fbar_batch.xml",
		"acknowledgement": "8300_acknowledgement.xml",
	}

	for _, path := range []string{"/validator", "/reformat"} {
		examples := ops[path].RequestBody.Content["multipart/form-data"].Examples
		require.Len(t, examples, len(samples), path)

		for name, sample := range samples {
			t.Run(path+" "+name, func(t *testing.T) {
				example, ok := examples[name]
				require.True(t, ok)

				value, ok := example.Value.(map[string]interface{})
				require.True(t, ok)
				input, ok := value["input"].(string)
				require.True(t, ok)

				// Git can check out the sample files with CRLF line endings on Windows.
				want := strings.ReplaceAll(string(readSample(t, sample)), "\r\n", "\n")
				require.Equal(t, strings.TrimSpace(want), strings.TrimSpace(input))

				rec := postMultipart(t, path, nil, []byte(input))
				require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			})
		}
	}
}

// The /reformat response examples in openapi.yaml are the output of the server.
func TestOpenAPIReformatResponseExamples(t *testing.T) {
	ops := readOpenAPIOperations(t)
	examples := ops["/reformat"].Responses["200"].Content["application/xml"].Examples
	samples := map[string]string{
		"batch":           "fbar_batch.xml",
		"acknowledgement": "8300_acknowledgement.xml",
	}
	require.Len(t, examples, len(samples))

	for name, sample := range samples {
		t.Run(name, func(t *testing.T) {
			example, ok := examples[name]
			require.True(t, ok)
			want, ok := example.Value.(string)
			require.True(t, ok)

			rec := postMultipart(t, "/reformat", nil, readSample(t, sample))
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			require.Equal(t, want, rec.Body.String())
		})
	}
}
