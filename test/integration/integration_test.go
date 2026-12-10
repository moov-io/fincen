// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

//go:build integration

// Package integration tests a running fincen server, for example the
// docker compose stack that `make test-integration` starts.
//
// Run the tests with:
//
//	go test -tags integration ./test/integration/
//
// FINCEN_URL sets the address of the public server (default http://localhost:8206).
// FINCEN_ADMIN_URL sets the address of the admin server (default http://localhost:8207).
package integration

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var client = &http.Client{Timeout: 30 * time.Second}

func baseURL(env, def string) string {
	if v := strings.TrimSuffix(os.Getenv(env), "/"); v != "" {
		return v
	}
	return def
}

func publicURL() string { return baseURL("FINCEN_URL", "http://localhost:8206") }
func adminURL() string  { return baseURL("FINCEN_ADMIN_URL", "http://localhost:8207") }

// TestMain waits for the public and admin servers to answer before the tests start.
func TestMain(m *testing.M) {
	deadline := time.Now().Add(60 * time.Second)
	for _, url := range []string{publicURL() + "/ping", adminURL() + "/live"} {
		for !ready(url) {
			if time.Now().After(deadline) {
				fmt.Fprintf(os.Stderr, "fincen server did not answer %s in 60s\n", url)
				os.Exit(1)
			}
			time.Sleep(time.Second)
		}
	}
	os.Exit(m.Run())
}

func ready(url string) bool {
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// samples returns the names of the files in data/samples that match the pattern.
func samples(t *testing.T, pattern string) []string {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "data", "samples", pattern))
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	names := make([]string, 0, len(paths))
	for _, p := range paths {
		names = append(names, filepath.Base(p))
	}
	return names
}

func requireValid(t *testing.T, body []byte) {
	t.Helper()
	var got map[string]string
	require.NoError(t, json.Unmarshal(body, &got), "body: %s", short(body))
	require.Equal(t, "valid file", got["status"])
}

func sample(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "data", "samples", name))
	require.NoError(t, err)
	return raw
}

// post sends the input as a multipart form, the same as `curl -F "input=@file"`.
func post(t *testing.T, path, filename string, input []byte, fields map[string]string) (*http.Response, []byte) {
	t.Helper()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("input", filename)
	require.NoError(t, err)
	_, err = fw.Write(input)
	require.NoError(t, err)
	for k, v := range fields {
		require.NoError(t, mw.WriteField(k, v))
	}
	require.NoError(t, mw.Close())

	req, err := http.NewRequest(http.MethodPost, publicURL()+path, &body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	out, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, out
}

// short limits the response body in failure messages, so that a failed test
// does not print a full report.
func short(body []byte) string {
	const limit = 300
	if len(body) > limit {
		return string(body[:limit]) + "..."
	}
	return string(body)
}

func requireStatus(t *testing.T, resp *http.Response, body []byte, want int) {
	t.Helper()
	require.Equal(t, want, resp.StatusCode, "body: %s", short(body))
}

func TestPing(t *testing.T) {
	resp, err := client.Get(publicURL() + "/ping")
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "PONG", string(body))
}

func TestAdminLive(t *testing.T) {
	resp, err := client.Get(adminURL() + "/live")
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestValidatorSamples(t *testing.T) {
	for _, name := range samples(t, "*.xml") {
		t.Run(name, func(t *testing.T) {
			resp, body := post(t, "/validator", name, sample(t, name), nil)
			requireStatus(t, resp, body, http.StatusOK)
			requireValid(t, body)
		})
	}
}

func TestValidatorXSD(t *testing.T) {
	for _, name := range samples(t, "*_batch.xml") {
		t.Run(name, func(t *testing.T) {
			resp, body := post(t, "/validator", name, sample(t, name), map[string]string{"xsd": "true"})
			requireStatus(t, resp, body, http.StatusOK)
			requireValid(t, body)
		})
	}

	t.Run("schema failure", func(t *testing.T) {
		// The official batch schemas do not allow SeqNum on the root element.
		input := bytes.Replace(sample(t, "ctr_batch.xml"), []byte("<fc2:EFilingBatchXML "), []byte(`<fc2:EFilingBatchXML SeqNum="1" `), 1)
		resp, body := post(t, "/validator", "ctr_batch.xml", input, map[string]string{"xsd": "true"})
		requireStatus(t, resp, body, http.StatusUnprocessableEntity)

		var got struct {
			Error     string            `json:"error"`
			XSDErrors []json.RawMessage `json:"xsd_errors"`
		}
		require.NoError(t, json.Unmarshal(body, &got))
		require.NotEmpty(t, got.Error)
		require.NotEmpty(t, got.XSDErrors)
	})

	t.Run("acknowledgement", func(t *testing.T) {
		resp, body := post(t, "/validator", "ctr_acknowledgement.xml", sample(t, "ctr_acknowledgement.xml"), map[string]string{"xsd": "true"})
		requireStatus(t, resp, body, http.StatusBadRequest)
	})
}

func TestValidatorErrors(t *testing.T) {
	t.Run("not a report", func(t *testing.T) {
		resp, body := post(t, "/validator", "input.txt", []byte("this is not a report"), nil)
		requireStatus(t, resp, body, http.StatusBadRequest)
	})

	t.Run("no input file", func(t *testing.T) {
		resp, err := client.Post(publicURL()+"/validator", "text/plain", strings.NewReader("data"))
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}

func TestReformat(t *testing.T) {
	for _, name := range samples(t, "*_batch.xml") {
		t.Run(name+" xml", func(t *testing.T) {
			resp, body := post(t, "/reformat", name, sample(t, name), map[string]string{"generate_attrs": "true"})
			requireStatus(t, resp, body, http.StatusOK)
			require.Equal(t, "application/xml; charset=utf-8", resp.Header.Get("Content-Type"))

			// The output must be a batch file that the server accepts.
			var root struct {
				XMLName xml.Name
			}
			require.NoError(t, xml.Unmarshal(body, &root))
			require.Equal(t, "EFilingBatchXML", root.XMLName.Local)

			resp, out := post(t, "/validator", name, body, map[string]string{"xsd": "true"})
			requireStatus(t, resp, out, http.StatusOK)
			requireValid(t, out)
		})

		t.Run(name+" json", func(t *testing.T) {
			resp, body := post(t, "/reformat", name, sample(t, name), map[string]string{"format": "json"})
			requireStatus(t, resp, body, http.StatusOK)
			require.Equal(t, "application/json; charset=utf-8", resp.Header.Get("Content-Type"))
			require.True(t, json.Valid(body), "body: %s", short(body))
		})
	}
}
