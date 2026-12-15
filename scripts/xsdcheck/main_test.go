// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	rootXSD = `<?xml version="1.0"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema">
  <xsd:import namespace="urn:a" schemaLocation="Schema/A.xsd"/>
  <xsd:import namespace="urn:b" schemaLocation="https://www.fincen.gov/codes"/>
</xsd:schema>
`
	childXSD = `<?xml version="1.0"?>
<xsd:schema xmlns:xsd="http://www.w3.org/2001/XMLSchema">
  <xsd:include schemaLocation="./B.xsd"/>
</xsd:schema>
`
)

func sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// setup writes SHA256SUMS for files to a directory and starts a server that serves remote.
func setup(t *testing.T, files, remote map[string]string) (string, string) {
	t.Helper()

	dir := t.TempDir()
	var buf bytes.Buffer
	for name, body := range files {
		fmt.Fprintf(&buf, "%s  %s\n", sum(body), name)
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "SHA256SUMS"), buf.Bytes(), 0o600))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != userAgent {
			http.Error(w, "missing User-Agent", http.StatusForbidden)
			return
		}
		body, ok := remote[strings.TrimPrefix(r.URL.Path, "/schema/base/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return dir, srv.URL + "/schema/base"
}

func runCheck(t *testing.T, args ...string) (int, string, string) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestRun_Same(t *testing.T) {
	files := map[string]string{
		"Root.xsd":     rootXSD,
		"Schema/A.xsd": childXSD,
		"Schema/B.xsd": "<xsd:schema xmlns:xsd=\"http://www.w3.org/2001/XMLSchema\"/>",
	}
	dir, base := setup(t, files, files)

	code, stdout, stderr := runCheck(t, "-dir", dir, "-base-url", base)
	require.Equal(t, 0, code, stdout+stderr)
	require.Contains(t, stdout, "SAME      Root.xsd")
	require.Contains(t, stdout, "SAME      Schema/B.xsd")
	require.Contains(t, stdout, "All 3 files are the same")
}

func TestRun_DifferentMissingAndNew(t *testing.T) {
	files := map[string]string{
		"Root.xsd":     rootXSD,
		"Schema/A.xsd": childXSD,
		"Gone.xsd":     "<x/>",
	}
	remote := map[string]string{
		"Root.xsd":     rootXSD,
		"Schema/A.xsd": childXSD + "<!-- changed -->",
	}
	dir, base := setup(t, files, remote)

	code, stdout, _ := runCheck(t, "-dir", dir, "-base-url", base+"/")
	require.Equal(t, 1, code, stdout)
	require.Contains(t, stdout, "SAME      Root.xsd")
	require.Contains(t, stdout, "DIFFERENT Schema/A.xsd (sha256 "+sum(childXSD+"<!-- changed -->")+")")
	require.Contains(t, stdout, "ERROR     Gone.xsd (GET ")
	require.Contains(t, stdout, "HTTP 404")
	require.Contains(t, stdout, "NEW       Schema/B.xsd (referenced by Schema/A.xsd)")
	require.Contains(t, stdout, "README.md to update the bundle")
}

func TestRun_NotWellFormed(t *testing.T) {
	files := map[string]string{"Root.xsd": "<xsd:schema"}
	dir, base := setup(t, files, files)

	code, stdout, _ := runCheck(t, "-dir", dir, "-base-url", base)
	require.Equal(t, 1, code, stdout)
	require.Contains(t, stdout, "SAME      Root.xsd")
	require.Contains(t, stdout, "ERROR     Root.xsd (Root.xsd is not well-formed XML")
}

func TestRun_Flags(t *testing.T) {
	code, _, _ := runCheck(t, "-h")
	require.Equal(t, 0, code)

	code, _, _ = runCheck(t, "-unknown")
	require.Equal(t, 2, code)

	code, _, stderr := runCheck(t, "extra")
	require.Equal(t, 2, code)
	require.Contains(t, stderr, "unexpected arguments")

	code, _, stderr = runCheck(t, "-base-url", "not a url")
	require.Equal(t, 2, code)
	require.Contains(t, stderr, "incorrect -base-url")

	code, _, stderr = runCheck(t, "-dir", t.TempDir())
	require.Equal(t, 2, code)
	require.Contains(t, stderr, "reading SHA256SUMS")
}

func TestReadSums(t *testing.T) {
	write := func(t *testing.T, content string) string {
		t.Helper()
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(content), 0o600))
		return dir
	}

	sums, err := readSums(os.DirFS(write(t, "\n"+strings.ToUpper(sum("a"))+" *a.xsd\n\n")))
	require.NoError(t, err)
	require.Equal(t, map[string]string{"a.xsd": sum("a")}, sums)

	_, err = readSums(os.DirFS(write(t, "")))
	require.ErrorContains(t, err, "no files")

	_, err = readSums(os.DirFS(write(t, "abc a.xsd\n")))
	require.ErrorContains(t, err, "line 1: incorrect format")

	_, err = readSums(os.DirFS(write(t, sum("a")+"  ../a.xsd\n")))
	require.ErrorContains(t, err, "incorrect path")

	_, err = readSums(os.DirFS(write(t, sum("a")+"  a.xsd\n"+sum("b")+"  a.xsd\n")))
	require.ErrorContains(t, err, "line 2: a.xsd is in the list two times")
}

// The bundled SHA256SUMS must be readable, and each file in it must exist.
func TestReadSums_Bundle(t *testing.T) {
	fsys := os.DirFS(filepath.Join("..", "..", "data", "xsd"))
	sums, err := readSums(fsys)
	require.NoError(t, err)
	require.Contains(t, sums, "BSA_XML_2.0.xsd")
	for name := range sums {
		_, err := os.Stat(filepath.Join("..", "..", "data", "xsd", filepath.FromSlash(name)))
		require.NoError(t, err, name)
	}
}
