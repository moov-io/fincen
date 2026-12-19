// Copyright 2026 The Moov Authors
// Use of this source code is governed by an Apache License
// license that can be found in the LICENSE file.

package service

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"
)

func multipartBody(t *testing.T, input []byte) (*bytes.Buffer, string) {
	t.Helper()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("input", "input.xml")
	require.NoError(t, err)
	_, err = fw.Write(input)
	require.NoError(t, err)
	require.NoError(t, mw.Close())
	return &body, mw.FormDataContentType()
}

func TestUploadLimit(t *testing.T) {
	valid := readSample(t, "ctr_batch.xml")
	const limit = 64 << 10
	require.Less(t, len(valid)+1024, limit, "the sample and the multipart headers must be smaller than the limit")

	big := append(bytes.Repeat([]byte(" "), 2*limit), valid...)

	for _, path := range []string{"/validator", "/reformat"} {
		t.Run(path+" under the limit", func(t *testing.T) {
			router := mux.NewRouter()
			require.NoError(t, ConfigureHandlers(router, WithMaxUploadBytes(limit)))

			body, contentType := multipartBody(t, valid)
			req := httptest.NewRequest(http.MethodPost, path, body)
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		})

		t.Run(path+" Content-Length over the limit", func(t *testing.T) {
			router := mux.NewRouter()
			require.NoError(t, ConfigureHandlers(router, WithMaxUploadBytes(limit)))

			body, contentType := multipartBody(t, big)
			req := httptest.NewRequest(http.MethodPost, path, body)
			req.Header.Set("Content-Type", contentType)
			require.Greater(t, req.ContentLength, int64(limit))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
			require.Equal(t, "application/json; charset=utf-8", rec.Result().Header.Get("Content-Type"))
			require.Contains(t, rec.Body.String(), `"error":"request body is larger than the limit of 65536 bytes"`)
		})

		t.Run(path+" unknown length over the limit", func(t *testing.T) {
			router := mux.NewRouter()
			require.NoError(t, ConfigureHandlers(router, WithMaxUploadBytes(limit)))

			body, contentType := multipartBody(t, big)
			// Hide the length, as for a chunked request, so that only
			// the body reader can stop the upload.
			req := httptest.NewRequest(http.MethodPost, path, io.MultiReader(body))
			req.ContentLength = -1
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), "65536 bytes")
		})
	}
}

func TestUploadLimitDefault(t *testing.T) {
	router := mux.NewRouter()
	require.NoError(t, ConfigureHandlers(router, WithMaxUploadBytes(0)))

	req := httptest.NewRequest(http.MethodPost, "/validator", http.NoBody)
	req.ContentLength = DefaultMaxUploadBytes + 1
	req.Header.Set("Content-Type", "multipart/form-data; boundary=x")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), "33554432 bytes")
}

func TestConfigMaxUploadBytes(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		t.Setenv(MaxUploadBytesEnv, "")
		n, err := (&Config{}).MaxUploadBytes()
		require.NoError(t, err)
		require.Equal(t, DefaultMaxUploadBytes, n)

		var nilConfig *Config
		n, err = nilConfig.MaxUploadBytes()
		require.NoError(t, err)
		require.Equal(t, DefaultMaxUploadBytes, n)
	})

	t.Run("config", func(t *testing.T) {
		t.Setenv(MaxUploadBytesEnv, "")
		n, err := (&Config{Uploads: UploadConfig{MaxBytes: 1024}}).MaxUploadBytes()
		require.NoError(t, err)
		require.Equal(t, int64(1024), n)

		_, err = (&Config{Uploads: UploadConfig{MaxBytes: -1}}).MaxUploadBytes()
		require.Error(t, err)
	})

	t.Run("environment", func(t *testing.T) {
		t.Setenv(MaxUploadBytesEnv, " 2048 ")
		n, err := (&Config{Uploads: UploadConfig{MaxBytes: 1024}}).MaxUploadBytes()
		require.NoError(t, err)
		require.Equal(t, int64(2048), n)

		for _, value := range []string{"0", "-5", "32MB", "1.5"} {
			t.Setenv(MaxUploadBytesEnv, value)
			_, err := (&Config{}).MaxUploadBytes()
			require.Error(t, err, value)
			require.Contains(t, err.Error(), MaxUploadBytesEnv)
		}
	})
}

func TestUploadAbove32MiBWithoutTempDir(t *testing.T) {
	// The scratch Docker image has no temporary directory. Send the temporary
	// directory to a path that does not exist, so that a file part that spills
	// to disk fails.
	missing := filepath.Join(t.TempDir(), "missing")
	t.Setenv("TMPDIR", missing)
	t.Setenv("TMP", missing)
	t.Setenv("TEMP", missing)

	valid := readSample(t, "ctr_batch.xml")
	big := append(bytes.Repeat([]byte(" "), 33<<20), valid...)

	for _, path := range []string{"/validator", "/reformat"} {
		t.Run(path, func(t *testing.T) {
			router := mux.NewRouter()
			require.NoError(t, ConfigureHandlers(router, WithMaxUploadBytes(64<<20)))

			body, contentType := multipartBody(t, big)
			req := httptest.NewRequest(http.MethodPost, path, body)
			req.Header.Set("Content-Type", contentType)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		})
	}
}
